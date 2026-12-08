package flow

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/pkg/thing"
)

func init() {
	registerHandlers(map[FlowNodeType]nodeHandler{
		FlowNodeTypeSuspendWaitMessage:  executeSuspendWait,
		FlowNodeTypeSuspendWaitReaction: executeSuspendWait,
	})
}

// WaitType is what a Wait for message or Wait for reaction block waits for.
type WaitType string

const (
	WaitTypeMessage  WaitType = "message"
	WaitTypeReaction WaitType = "reaction"
)

const (
	// maxWaitDuration is the longest a flow can wait for a message or
	// reaction.
	maxWaitDuration = 7 * 24 * time.Hour
	// defaultWaitDuration is how long a flow waits when the timeout is left
	// empty. Most questions in a flow are answered within minutes.
	defaultWaitDuration = 5 * time.Minute
	// maxReplyWaits bounds how often one execution can wait for a message or
	// reaction, like a quiz asking one question after the other. Each wait
	// needs someone to answer, so it's higher than the limit of durable sleeps.
	maxReplyWaits = 25
)

// Wait is what a suspended flow waits for. The flow continues with the first
// message or reaction that matches, or with the timeout branch at Until.
type Wait struct {
	Type      WaitType
	ChannelID discord.ChannelID
	// UserID is 0 to wait for anyone but bots.
	UserID discord.UserID
	// MessageID is the message a reaction has to be added to, 0 for any
	// message in the channel. Messages have none.
	MessageID discord.MessageID
	// AfterID is the newest Discord ID the flow knows before it waits, like
	// that of the question it sent. Only messages Discord created after it
	// count, so an answer to the previous question that was sent before the
	// next one isn't taken as the answer to that too.
	AfterID discord.Snowflake
	Until   time.Time
}

func (n *CompiledFlowNode) waitType() WaitType {
	if n.Type == FlowNodeTypeSuspendWaitReaction {
		return WaitTypeReaction
	}
	return WaitTypeMessage
}

// IsWait reports whether n waits for a message or reaction.
func (n *CompiledFlowNode) IsWait() bool {
	return n.Type == FlowNodeTypeSuspendWaitMessage || n.Type == FlowNodeTypeSuspendWaitReaction
}

// executeSuspendWait ends the execution and continues the flow once the user
// sends a message or adds a reaction, or after the timeout.
func executeSuspendWait(n *CompiledFlowNode, ctx *FlowContext) error {
	// A resumed flow only runs what comes after the block, so a loop couldn't
	// continue with its next iteration.
	if n.inLoop() {
		return errors.New("a flow can't wait for a message or reaction inside a loop")
	}

	wait, err := n.evalWait(ctx)
	if err != nil {
		return err
	}

	if ctx.Test != nil {
		return n.testWait(ctx)
	}

	if ctx.ReplyWaits >= maxReplyWaits {
		return fmt.Errorf("a flow can wait for a message or reaction at most %d times", maxReplyWaits)
	}

	// The execution ends here, so the auto defer would never fire. Discord
	// shows "This interaction failed" for interactions without a response.
	if err := n.deferUnanswered(ctx); err != nil {
		return err
	}

	wait.AfterID = ctx.latestSnowflake()
	return ctx.suspendWait(n.ID, wait)
}

// latestSnowflake returns the newest Discord ID of the interaction or event
// the flow runs with and the messages of its results, like the ones it sent.
func (c *FlowContext) latestSnowflake() discord.Snowflake {
	var res discord.Snowflake
	if i := c.Data.Interaction(); i != nil {
		res = max(res, discord.Snowflake(i.ID))
	}
	res = max(res, discord.Snowflake(c.Data.MessageID()))
	for _, state := range c.NodeStates {
		if state != nil && state.Result.Type == thing.TypeDiscordMessage {
			res = max(res, discord.Snowflake(state.Result.DiscordMessage().ID))
		}
	}
	return res
}

