package flowai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeOpenAI answers every request with a response of the given status and
// output text, and records the request body.
func fakeOpenAI(t *testing.T, status string, text string) (*Assistant, *map[string]any) {
	return fakeOpenAIIncomplete(t, status, "", text)
}

func fakeOpenAIIncomplete(t *testing.T, status string, reason string, text string) (*Assistant, *map[string]any) {
	t.Helper()

	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/responses", r.URL.Path)
		raw, _ := io.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(raw, &body))

		output, _ := json.Marshal(text)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
			"id": "resp_1", "object": "response", "created_at": 0, "status": %q, "model": "gpt-5-mini",
			"incomplete_details": {"reason": %q},
			"output": [{"type": "message", "id": "msg_1", "status": "completed", "role": "assistant",
				"content": [{"type": "output_text", "text": %s, "annotations": []}]}],
			"usage": {"input_tokens": 1000, "input_tokens_details": {"cached_tokens": 800},
				"output_tokens": 200, "output_tokens_details": {"reasoning_tokens": 100}, "total_tokens": 1200}
		}`, status, reason, output)
	}))
	t.Cleanup(server.Close)

	client := openai.NewClient(option.WithAPIKey("test"), option.WithBaseURL(server.URL))
	assistant := NewAssistant(&client, Config{Model: "gpt-5-mini", ReasoningEffort: "low", MaxOutputTokens: 1000})
	return assistant, &body
}

func TestRespond(t *testing.T) {
	assistant, body := fakeOpenAI(t, "completed", `{"message": "Added a log.", "edits": [
		{"op": "add_node", "ref": "$log", "type": "action_log", "id": null, "after": "entry", "before": null,
		 "handle": null, "source": null, "target": null, "data_json": "{\"log_level\": \"info\", \"log_message\": \"hi\"}",
		 "items_json": null, "reconnect": null}
	]}`)

	messages := []Message{}
	for i := range 12 {
		messages = append(messages, Message{Role: "user", Content: fmt.Sprintf("old %d", i)})
	}
	messages = append(messages, Message{Role: "user", Content: "Add a log"})

	res, err := assistant.Respond(context.Background(), Request{
		Flow:      "Flow type: command\n\nBlocks:\n- entry entry_command",
		Messages:  messages,
		Variables: []*model.Variable{{ID: "v1", Name: "uses", Scoped: true}},
		UserID:    "user",
	})
	require.NoError(t, err)

	assert.Equal(t, "Added a log.", res.Message)
	assert.Equal(t, []map[string]any{{
		"op":    "add_node",
		"ref":   "$log",
		"type":  "action_log",
		"after": "entry",
		"data":  map[string]any{"log_level": "info", "log_message": "hi"},
	}}, res.Edits)
	assert.Equal(t, model.AssistantUsage{InputTokens: 1000, CachedInputTokens: 800, OutputTokens: 200}, res.Usage)

	req := *body
	assert.Equal(t, "gpt-5-mini", req["model"])
	assert.Equal(t, "kite-flow-ai", req["prompt_cache_key"])
	assert.Contains(t, req["instructions"], "Block catalog:")
	format := req["text"].(map[string]any)["format"].(map[string]any)
	assert.Equal(t, "json_schema", format["type"])
	assert.Equal(t, true, format["strict"])

	// Of the 12 earlier messages, the oldest 5 are dropped, then the current
	// one is sent with the flow.
	input := req["input"].([]any)
	require.Len(t, input, 8)
	assert.Equal(t, "old 5", input[0].(map[string]any)["content"])
	last := input[7].(map[string]any)["content"].(string)
	assert.Contains(t, last, "Flow type: command")
	assert.Contains(t, last, "- entry entry_command")
	assert.Contains(t, last, "Stored variables:\n- v1 \"uses\" (scoped)")
	assert.True(t, strings.HasSuffix(last, "Add a log"))
}

func TestRespondRepair(t *testing.T) {
	assistant, body := fakeOpenAI(t, "completed", `{"message": "Fixed.", "edits": []}`)

	_, err := assistant.Respond(context.Background(), Request{
		Flow: "Blocks:",
		Messages: []Message{
			{Role: "user", Content: "Add a log"},
			{Role: "assistant", Content: "Added a log."},
			{Role: "user", Content: "Make it a warning"},
			{Role: "assistant", Content: ""},
		},
		Issues: []string{"'Log Message' setting 'log_level': Required"},
	})
	require.NoError(t, err)

	// The answer without text is left out.
	input := (*body)["input"].([]any)
	require.Len(t, input, 4)
	assert.Equal(t, "assistant", input[1].(map[string]any)["role"])
	assert.Equal(t, "user", input[2].(map[string]any)["role"])
	assert.Contains(t, input[3].(map[string]any)["content"], "- 'Log Message' setting 'log_level': Required")
}

func TestRespondCutOff(t *testing.T) {
	assistant, _ := fakeOpenAIIncomplete(t, "incomplete", "max_output_tokens", `{"message": "Added`)

	res, err := assistant.Respond(context.Background(), Request{
		Flow:     "Blocks:",
		Messages: []Message{{Role: "user", Content: "Add a log"}},
	})

	var resErr *ErrResponse
	require.True(t, errors.As(err, &resErr))
	assert.Contains(t, resErr.Message, "cut off")
	assert.Equal(t, 1000, res.Usage.InputTokens)
}

