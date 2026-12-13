package flowai

// outputSchema is the shape of the model's answer. Strict structured outputs
// require every field and no extra ones, so unused fields are null.
var outputSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []string{"message", "edits", "build_prompt", "fields", "template_id"},
	"properties": map[string]any{
		"message": map[string]any{
			"type":        "string",
			"description": "Answer to the user, in Markdown.",
		},
		"build_prompt": map[string]any{
			"type":        []string{"string", "null"},
			"description": "When answering without edits and suggesting a change: the request to make it, in the user's words.",
		},
		"template_id": map[string]any{
			"type":        []string{"string", "null"},
			"description": "When suggesting a template of the marketplace instead of building: its ID.",
		},
		"fields": map[string]any{
			"type":        "array",
			"description": "When asking for something only the user knows: inputs for it, at most 4. Empty otherwise.",
			"items": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []string{"label", "description", "type", "options", "default"},
				"properties": map[string]any{
					"label":       map[string]any{"type": "string"},
					"description": map[string]any{"type": "string"},
					"type": map[string]any{
						"type": "string",
						"enum": []string{"text", "number", "channel", "category", "forum", "role", "choice"},
					},
					"options": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "choice: the answers to pick from. Empty otherwise.",
					},
					"default": map[string]any{
						"type":        "string",
						"description": "A suggested value, or empty.",
					},
				},
			},
		},
		"edits": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required": []string{
					"op", "ref", "type", "id", "after", "before", "handle",
					"source", "target", "data_json", "items_json", "reconnect",
				},
				"properties": map[string]any{
					"op": map[string]any{
						"type": "string",
						"enum": []string{"add_node", "update_node", "remove_node", "connect", "disconnect"},
					},
					"ref":        nullable("string", "add_node: name of the new block, like $ban."),
					"type":       nullable("string", "add_node: block type from the catalog."),
					"id":         nullable("string", "update_node and remove_node: the block to change."),
					"after":      nullable("string", "add_node: the block the new one runs after."),
					"before":     nullable("string", "add_node: the block the new one runs before."),
					"handle":     nullable("string", "add_node, connect and disconnect: output of the earlier block. add_node and connect need it after blocks without a default output, like the yes or no output of control_if."),
					"source":     nullable("string", "connect and disconnect: the earlier block."),
					"target":     nullable("string", "connect and disconnect: the later block."),
					"data_json":  nullable("string", "add_node and update_node: settings as a JSON object."),
					"items_json": nullable("string", "add_node of a condition: settings of each branch except else, as a JSON array of objects."),
					"reconnect":  nullable("boolean", "remove_node: whether to connect the blocks after it to the block before it."),
				},
			},
		},
	},
}

func nullable(typ string, description string) map[string]any {
	return map[string]any{
		"type":        []string{typ, "null"},
		"description": description,
	}
}

// outputSchemaFor returns outputSchema, or for FormatCode the same with the
// whole flow as code instead of edits.
func outputSchemaFor(code bool) map[string]any {
	if !code {
		return outputSchema
	}
	properties := map[string]any{}
	for key, value := range outputSchema["properties"].(map[string]any) {
		if key != "edits" {
			properties[key] = value
		}
	}
	properties["code"] = nullable("string", "The whole flow as code, the way it should be after your change. null if you don't change the flow.")
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"message", "code", "build_prompt", "fields", "template_id"},
		"properties":           properties,
	}
}
