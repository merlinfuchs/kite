package flow

import (
	"context"
	"fmt"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/ws"
	"github.com/kitecloud/kite/kite-service/pkg/eval"
)

type FlowContext struct {
	context.Context
	FlowProviders
	FlowContextLimits
	FlowContextState

	Data    FlowContextData
	EvalCtx eval.Context
	Cancel  context.CancelFunc

	// Test is only set for test runs, see TestRun.
	Test *TestRun

	// Set by an End Flow block, no blocks run after it. Execute stops before
	// counting operations then, so loops have to check it too.
	ended bool
}

// Timeout is how long a flow execution can run.
const Timeout = 30 * time.Second

func NewContext(
	ctx context.Context,
	timeout time.Duration,
	data FlowContextData,
	providers FlowProviders,
	limits FlowContextLimits,
	evalCtx eval.Context,
	state *FlowContextState,
) *FlowContext {
	ctx, cancel := context.WithTimeout(ctx, timeout)

	if state == nil {
		state = NewFlowContextState()
	}

	nodeEvalEnv := &nodeEvalEnv{
		state: state,
	}

	evalCtx.Env["node"] = nodeEvalEnv.GetNode
	evalCtx.Env["result"] = func(id string) (any, error) {
		return eval.NewThingEnv(state.GetNodeResult(id)), nil
	}
	evalCtx.Env["var"] = func(name string) (any, error) {
		return eval.NewThingEnv(state.GetTemporary(name)), nil
	}
	evalCtx.Patchers = append(evalCtx.Patchers, &nodeEvalPatcher{})

	return &FlowContext{
		Context: ctx,
		Cancel:  cancel,
		Data:    data,
		// Placeholders:      placeholders,
		EvalCtx:           evalCtx,
		FlowProviders:     providers,
		FlowContextLimits: limits,
		FlowContextState:  *state,
	}
}

type FlowContextData interface {
	CommandData() *discord.CommandInteraction
	MessageComponentData() discord.ComponentInteraction
	Interaction() *discord.InteractionEvent
	Event() ws.Event
	UserID() discord.UserID
	GuildID() discord.GuildID
	ChannelID() discord.ChannelID
	MessageID() discord.MessageID
}

type FlowContextLimits struct {
	MaxStackDepth int
	MaxOperations int
	MaxCredits    int

	stackDepth int
	operations int
	credits    int
}

func (c *FlowContextLimits) CreditsUsed() int {
	return c.credits
}

func (c *FlowContext) startOperation(credits int) error {
	if c.Err() != nil {
		return c.Err()
	}

	if err := c.increaseStackDepth(); err != nil {
		return err
	}

	if err := c.increaseOperations(); err != nil {
		return err
	}

	if err := c.increaseCredits(credits); err != nil {
		return err
	}

	return nil
}

func (c *FlowContext) endOperation() {
	c.decreaseStackDepth()
}

func (c *FlowContext) increaseStackDepth() error {
	c.stackDepth++
	if c.stackDepth > c.MaxStackDepth && c.MaxStackDepth != 0 {
		return &FlowError{
			Code:    FlowNodeErrorMaxStackDepthReached,
			Message: fmt.Sprintf("max stack depth reached: %d", c.MaxStackDepth),
		}
	}
	return nil
}

func (c *FlowContext) decreaseStackDepth() {
	if c.stackDepth > 0 {
		c.stackDepth--
	}
}

func (c *FlowContext) increaseOperations() error {
	c.operations++
	if c.operations > c.MaxOperations && c.MaxOperations != 0 {
		return &FlowError{
			Code:    FlowNodeErrorMaxOperationsReached,
			Message: fmt.Sprintf("operations limit exceeded: %d", c.MaxOperations),
		}
	}
	return nil
}

func (c *FlowContext) increaseCredits(credits int) error {
	err := c.ensureCredits(credits)
	c.credits += credits
	return err
}

// ensureCredits fails if the credits don't fit the limit, without using them,
// for credits that are only known after paying for something.
func (c *FlowContext) ensureCredits(credits int) error {
	if c.credits+credits > c.MaxCredits && c.MaxCredits != 0 {
		return &FlowError{
			Code:    FlowNodeErrorMaxCreditsReached,
			Message: fmt.Sprintf("credits limit exceeded: %d", c.MaxCredits),
		}
	}
	return nil
}

func (c *FlowContext) IsEntry() bool {
	return c.stackDepth == 1
}

// suspendTimer saves the flow so it continues after the node at resumeAt. The
// interaction token is kept so the flow can still respond afterwards, as long
// as Discord accepts the token.
func (c *FlowContext) suspendTimer(nodeID string, resumeAt time.Time) error {
	var token string
	if interaction := c.Data.Interaction(); interaction != nil {
		token = interaction.Token
	}

	_, err := c.saveResumePoint(ResumePoint{
		Type:             ResumePointTypeTimer,
		NodeID:           nodeID,
		ResumeAt:         resumeAt,
		InteractionToken: token,
	})
	return err
}

// suspendWait saves the flow so it continues after the node with the message
// or reaction it waits for, or with its timeout branch at wait.Until. Like
// timers, the interaction token is kept.
func (c *FlowContext) suspendWait(nodeID string, wait Wait) error {
	var token string
	if interaction := c.Data.Interaction(); interaction != nil {
		token = interaction.Token
	}

	_, err := c.saveResumePoint(ResumePoint{
		Type:             ResumePointTypeWait,
		NodeID:           nodeID,
		ResumeAt:         wait.Until,
		InteractionToken: token,
		Wait:             &wait,
	})
	return err
}

func (c *FlowContext) suspend(t ResumePointType, resumePointID string, nodeID string) (*ResumePoint, error) {
	return c.saveResumePoint(ResumePoint{
		ID:     resumePointID,
		Type:   t,
		NodeID: nodeID,
	})
}

// saveResumePoint stores rp with a snapshot of the current state.
func (c *FlowContext) saveResumePoint(rp ResumePoint) (*ResumePoint, error) {
	rp.State = c.FlowContextState.Copy()
	switch rp.Type {
	case ResumePointTypeTimer:
		// The flow continues with the same trigger, so it isn't an earlier one.
		rp.State.ResumeTrigger = newFlowTrigger(c.Data)
		rp.State.DurableSleeps++
	case ResumePointTypeWait:
		// The message or reaction is the block's result, the flow continues
		// with the same trigger.
		rp.State.ResumeTrigger = newFlowTrigger(c.Data)
		rp.State.ReplyWaits++
	default:
		rp.State.recordTrigger(c.Data)
	}

	s, err := c.ResumePoint.CreateResumePoint(c.Context, rp)
	if err != nil {
		return nil, err
	}

	return &s, nil
}