func TestParseOutputSkipsEditsWithInvalidSettings(t *testing.T) {
	res, err := parseOutput(`{"message": "", "edits": [
		{"op": "update_node", "ref": null, "type": null, "id": "a", "after": null, "before": null, "handle": null,
		 "source": null, "target": null, "data_json": "not json", "items_json": null, "reconnect": null},
		{"op": "add_node", "ref": "$c", "type": "control_condition_compare", "id": null, "after": "entry",
		 "before": null, "handle": null, "source": null, "target": null, "data_json": "{}",
		 "items_json": "[{\"condition_item_mode\": \"equal\"}]", "reconnect": null},
		{"op": "add_node", "ref": "$d", "type": "control_condition_compare", "id": null, "after": "entry",
		 "before": null, "handle": null, "source": null, "target": null, "data_json": null,
		 "items_json": "[\"a\"]", "reconnect": null},
		{"op": "remove_node", "ref": null, "type": null, "id": "b", "after": null, "before": null, "handle": null,
		 "source": null, "target": null, "data_json": null, "items_json": null, "reconnect": false}
	]}`)
	require.NoError(t, err)

	require.Len(t, res.Edits, 4)
	assert.Equal(t, map[string]any{
		"op":    "update_node",
		"error": "data_json isn't a JSON object: invalid character 'o' in literal null (expecting 'u') after \"no\"",
	}, res.Edits[0])
	assert.Equal(t, []map[string]any{{"condition_item_mode": "equal"}}, res.Edits[1]["items"])
	assert.Equal(t, map[string]any{"op": "add_node", "error": "items_json isn't a JSON array of objects: unexpected string"}, res.Edits[2])
	assert.Equal(t, map[string]any{"op": "remove_node", "id": "b", "reconnect": false}, res.Edits[3])
}

