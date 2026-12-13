package flow

import (
	"context"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/pkg/thing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

// waitTestData runs a flow for user 5 in channel 10.
type waitTestData struct {
	TestContextData
}

func (d *waitTestData) UserID() discord.UserID       { return 5 }
func (d *waitTestData) ChannelID() discord.ChannelID { return 10 }

type dmTestDiscordProvider struct {
	TestDiscordProvider
}

func (p *dmTestDiscordProvider) CreatePrivateChannel(ctx context.Context, userID discord.UserID) (*discord.Channel, error) {
	return &discord.Channel{ID: discord.ChannelID(1000 + userID)}, nil
}

// waitFlow is a command that waits in the block wait and logs "replied" or
// "timed out".
func waitFlow(t *testing.T, nodeType FlowNodeType, data FlowNodeData) *CompiledFlowNode {
	t.Helper()

	entry, err := CompileCommand(FlowData{
		Nodes: []FlowNode{
			{ID: "entry", Type: FlowNodeTypeEntryCommand, Data: FlowNodeData{Name: "quiz", Description: "Quiz"}},
			{ID: "wait", Type: nodeType, Data: data},
			{ID: "replied", Type: FlowNodeTypeActionLog, Data: FlowNodeData{LogMessage: "replied"}},
			{ID: "timeout", Type: FlowNodeTypeActionLog, Data: FlowNodeData{LogMessage: "timed out"}},
		},
		Edges: []FlowEdge{
			{Source: "entry", Target: "wait"},
			{Source: "wait", Target: "replied"},
			{Source: "wait", Target: "timeout", SourceHandle: null.StringFrom("timeout")},
		},
	})
	require.NoError(t, err)
	return entry
}

func TestWaitForMessageSuspends(t *testing.T) {
	interaction := &discord.InteractionEvent{ID: 1, Token: "secret"}
	c, p := newSleepTestContext(t, &waitTestData{TestContextData{interaction: interaction}})

	before := time.Now().UTC()
	require.NoError(t, waitFlow(t, FlowNodeTypeSuspendWaitMessage, FlowNodeData{WaitTimeoutSeconds: "60"}).Execute(c))
	assert.Empty(t, p.log.messages, "blocks after the wait ran before anything was sent")

	require.Len(t, p.resumePoint.created, 1)
	rp := p.resumePoint.created[0]
	assert.Equal(t, ResumePointTypeWait, rp.Type)
	assert.Equal(t, "wait", rp.NodeID)
	assert.Equal(t, "secret", rp.InteractionToken)
	assert.Equal(t, 1, rp.State.ReplyWaits)
	require.NotNil(t, rp.Wait)
	assert.Equal(t, WaitTypeMessage, rp.Wait.Type)
	// The user and channel the flow runs for by default.
	assert.Equal(t, discord.UserID(5), rp.Wait.UserID)
	assert.Equal(t, discord.ChannelID(10), rp.Wait.ChannelID)
	assert.WithinDuration(t, before.Add(time.Minute), rp.Wait.Until, 5*time.Second)
	assert.Equal(t, rp.Wait.Until, rp.ResumeAt)
	// Messages sent before the interaction don't count.
	assert.Equal(t, discord.Snowflake(1), rp.Wait.AfterID)

	// The execution ends, so the interaction is deferred right away.
	assert.Equal(t, api.DeferredMessageInteractionWithSource, p.discord.response.Type)
}

func TestWaitForReactionSettings(t *testing.T) {
	c, p := newSleepTestContext(t, &waitTestData{})

	require.NoError(t, waitFlow(t, FlowNodeTypeSuspendWaitReaction, FlowNodeData{
		WaitFrom:           WaitFromAnyone,
		ChannelTarget:      "20",
		MessageTarget:      "30",
		WaitTimeoutSeconds: "{{ 60 * 2 }}",
	}).Execute(c))

	require.Len(t, p.resumePoint.created, 1)
	wait := p.resumePoint.created[0].Wait
	assert.Equal(t, WaitTypeReaction, wait.Type)
	assert.Zero(t, wait.UserID, "waits for anyone")
	assert.Equal(t, discord.ChannelID(20), wait.ChannelID)
	assert.Equal(t, discord.MessageID(30), wait.MessageID)
}

func TestWaitInDMs(t *testing.T) {
	c, p := newSleepTestContext(t, &waitTestData{})
	c.Discord = &dmTestDiscordProvider{}

	require.NoError(t, waitFlow(t, FlowNodeTypeSuspendWaitMessage, FlowNodeData{
		WaitLocation:       WaitLocationDM,
		UserTarget:         "7",
		WaitTimeoutSeconds: "60",
	}).Execute(c))

	require.Len(t, p.resumePoint.created, 1)
	wait := p.resumePoint.created[0].Wait
	assert.Equal(t, discord.UserID(7), wait.UserID)
	assert.Equal(t, discord.ChannelID(1007), wait.ChannelID)
}

func TestWaitDefaultTimeout(t *testing.T) {
	c, p := newSleepTestContext(t, &waitTestData{})
	start := time.Now().UTC()
	require.NoError(t, waitFlow(t, FlowNodeTypeSuspendWaitMessage, FlowNodeData{}).Execute(c))

	require.Len(t, p.resumePoint.created, 1)
	assert.WithinDuration(t, start.Add(5*time.Minute), p.resumePoint.created[0].Wait.Until, 5*time.Second)
}

func TestWaitRejectsInvalidSettings(t *testing.T) {
	tests := map[string]FlowNodeData{
		"empty timeout":    {WaitTimeoutSeconds: "{{ '' }}"},
		"zero timeout":     {WaitTimeoutSeconds: "0"},
		"text timeout":     {WaitTimeoutSeconds: "soon"},
		"too long":         {WaitTimeoutSeconds: "700000"},
		"anyone in DMs":    {WaitFrom: WaitFromAnyone, WaitLocation: WaitLocationDM, WaitTimeoutSeconds: "60"},
		"invalid channel":  {ChannelTarget: "general", WaitTimeoutSeconds: "60"},
		"invalid user":     {UserTarget: "someone", WaitTimeoutSeconds: "60"},
		"no user or event": {UserTarget: "{{ '' }}", WaitTimeoutSeconds: "60"},
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			c, p := newSleepTestContext(t, &waitTestData{})
			err := waitFlow(t, FlowNodeTypeSuspendWaitMessage, data).Execute(c)
			assert.Error(t, err)
			assert.Empty(t, p.resumePoint.created)
		})
	}
}

