package flow

import (
	"context"
	"strconv"
	"testing"

	"github.com/kitecloud/kite/kite-service/pkg/eval"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReferencedParameters(t *testing.T) {
	data := FlowData{Nodes: []FlowNode{
		{ID: "a", Data: FlowNodeData{ChannelTarget: "{{params.log_channel}}"}},
		{ID: "b", Data: FlowNodeData{AuditLogReason: "Be {{ params.tone }} in <#{{params.log_channel}}>, not params.ignored"}},
		{ID: "c", Data: FlowNodeData{ChannelTarget: "{{webhook.data.params.other}}"}},
		{ID: "d", Data: FlowNodeData{ChannelTarget: "{{1<params.max && params.min>0}}"}},
		{ID: "e", Type: FlowNodeTypeNote, Data: FlowNodeData{Fields: map[string]any{"note_text": "Set {{params.noted}}"}}},
	}}
	assert.Equal(t, []string{"log_channel", "tone", "max", "min"}, data.ReferencedParameters())
}

func TestParametersInTemplates(t *testing.T) {
	data := FlowData{
		Nodes:      []FlowNode{{ID: "entry", Type: FlowNodeTypeEntryCommand}},
		Parameters: []FlowParameter{{Key: "greeting", Type: FlowParameterTypeText, Value: "Hello"}},
	}
	node, err := CompileCommand(data)
	require.NoError(t, err)

	evalCtx := eval.NewContext(eval.Env{"params": node.Parameters})
	res, err := eval.EvalTemplateToString(context.Background(), "{{params.greeting}} and {{params.missing}}!", evalCtx)
	require.NoError(t, err)
	assert.Equal(t, "Hello and !", res)
}

func TestBooleanParameters(t *testing.T) {
	data := FlowData{
		Nodes: []FlowNode{{ID: "entry", Type: FlowNodeTypeEntryCommand}},
		Parameters: []FlowParameter{
			{Key: "dm", Type: FlowParameterTypeBoolean, Value: "true"},
			{Key: "ping", Type: FlowParameterTypeBoolean},
		},
	}
	node, err := CompileCommand(data)
	require.NoError(t, err)

	evalCtx := eval.NewContext(eval.Env{"params": node.Parameters})
	res, err := eval.EvalTemplate(context.Background(), "{{params.dm && !params.ping}}", evalCtx)
	require.NoError(t, err)
	assert.Equal(t, true, res.Value)
	text, err := eval.EvalTemplateToString(context.Background(), "DM: {{params.dm}}", evalCtx)
	require.NoError(t, err)
	assert.Equal(t, "DM: true", text)
}

func TestUsedParameters(t *testing.T) {
	data := FlowData{
		Nodes: []FlowNode{{ID: "a", Data: FlowNodeData{ChannelTarget: "{{params.log}} {{params.new}}"}}},
		Parameters: []FlowParameter{
			{Key: "log", Label: "Log", Type: FlowParameterTypeChannel, Value: "1"},
			{Key: "unused", Type: FlowParameterTypeText},
		},
	}
	assert.Equal(t, []FlowParameter{
		{Key: "log", Label: "Log", Type: FlowParameterTypeChannel, Value: "1"},
		{Key: "new", Type: FlowParameterTypeText, Required: true},
	}, data.UsedParameters())
}

func TestWithParameterValues(t *testing.T) {
	data := FlowData{Parameters: []FlowParameter{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}}}

	updated, changed := data.WithParameterValues(map[string]string{"a": "new", "c": "x"})
	assert.True(t, changed)
	assert.Equal(t, map[string]string{"a": "new", "b": "2"}, updated.ParameterValues())
	// The flow it was called on keeps its values.
	assert.Equal(t, "1", data.Parameters[0].Value)

	_, changed = data.WithParameterValues(map[string]string{"a": "1"})
	assert.False(t, changed)
}

func TestParameterCheckValue(t *testing.T) {
	channel := FlowParameter{Key: "log", Type: FlowParameterTypeChannel}
	assert.NoError(t, channel.CheckValue(""))
	assert.NoError(t, channel.CheckValue("123456789012345678"))
	assert.EqualError(t, channel.CheckValue("general"), "log must be the ID of a channel")
	category := FlowParameter{Key: "tickets", Type: FlowParameterTypeCategory}
	assert.NoError(t, category.CheckValue("123456789012345678"))
	assert.EqualError(t, category.CheckValue("tickets"), "tickets must be the ID of a category")
	assert.NoError(t, FlowParameter{Key: "x", Type: FlowParameterTypeText}.CheckValue("anything"))
	dm := FlowParameter{Key: "dm", Type: FlowParameterTypeBoolean}
	assert.NoError(t, dm.CheckValue("true"))
	assert.NoError(t, dm.CheckValue("false"))
	assert.EqualError(t, dm.CheckValue("yes"), "dm must be true or false")
	dropdown := FlowParameter{Key: "choice", Type: FlowParameterTypeDropdown, Options: []FlowParameterOption{
		{Label: "First choice", Value: "first"},
		{Label: "Second choice", Value: "second"},
	}}
	assert.NoError(t, dropdown.CheckValue("first"))
	assert.EqualError(t, dropdown.CheckValue("First choice"), "choice must be one of the dropdown options")
	assert.EqualError(t, dropdown.CheckValue("Other"), "choice must be one of the dropdown options")
	assert.NoError(t, dropdown.Validate())
	assert.Error(t, (FlowParameter{Key: "choice", Type: FlowParameterTypeDropdown}).Validate())
	assert.Error(t, (FlowParameter{Key: "choice", Type: FlowParameterTypeDropdown, Options: []FlowParameterOption{
		{Label: "First", Value: "same"},
		{Label: "Second", Value: "same"},
	}}).Validate())
	tooMany := make([]FlowParameterOption, MaxParameterOptions+1)
	for i := range tooMany {
		tooMany[i] = FlowParameterOption{Label: "Option", Value: strconv.Itoa(i)}
	}
	assert.Error(t, (FlowParameter{Key: "choice", Type: FlowParameterTypeDropdown, Options: tooMany}).Validate())
	assert.NoError(t, (FlowParameter{Key: "choice", Type: FlowParameterTypeDropdown, Options: tooMany[:MaxParameterOptions]}).Validate())
	// Saving a flow checks the values too, and accepts the category type.
	assert.NoError(t, FlowData{Parameters: []FlowParameter{{Key: "tickets", Type: FlowParameterTypeCategory, Value: "123456789012345678"}}}.Validate())
	assert.Error(t, FlowData{Parameters: []FlowParameter{{Key: "log", Type: FlowParameterTypeChannel, Value: "general"}}}.Validate())
	assert.NoError(t, FlowData{Parameters: []FlowParameter{dropdown}}.Validate())
	assert.Error(t, FlowData{Parameters: []FlowParameter{{Key: "choice", Type: FlowParameterTypeDropdown, Value: "Other", Options: []FlowParameterOption{
		{Label: "First", Value: "first"},
	}}}}.Validate())
}