func TestToEditUsesMisnamedFields(t *testing.T) {
	ptr := func(s string) *string { return &s }
	tests := []struct {
		edit outputEdit
		want map[string]any
	}{
		{
			outputEdit{Op: "connect", After: ptr("a"), Before: ptr("b")},
			map[string]any{"op": "connect", "source": "a", "target": "b", "after": "a", "before": "b"},
		},
		{
			outputEdit{Op: "disconnect", After: ptr("a"), Target: ptr("c"), Before: ptr("b")},
			map[string]any{"op": "disconnect", "source": "a", "target": "c", "after": "a", "before": "b"},
		},
		{
			outputEdit{Op: "connect", Source: ptr(""), After: ptr("a"), Target: ptr("b")},
			map[string]any{"op": "connect", "source": "a", "target": "b", "after": "a"},
		},
		{
			outputEdit{Op: "disconnect", ID: ptr("a"), Target: ptr("b")},
			map[string]any{"op": "disconnect", "source": "a", "target": "b", "id": "a"},
		},
		{
			outputEdit{Op: "connect", ID: ptr("b"), Source: ptr("a")},
			map[string]any{"op": "connect", "source": "a", "target": "b", "id": "b"},
		},
		{
			outputEdit{Op: "connect", ID: ptr("b"), Target: ptr("b")},
			map[string]any{"op": "connect", "target": "b", "id": "b"},
		},
		{
			outputEdit{Op: "connect", ID: ptr("a"), Handle: ptr("yes")},
			map[string]any{"op": "connect", "id": "a", "handle": "yes"},
		},
		{
			outputEdit{Op: "remove_node", Ref: ptr("a")},
			map[string]any{"op": "remove_node", "id": "a", "ref": "a"},
		},
	}
	for _, tt := range tests {
		edit, err := tt.edit.toEdit()
		require.NoError(t, err)
		assert.Equal(t, tt.want, edit)
	}

	_, err := outputEdit{Op: "update_node", ID: ptr("a"), After: ptr("b")}.toEdit()
	assert.EqualError(t, err, "update_node can't move a block. Disconnect and connect it instead.")
}

func TestParseOutputWithBuildPrompt(t *testing.T) {
	res, err := parseOutput(`{"message": "Use a **Cooldown**.", "edits": [], "build_prompt": "Add a cooldown of 10 seconds"}`)
	require.NoError(t, err)
	assert.Equal(t, "Add a cooldown of 10 seconds", res.BuildPrompt)
	assert.Empty(t, res.Edits)

	res, err = parseOutput(`{"message": "Done.", "edits": [], "build_prompt": null}`)
	require.NoError(t, err)
	assert.Empty(t, res.BuildPrompt)
}

func TestCheckVariables(t *testing.T) {
	res := &Response{Edits: []map[string]any{
		{"op": "add_node", "data": map[string]any{"variable_id": "v1"}},
		{"op": "add_node", "data": map[string]any{"variable_id": "made_up"}},
		{"op": "remove_node", "id": "a"},
		{"op": "add_node", "data": map[string]any{"javascript_data": map[string]any{"variables": []any{
			map[string]any{"name": "a", "variable_id": "v1"},
			map[string]any{"name": "b", "variable_id": "made_up"},
		}}}},
	}}
	res.checkVariables([]*model.Variable{{ID: "v1"}})

	assert.Equal(t, "v1", res.Edits[0]["data"].(map[string]any)["variable_id"])
	assert.NotContains(t, res.Edits[1]["data"], "variable_id")
	assert.Equal(t, []any{
		map[string]any{"name": "a", "variable_id": "v1"},
		map[string]any{"name": "b"},
	}, res.Edits[3]["data"].(map[string]any)["javascript_data"].(map[string]any)["variables"])
}

func TestParseOutputWithCode(t *testing.T) {
	res, err := parseOutput(`{"message": "Done.", "code": "  entry_command({}, [])\n", "build_prompt": "Do it", "fields": [], "template_id": null}`)
	require.NoError(t, err)
	assert.Equal(t, "entry_command({}, [])", res.Code)
	assert.Empty(t, res.BuildPrompt)
}

func TestCheckVariablesInCode(t *testing.T) {
	res := &Response{Code: `action_variable_get({ variable_id: "v1" }), action_variable_get({ variable_id: 'made_up', variable_scope: "x" })`}
	res.checkVariables([]*model.Variable{{ID: "v1"}})

	assert.Equal(t, `action_variable_get({ variable_id: "v1" }), action_variable_get({ variable_scope: "x" })`, res.Code)
}