func TestWaitLimit(t *testing.T) {
	c, p := newSleepTestContext(t, &waitTestData{})
	c.ReplyWaits = maxReplyWaits

	err := waitFlow(t, FlowNodeTypeSuspendWaitMessage, FlowNodeData{WaitTimeoutSeconds: "60"}).Execute(c)
	assert.ErrorContains(t, err, "at most")
	assert.Empty(t, p.resumePoint.created)
}

func TestResumeWait(t *testing.T) {
	wait := waitFlow(t, FlowNodeTypeSuspendWaitMessage, FlowNodeData{WaitTimeoutSeconds: "60"}).FindChildWithID("wait", true)
	require.NotNil(t, wait)

	c, p := newSleepTestContext(t, &waitTestData{})
	require.NoError(t, wait.ResumeWithReply(c, thing.NewDiscordMessage(discord.Message{Content: "4"})))
	assert.Equal(t, []string{"replied"}, p.log.messages)
	assert.Equal(t, "4", c.GetNodeResult("wait").DiscordMessage().Content)

	c, p = newSleepTestContext(t, &waitTestData{})
	require.NoError(t, wait.ResumeAfterSleep(c))
	assert.Equal(t, []string{"timed out"}, p.log.messages)
	assert.Empty(t, p.resumePoint.created, "resuming waited again")
}

func TestWaitInsideLoopFails(t *testing.T) {
	entry, err := CompileCommand(FlowData{
		Nodes: []FlowNode{
			{ID: "entry", Type: FlowNodeTypeEntryCommand, Data: FlowNodeData{Name: "quiz", Description: "Quiz"}},
			{ID: "loop", Type: FlowNodeTypeControlLoop, Data: FlowNodeData{LoopCount: "2"}},
			{ID: "each", Type: FlowNodeTypeControlLoopEach},
			{ID: "end", Type: FlowNodeTypeControlLoopEnd},
			{ID: "wait", Type: FlowNodeTypeSuspendWaitMessage, Data: FlowNodeData{WaitTimeoutSeconds: "60"}},
		},
		Edges: []FlowEdge{
			{Source: "entry", Target: "loop"},
			{Source: "loop", Target: "each"},
			{Source: "loop", Target: "end"},
			{Source: "each", Target: "wait"},
		},
	})
	require.NoError(t, err)

	c, p := newSleepTestContext(t, &waitTestData{})
	assert.ErrorContains(t, entry.Execute(c), "inside a loop")
	assert.Empty(t, p.resumePoint.created)
}

func TestWaitInTestRuns(t *testing.T) {
	c, p := newSleepTestContext(t, &waitTestData{})
	c.Test = NewTestRun(nil, nil)
	require.NoError(t, waitFlow(t, FlowNodeTypeSuspendWaitMessage, FlowNodeData{WaitTimeoutSeconds: "60"}).Execute(c))
	assert.Equal(t, []string{"timed out"}, p.log.messages, "test runs can't wait, so they time out")
	assert.Empty(t, p.resumePoint.created)

	c, p = newSleepTestContext(t, &waitTestData{})
	c.Test = NewTestRun(map[string]TestMock{"wait": {Result: []byte(`{"content": "4"}`)}}, nil)
	require.NoError(t, waitFlow(t, FlowNodeTypeSuspendWaitMessage, FlowNodeData{WaitTimeoutSeconds: "60"}).Execute(c))
	assert.Equal(t, []string{"replied"}, p.log.messages, "a mock is the message")
	assert.Equal(t, "4", c.GetNodeResult("wait").DiscordMessage().Content)
}

func TestWaitStartsAfterTheLatestMessage(t *testing.T) {
	c, p := newSleepTestContext(t, &waitTestData{TestContextData{interaction: &discord.InteractionEvent{ID: 100}}})
	// The answer to the previous question and the next question the flow sent.
	c.GetNodeState("reply_old").Result = thing.NewDiscordMessage(discord.Message{ID: 200})
	c.GetNodeState("dm_question").Result = thing.NewDiscordMessage(discord.Message{ID: 300})

	require.NoError(t, waitFlow(t, FlowNodeTypeSuspendWaitMessage, FlowNodeData{WaitTimeoutSeconds: "60"}).Execute(c))
	require.Len(t, p.resumePoint.created, 1)
	assert.Equal(t, discord.Snowflake(300), p.resumePoint.created[0].Wait.AfterID)
}