// evalWait evaluates the settings of the wait block n.
func (n *CompiledFlowNode) evalWait(ctx *FlowContext) (Wait, error) {
	wait := Wait{Type: n.waitType()}

	// Only a timeout left empty gets the default, a placeholder that is empty
	// when the flow runs is an error.
	timeoutSetting := n.Data.WaitTimeoutSeconds
	if timeoutSetting == "" {
		timeoutSetting = strconv.Itoa(int(defaultWaitDuration.Seconds()))
	}
	timeout, err := ctx.EvalTemplate(timeoutSetting)
	if err != nil {
		return wait, err
	}
	// Written this way round so NaN is rejected too.
	seconds := timeout.Float()
	if !(seconds >= 1) {
		return wait, errors.New("timeout must be a number of seconds, at least 1")
	}
	// Checked before converting, huge values overflow time.Duration.
	if seconds > maxWaitDuration.Seconds() {
		return wait, fmt.Errorf("timeout can't be longer than %d days", int(maxWaitDuration.Hours()/24))
	}
	wait.Until = time.Now().UTC().Add(time.Duration(seconds * float64(time.Second)))

	if n.Data.WaitFrom != WaitFromAnyone {
		userID := ctx.Data.UserID()
		if n.Data.UserTarget != "" {
			target, err := ctx.EvalTemplate(n.Data.UserTarget)
			if err != nil {
				return wait, err
			}
			id, err := discordSnowflake(target)
			if err != nil {
				return wait, fmt.Errorf("user %w", err)
			}
			userID = discord.UserID(id)
		}
		if !userID.IsValid() {
			return wait, errors.New("there is no user to wait for, set one or wait for anyone")
		}
		wait.UserID = userID
	}

	if n.Data.WaitLocation == WaitLocationDM {
		if !wait.UserID.IsValid() {
			return wait, errors.New("waiting in DMs needs a user, not anyone")
		}
		if ctx.Test != nil {
			// Test runs don't open DMs.
			return wait, nil
		}
		channel, err := ctx.Discord.CreatePrivateChannel(ctx, wait.UserID)
		if err != nil {
			return wait, err
		}
		wait.ChannelID = channel.ID
	} else {
		wait.ChannelID = ctx.Data.ChannelID()
		if n.Data.ChannelTarget != "" {
			target, err := ctx.EvalTemplate(n.Data.ChannelTarget)
			if err != nil {
				return wait, err
			}
			id, err := discordSnowflake(target)
			if err != nil {
				return wait, fmt.Errorf("channel %w", err)
			}
			wait.ChannelID = discord.ChannelID(id)
		}
		if !wait.ChannelID.IsValid() {
			return wait, errors.New("there is no channel to wait in, set one")
		}
	}

	if wait.Type == WaitTypeReaction && n.Data.MessageTarget != "" {
		target, err := ctx.EvalTemplate(n.Data.MessageTarget)
		if err != nil {
			return wait, err
		}
		id, err := discordSnowflake(target)
		if err != nil {
			return wait, fmt.Errorf("message %w", err)
		}
		wait.MessageID = discord.MessageID(id)
	}

	return wait, nil
}

// testWait continues test runs right away, as nobody can answer them. A mock
// is the message or reaction, otherwise the flow times out.
func (n *CompiledFlowNode) testWait(ctx *FlowContext) error {
	mock, mocked := ctx.Test.CurrentMock()
	if !mocked {
		ctx.Test.AddNote(TestNoteReplyNotWaited, "Test runs can't wait for a message or reaction, so the flow timed out. Mock the block to set what was sent and take the other branch.")
		return n.ExecuteChildrenByHandle(ctx, "timeout")
	}
	if err := mock.Err(); err != nil {
		return err
	}

	result := thing.Null
	if len(mock.Result) > 0 {
		var err error
		result, err = TestMockResult(n.Type, mock.Result)
		if err != nil {
			return fmt.Errorf("invalid mock result: %w", err)
		}
	}
	ctx.StoreNodeResult(n, result)
	return n.ExecuteChildren(ctx)
}

// ResumeWithReply continues a flow that waits in the block n with the message
// or reaction it waited for.
func (n *CompiledFlowNode) ResumeWithReply(ctx *FlowContext, reply thing.Thing) error {
	return n.resume(ctx, func() error {
		ctx.StoreNodeResult(n, reply)
		return n.ExecuteChildren(ctx)
	})
}

// NewReactionResult is the result of a Wait for reaction block.
func NewReactionResult(userID discord.UserID, channelID discord.ChannelID, messageID discord.MessageID, emoji discord.Emoji) thing.Thing {
	emojiID := ""
	if emoji.ID.IsValid() {
		emojiID = emoji.ID.String()
	}

	return thing.NewObject(map[string]thing.Thing{
		"emoji":      thing.NewString(emoji.String()),
		"emoji_name": thing.NewString(emoji.Name),
		"emoji_id":   thing.NewString(emojiID),
		"user_id":    thing.NewString(userID.String()),
		"channel_id": thing.NewString(channelID.String()),
		"message_id": thing.NewString(messageID.String()),
	})
}