func TestOutputSchemaForCode(t *testing.T) {
	properties := outputSchemaFor(true)["properties"].(map[string]any)
	assert.Contains(t, properties, "code")
	assert.NotContains(t, properties, "edits")
	assert.Equal(t, outputSchema, outputSchemaFor(false))
}

func TestParseOutputDropsBuildPromptWithEdits(t *testing.T) {
	res, err := parseOutput(`{"message": "Done.", "edits": [
		{"op": "remove_node", "ref": null, "type": null, "id": "a", "after": null, "before": null, "handle": null,
		 "source": null, "target": null, "data_json": null, "items_json": null, "reconnect": null}
	], "build_prompt": "Remove a"}`)
	require.NoError(t, err)
	assert.Empty(t, res.BuildPrompt)
}

func TestParseOutputWithTemplate(t *testing.T) {
	res, err := parseOutput(`{"message": "Add the Moderation template.", "edits": [], "build_prompt": "Build it here instead",
		"fields": [], "template_id": "moderation"}`)
	require.NoError(t, err)
	assert.Equal(t, "moderation", res.TemplateID)
	assert.Equal(t, "Build it here instead", res.BuildPrompt)

	// It's built already.
	res, err = parseOutput(`{"message": "Done.", "edits": [
		{"op": "remove_node", "ref": null, "type": null, "id": "a", "after": null, "before": null, "handle": null,
		 "source": null, "target": null, "data_json": null, "items_json": null, "reconnect": null}
	], "build_prompt": null, "fields": [], "template_id": "moderation"}`)
	require.NoError(t, err)
	assert.Empty(t, res.TemplateID)
}

func TestCheckTemplate(t *testing.T) {
	templates := []Template{{ID: "moderation"}, {ID: "welcomer", Added: true}}
	for id, want := range map[string]string{"moderation": "moderation", "welcomer": "welcomer", "made_up": ""} {
		res := &Response{TemplateID: id}
		res.checkTemplate(templates)
		assert.Equal(t, want, res.TemplateID, id)
	}
}

func TestDescribeTemplates(t *testing.T) {
	assert.Equal(t, `

Templates of the marketplace:
Made by Kite:
- moderation: "Moderation" (moderation) "Ban and kick."
Made by other users:
- tickets: "Tickets" (support) "Private ticket channels."`, describeTemplates([]Template{
		{ID: "moderation", Name: "Moderation", Description: "Ban and kick.", Category: "moderation", Official: true},
		{ID: "tickets", Name: "Tickets", Description: "Private ticket channels.", Category: "support", Added: true},
	}))
}

func TestParseOutputLimitsFields(t *testing.T) {
	field := `{"label": "Staff role", "description": "", "type": "choice", "options": [], "default": ""}`
	res, err := parseOutput(`{"message": "Which role?", "edits": [], "build_prompt": null,
		"fields": [` + strings.Repeat(field+",", 4) + field + `]}`)
	require.NoError(t, err)

	assert.Len(t, res.Fields, 4)
	assert.Equal(t, "text", res.Fields[0].Type)
}

func TestParseOutputDropsBuildPromptWithFields(t *testing.T) {
	res, err := parseOutput(`{"message": "Which role?", "edits": [], "build_prompt": "Build a ticket system",
		"fields": [{"label": "Staff role", "description": "", "type": "role", "options": [], "default": ""}]}`)
	require.NoError(t, err)
	assert.Empty(t, res.BuildPrompt)
	assert.Equal(t, "role", res.Fields[0].Type)
}

func TestParseOutputCleansOptions(t *testing.T) {
	res, err := parseOutput(`{"message": "", "edits": [], "build_prompt": null, "fields": [
		{"label": "A", "description": "", "type": "choice", "options": ["", "Yes", "Yes", " ", "No"], "default": ""},
		{"label": "B", "description": "", "type": "choice", "options": [""], "default": ""}
	]}`)
	require.NoError(t, err)
	assert.Equal(t, []string{"Yes", "No"}, res.Fields[0].Options)
	assert.Equal(t, "text", res.Fields[1].Type)
}

func TestRespondTimesOut(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	t.Cleanup(server.Close)
	defer func(timeout time.Duration) { callTimeout = timeout }(callTimeout)
	callTimeout = 50 * time.Millisecond

	client := openai.NewClient(option.WithAPIKey("test"), option.WithBaseURL(server.URL))
	assistant := NewAssistant(&client, Config{Model: "gpt-5-mini"})
	res, err := assistant.Respond(context.Background(), Request{Flow: "Blocks:", Messages: []Message{{Role: "user", Content: "Hi"}}})

	var resErr *ErrResponse
	require.True(t, errors.As(err, &resErr))
	assert.Contains(t, resErr.Message, "took too long")
	// It counts, as the model may have worked on it.
	assert.NotNil(t, res)
}

func TestOutlineEdits(t *testing.T) {
	assert.Equal(t,
		"add_node ref=$ban type=action_member_ban after=$check handle=yes data; connect source=$check target=$log; update_node error",
		outlineEdits([]map[string]any{
			{"op": "add_node", "ref": "$ban", "type": "action_member_ban", "after": "$check", "handle": "yes", "data": map[string]any{"reason": "spam"}},
			{"op": "connect", "source": "$check", "target": "$log"},
			{"op": "update_node", "error": "data_json isn't a JSON object"},
		}),
	)
}

// fakeOpenAIOutputs answers the requests with the raw output items in order,
// repeating the last ones, for an assistant that reads pages with pages, and
// records the request bodies.
func fakeOpenAIOutputs(t *testing.T, pages PageReader, outputs ...string) (*Assistant, *[]map[string]any) {
	t.Helper()

	var bodies []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/responses", r.URL.Path)
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		require.NoError(t, json.Unmarshal(raw, &body))
		bodies = append(bodies, body)

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
			"id": "resp_1", "object": "response", "created_at": 0, "status": "completed", "model": "gpt-5-mini",
			"incomplete_details": {"reason": ""},
			"output": [%s],
			"usage": {"input_tokens": 1000, "input_tokens_details": {"cached_tokens": 800},
				"output_tokens": 200, "output_tokens_details": {"reasoning_tokens": 100}, "total_tokens": 1200}
		}`, outputs[min(len(bodies), len(outputs))-1])
	}))
	t.Cleanup(server.Close)

	client := openai.NewClient(option.WithAPIKey("test"), option.WithBaseURL(server.URL))
	assistant := NewAssistant(&client, Config{Model: "gpt-5-mini", ReasoningEffort: "low", MaxOutputTokens: 1000, Pages: pages})
	return assistant, &bodies
}

func messageOutput(text string) string {
	quoted, _ := json.Marshal(text)
	return fmt.Sprintf(`{"type": "message", "id": "msg_1", "status": "completed", "role": "assistant",
		"content": [{"type": "output_text", "text": %s, "annotations": []}]}`, quoted)
}

// fakePageReader reads every page as the docs of an API, and records the
// links it was asked for.
type fakePageReader struct {
	read [][]string
}

func (r *fakePageReader) ReadPages(ctx context.Context, links []string) []Page {
	r.read = append(r.read, links)
	pages := make([]Page, len(links))
	for i, link := range links {
		pages[i] = Page{URL: link, Title: "Cat API", Text: "GET https://api.example.com/cat returns {\"url\": \"...\"}"}
	}
	return pages
}

func TestRespondReadsPages(t *testing.T) {
	reader := &fakePageReader{}
	call := `{"type": "reasoning", "id": "rs_1", "summary": [], "encrypted_content": "abc"}, {"type": "function_call", "id": "fc_1", "call_id": "call_1", "name": "read_pages", "status": "completed",
		"arguments": "{\"urls\": [\"https://Docs.Example.com/cat/#top\", \"https://evil.example.com/steal\"]}"}`
	assistant, bodies := fakeOpenAIOutputs(t, reader,
		call,
		messageOutput(`{"message": "Added the request.", "edits": []}`),
	)

	res, err := assistant.Respond(context.Background(), Request{
		Flow:     "Blocks:",
		Messages: []Message{{Role: "user", Content: "Send a cat picture with the API at https://docs.example.com/cat."}},
		UserID:   "user",
	})
	require.NoError(t, err)

	// Only the link the user sent is read, as they wrote it, and the other is
	// only refused to the model.
	assert.Equal(t, [][]string{{"https://docs.example.com/cat"}}, reader.read)
	require.Len(t, res.Pages, 1)
	assert.Equal(t, "Cat API", res.Pages[0].Title)
	assert.Equal(t, "Added the request.", res.Message)
	assert.Equal(t, 2000, res.Usage.InputTokens)

	require.Len(t, *bodies, 2)
	first, second := (*bodies)[0], (*bodies)[1]
	assert.Contains(t, first, "tools")
	assert.Nil(t, first["tool_choice"])
	// Responses aren't stored, so the reasoning comes back encrypted.
	assert.Equal(t, []any{"reasoning.encrypted_content"}, first["include"])
	assert.Equal(t, "none", second["tool_choice"])

	input := second["input"].([]any)
	output := input[len(input)-1].(map[string]any)
	assert.Equal(t, "function_call_output", output["type"])
	assert.Equal(t, "call_1", output["call_id"])
	assert.Contains(t, output["output"], "api.example.com/cat")
	assert.Contains(t, output["output"], "evil.example.com")
	// The model's reasoning and call come back before the output.
	rs := input[len(input)-3].(map[string]any)
	assert.Equal(t, "reasoning", rs["type"])
	assert.Equal(t, "abc", rs["encrypted_content"])
	fc := input[len(input)-2].(map[string]any)
	assert.Equal(t, "function_call", fc["type"])
	assert.Equal(t, "call_1", fc["call_id"])
}

func TestRespondOffersReadingOnlyWithLinks(t *testing.T) {
	tests := []struct {
		name       string
		req        Request
		toolChoice any
	}{
		{
			// The earlier link can be read, even though the model doesn't.
			name:       "earlier link",
			req:        Request{Messages: []Message{{Role: "user", Content: "Use https://example.com/api"}, {Role: "assistant", Content: "Done."}, {Role: "user", Content: "Hello"}}},
			toolChoice: nil,
		},
		{
			// The tool stays, so the cached input doesn't change, but can't be
			// used.
			name:       "no links",
			req:        Request{Messages: []Message{{Role: "user", Content: "Hello"}}},
			toolChoice: "none",
		},
		{
			// Repairs fix the problems the editor found, which needs no pages.
			name:       "repair",
			req:        Request{Messages: []Message{{Role: "user", Content: "Use https://example.com/api"}, {Role: "assistant", Content: "Done."}}, Issues: []string{"Edit 1: missing url"}},
			toolChoice: "none",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &fakePageReader{}
			assistant, bodies := fakeOpenAIOutputs(t, reader, messageOutput(`{"message": "Hi.", "edits": []}`))
			tt.req.Flow = "Blocks:"
			res, err := assistant.Respond(context.Background(), tt.req)
			require.NoError(t, err)

			body := (*bodies)[0]
			assert.Contains(t, body, "tools")
			assert.Equal(t, tt.toolChoice, body["tool_choice"])
			assert.Len(t, *bodies, 1)
			assert.Empty(t, res.Pages)
			assert.Empty(t, reader.read)
		})
	}
}

func TestRespondWithoutPageReader(t *testing.T) {
	assistant, body := fakeOpenAI(t, "completed", `{"message": "Hi.", "edits": []}`)
	_, err := assistant.Respond(context.Background(), Request{
		Flow:     "Blocks:",
		Messages: []Message{{Role: "user", Content: "Read https://example.com"}},
	})
	require.NoError(t, err)
	assert.NotContains(t, *body, "tools")
}
