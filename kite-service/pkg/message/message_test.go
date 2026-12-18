package message

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func boolPtr(v bool) *bool  { return &v }
func colorPtr(v int) *Color { return &Color{Value: v} }

var componentsV2Message = MessageData{
	Components: []ComponentData{
		{
			ID:          1,
			Type:        ComponentTypeContainer,
			AccentColor: colorPtr(0xff0000),
			Components: []ComponentData{
				{
					ID:   2,
					Type: ComponentTypeSection,
					Components: []ComponentData{
						{ID: 3, Type: ComponentTypeTextDisplay, Content: "Hello {{user}}"},
					},
					Accessory: &ComponentData{ID: 4, Type: ComponentTypeButton, Style: 1, Label: "Click {{user}}", FlowSourceID: "flow-a"},
				},
				{ID: 5, Type: ComponentTypeSeparator, Divider: boolPtr(false), Spacing: 2},
				{
					ID:   6,
					Type: ComponentTypeMediaGallery,
					Items: []ComponentItemData{
						{Media: UnfurledMediaItemData{URL: "https://example.com/{{user}}.png"}},
					},
				},
				{
					ID:   7,
					Type: ComponentTypeActionRow,
					Components: []ComponentData{
						{ID: 8, Type: ComponentTypeButton, Style: 2, Label: "Nested", FlowSourceID: "flow-b"},
					},
				},
			},
		},
	},
}

func TestUnmarshalLegacyActionRows(t *testing.T) {
	var data MessageData
	err := json.Unmarshal([]byte(`{"content":"hi","components":[{"id":1,"components":[{"id":2,"type":2,"style":1,"label":"A"}]}]}`), &data)
	require.NoError(t, err)

	require.Len(t, data.Components, 1)
	assert.Equal(t, ComponentTypeActionRow, data.Components[0].Type)
	assert.False(t, data.IsComponentsV2())
}

func TestEachStringReplacesNestedComponents(t *testing.T) {
	data := componentsV2Message.Copy()

	err := data.EachString(func(s *string) error {
		*s = strings.ReplaceAll(*s, "{{user}}", "merlin")
		return nil
	})
	require.NoError(t, err)

	section := data.Components[0].Components[0]
	assert.Equal(t, "Hello merlin", section.Components[0].Content)
	assert.Equal(t, "Click merlin", section.Accessory.Label)
	assert.Equal(t, "https://example.com/merlin.png", data.Components[0].Components[2].Items[0].Media.URL)

	// The original must be untouched, which also covers Copy being deep.
	assert.Equal(t, "Hello {{user}}", componentsV2Message.Components[0].Components[0].Components[0].Content)
	assert.Equal(t, "Click {{user}}", componentsV2Message.Components[0].Components[0].Accessory.Label)
}

func TestEachComponentVisitsAccessoriesAndChildren(t *testing.T) {
	var ids []int
	componentsV2Message.EachComponent(func(c *ComponentData) error {
		ids = append(ids, c.ID)
		return nil
	})

	assert.ElementsMatch(t, []int{1, 2, 3, 4, 5, 6, 7, 8}, ids)
	assert.True(t, componentsV2Message.HasInteractiveComponents())
}

func TestHasInteractiveComponentsIgnoresLinkButtons(t *testing.T) {
	data := MessageData{
		Components: []ComponentData{
			{Type: ComponentTypeActionRow, Components: []ComponentData{
				{Type: ComponentTypeButton, Style: ButtonStyleLink, URL: "https://example.com"},
			}},
		},
	}

	assert.False(t, data.HasInteractiveComponents())
}

func TestHasComponentsWithoutFlow(t *testing.T) {
	data := MessageData{
		Components: []ComponentData{
			{Type: ComponentTypeActionRow, Components: []ComponentData{
				{Type: ComponentTypeButton, Style: 1, FlowSourceID: "a"},
				{Type: ComponentTypeButton, Style: ButtonStyleLink, URL: "https://example.com"},
			}},
		},
	}

	assert.False(t, HasComponentsWithoutFlow(&data, map[string]int{"a": 1}))
	assert.True(t, HasComponentsWithoutFlow(&data, map[string]int{}))
}

var collapsibleMessage = MessageData{
	Flags: FlagIsComponentsV2,
	Components: []ComponentData{{
		ID:   1,
		Type: ComponentTypeCollapsible,
		Items: []ComponentItemData{{
			Label:       "Rules for {{user}}",
			Description: "Read {{user}}",
			Expanded:    true,
			Components: []ComponentData{
				{ID: 2, Type: ComponentTypeTextDisplay, Content: "Be nice, {{user}}"},
				{ID: 3, Type: ComponentTypeActionRow, Components: []ComponentData{
					{ID: 4, Type: ComponentTypeButton, Style: 1, Label: "OK", FlowSourceID: "flow-a"},
				}},
			},
		}},
	}},
}

func TestCollapsible(t *testing.T) {
	var ids []int
	collapsibleMessage.EachComponent(func(c *ComponentData) error {
		ids = append(ids, c.ID)
		return nil
	})
	assert.ElementsMatch(t, []int{1, 2, 3, 4}, ids)
	assert.True(t, HasComponentsWithoutFlow(&collapsibleMessage, map[string]int{}))
	assert.False(t, HasComponentsWithoutFlow(&collapsibleMessage, map[string]int{"flow-a": 1}))

	data := collapsibleMessage.Copy()
	require.NoError(t, data.EachString(func(s *string) error {
		*s = strings.ReplaceAll(*s, "{{user}}", "merlin")
		return nil
	}))
	assert.Equal(t, "Rules for {{user}}", collapsibleMessage.Components[0].Items[0].Label)

	raw, err := json.Marshal(data.ToSendMessageData(ConvertOptions{}).Components)
	require.NoError(t, err)

	var got []map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))
	assert.EqualValues(t, ComponentTypeCollapsible, got[0]["type"])
	item := got[0]["items"].([]any)[0].(map[string]any)
	assert.Equal(t, "Rules for merlin", item["label"])
	assert.Equal(t, "Read merlin", item["description"])
	assert.Equal(t, true, item["expanded"])
	assert.NotContains(t, item, "media")
	children := item["components"].([]any)
	assert.Equal(t, "Be nice, merlin", children[0].(map[string]any)["content"])
	button := children[1].(map[string]any)["components"].([]any)[0].(map[string]any)
	assert.EqualValues(t, ComponentTypeButton, button["type"])
}

func TestToSendMessageDataComponentsV2(t *testing.T) {
	data := componentsV2Message.Copy()
	data.Content = "should be dropped"
	data.Embeds = []EmbedData{{Description: "should be dropped"}}

	send := data.ToSendMessageData(ConvertOptions{
		ComponentIDFactory: func(c *ComponentData) discord.ComponentID {
			return discord.ComponentID(c.FlowSourceID)
		},
	})

	assert.NotZero(t, send.Flags&discord.IsComponentsV2)
	assert.Empty(t, send.Content)
	assert.Empty(t, send.Embeds)

	raw, err := json.Marshal(send.Components)
	require.NoError(t, err)

	var got []map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))
	require.Len(t, got, 1)

	container := got[0]
	assert.EqualValues(t, 17, container["type"])
	assert.EqualValues(t, 0xff0000, container["accent_color"])

	children := container["components"].([]any)
	require.Len(t, children, 4)

	section := children[0].(map[string]any)
	assert.EqualValues(t, 9, section["type"])
	accessory := section["accessory"].(map[string]any)
	assert.Equal(t, "flow-a", accessory["custom_id"])

	separator := children[1].(map[string]any)
	assert.Equal(t, false, separator["divider"])
	assert.EqualValues(t, 2, separator["spacing"])

	row := children[3].(map[string]any)
	assert.EqualValues(t, 1, row["type"])
	assert.Equal(t, "flow-b", row["components"].([]any)[0].(map[string]any)["custom_id"])
}

func TestToEditMessageDataComponentsV2ClearsContent(t *testing.T) {
	data := componentsV2Message.Copy()
	data.Content = "old"

	edit := data.ToEditMessageData(ConvertOptions{})

	raw, err := json.Marshal(edit)
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))

	assert.Contains(t, got, "content")
	assert.Nil(t, got["content"])
	assert.Equal(t, []any{}, got["embeds"])
	assert.EqualValues(t, discord.IsComponentsV2, got["flags"])
}

func TestEmbedTimestampNow(t *testing.T) {
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	sentAt := time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC)
	data := MessageData{Embeds: []EmbedData{
		{Description: "now", Timestamp: &fixed, TimestampNow: true},
		{Description: "fixed", Timestamp: &fixed},
	}}

	edit := data.ToEditMessageData(ConvertOptions{SentAt: sentAt})
	require.Len(t, *edit.Embeds, 2)
	assert.True(t, (*edit.Embeds)[0].Timestamp.Time().Equal(sentAt))
	assert.True(t, (*edit.Embeds)[1].Timestamp.Time().Equal(fixed))

	send := data.ToSendMessageData(ConvertOptions{})
	assert.WithinDuration(t, time.Now(), send.Embeds[0].Timestamp.Time(), time.Minute)
}

func TestToSendMessageDataClassic(t *testing.T) {
	data := MessageData{
		Content: "hi",
		Components: []ComponentData{
			{Type: ComponentTypeActionRow, Components: []ComponentData{
				{Type: ComponentTypeButton, Style: 1, Label: "A", FlowSourceID: "flow-a"},
			}},
		},
	}

	send := data.ToSendMessageData(ConvertOptions{})

	assert.Zero(t, send.Flags&discord.IsComponentsV2)
	assert.Equal(t, "hi", send.Content)
	require.Len(t, send.Components, 1)
}

func TestToSendMessageDataStringSelect(t *testing.T) {
	data := MessageData{
		Components: []ComponentData{
			{Type: ComponentTypeActionRow, Components: []ComponentData{
				{
					ID:           7,
					Type:         ComponentTypeStringSelect,
					Placeholder:  "Pick one",
					MinValues:    1,
					MaxValues:    2,
					FlowSourceID: "flow-select",
					Options: []ComponentSelectOptionData{
						{Label: "Red", Value: "red"},
						{Label: "Blue", Value: "blue"},
					},
				},
			}},
		},
	}

	assert.True(t, data.HasInteractiveComponents())

	send := data.ToSendMessageData(ConvertOptions{})
	raw, err := json.Marshal(send.Components)
	require.NoError(t, err)

	var got []map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))

	sel := got[0]["components"].([]any)[0].(map[string]any)
	assert.EqualValues(t, 3, sel["type"])
	assert.Equal(t, "flow-select", sel["custom_id"])
	assert.Equal(t, "Pick one", sel["placeholder"])
	assert.EqualValues(t, 1, sel["min_values"])
	assert.EqualValues(t, 2, sel["max_values"])

	options := sel["options"].([]any)
	assert.Equal(t, "red", options[0].(map[string]any)["value"])
	assert.Equal(t, "blue", options[1].(map[string]any)["value"])
}

func TestToSendMessageDataEntitySelects(t *testing.T) {
	selectTypes := []int{
		ComponentTypeUserSelect,
		ComponentTypeRoleSelect,
		ComponentTypeMentionableSelect,
		ComponentTypeChannelSelect,
	}

	for _, selectType := range selectTypes {
		data := MessageData{
			Components: []ComponentData{
				{Type: ComponentTypeActionRow, Components: []ComponentData{
					{
						ID:           7,
						Type:         selectType,
						Placeholder:  "Pick some",
						MinValues:    1,
						MaxValues:    3,
						ChannelTypes: []int{0, 2},
						FlowSourceID: "flow-select",
					},
				}},
			},
		}

		assert.True(t, data.HasInteractiveComponents())

		send := data.ToSendMessageData(ConvertOptions{})
		raw, err := json.Marshal(send.Components)
		require.NoError(t, err)

		var got []map[string]any
		require.NoError(t, json.Unmarshal(raw, &got))

		sel := got[0]["components"].([]any)[0].(map[string]any)
		assert.EqualValues(t, selectType, sel["type"])
		assert.Equal(t, "flow-select", sel["custom_id"])
		assert.Equal(t, "Pick some", sel["placeholder"])
		assert.EqualValues(t, 1, sel["min_values"])
		assert.EqualValues(t, 3, sel["max_values"])
		assert.NotContains(t, sel, "options")

		// Only channel selects can be limited to channel types.
		if selectType == ComponentTypeChannelSelect {
			assert.Equal(t, []any{float64(0), float64(2)}, sel["channel_types"])
		} else {
			assert.NotContains(t, sel, "channel_types")
		}
	}
}

func TestToEditInteractionResponseDataComponentsV2(t *testing.T) {
	data := componentsV2Message.Copy()
	data.Content = "old"

	edit := data.ToEditInteractionResponseData(ConvertOptions{
		ComponentIDFactory: func(c *ComponentData) discord.ComponentID {
			return discord.ComponentID(c.FlowSourceID)
		},
	})

	raw, err := json.Marshal(edit)
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))

	assert.Contains(t, got, "content")
	assert.Nil(t, got["content"])
	assert.Equal(t, []any{}, got["embeds"])
	assert.EqualValues(t, discord.IsComponentsV2, got["flags"])
}

func TestContainerBlackAccentColor(t *testing.T) {
	data := MessageData{
		Flags: int(discord.IsComponentsV2),
		Components: []ComponentData{{
			Type:        ComponentTypeContainer,
			AccentColor: colorPtr(0),
			Components:  []ComponentData{{Type: ComponentTypeTextDisplay, Content: "hi"}},
		}},
	}

	raw, err := json.Marshal(data.ToSendMessageData(ConvertOptions{}).Components)
	require.NoError(t, err)

	var got []map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))
	assert.Contains(t, got[0], "accent_color")
	assert.EqualValues(t, 0, got[0]["accent_color"])
}

func TestThumbnailSize(t *testing.T) {
	data := MessageData{
		Flags: int(discord.IsComponentsV2),
		Components: []ComponentData{{
			Type:       ComponentTypeSection,
			Components: []ComponentData{{Type: ComponentTypeTextDisplay, Content: "hi"}},
			Accessory:  &ComponentData{Type: ComponentTypeThumbnail, Media: &UnfurledMediaItemData{URL: "https://example.com/a.png"}, Size: 4},
		}},
	}

	raw, err := json.Marshal(data.ToSendMessageData(ConvertOptions{}).Components)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"size":4`)
}

// Edits can only set suppress embeds and components v2, so send-only flags
// like ephemeral must not end up in the request.
func TestEditDataOnlyKeepsEditableFlags(t *testing.T) {
	data := MessageData{
		Flags: int(discord.EphemeralMessage | discord.SuppressNotifications | discord.SuppressEmbeds),
	}

	edit := data.ToEditMessageData(ConvertOptions{})
	if assert.NotNil(t, edit.Flags) {
		assert.Equal(t, discord.SuppressEmbeds, *edit.Flags)
	}

	data.Flags = int(discord.EphemeralMessage)
	assert.Nil(t, data.ToEditMessageData(ConvertOptions{}).Flags)
	assert.Nil(t, data.ToEditInteractionResponseData(ConvertOptions{}).Flags)
}

func TestAllowedMentionsRepliedUser(t *testing.T) {
	sent := (&MessageData{Content: "Hi"}).ToSendMessageData(ConvertOptions{})
	assert.Equal(t, []api.AllowedMentionType{api.AllowUserMention}, sent.AllowedMentions.Parse)
	assert.False(t, *sent.AllowedMentions.RepliedUser)

	on := &MessageData{
		Content:         "Hi",
		AllowedMentions: &AllowedMentionsData{Parse: []string{}, RepliedUser: true},
	}
	sent = on.ToSendMessageData(ConvertOptions{})
	assert.Empty(t, sent.AllowedMentions.Parse)
	assert.True(t, *sent.AllowedMentions.RepliedUser)
}

var overflowMenuMessage = MessageData{
	Flags: int(discord.IsComponentsV2),
	Components: []ComponentData{{
		ID:   1,
		Type: ComponentTypeActionRow,
		Components: []ComponentData{{
			ID:   2,
			Type: ComponentTypeOverflowMenu,
			Groups: []ComponentGroupData{{
				Label: "Actions for {{user}}",
				Components: []ComponentData{
					{ID: 3, Type: ComponentTypeMenuItem, Style: 2, Label: "Delete", Description: "Delete it, {{user}}", FlowSourceID: "flow-a"},
					{ID: 4, Type: ComponentTypeMenuItem, Style: MenuItemStyleLink, Label: "Docs", URL: "https://kite.onl/docs", FlowSourceID: "flow-b"},
				},
			}},
		}},
	}},
}

func TestOverflowMenu(t *testing.T) {
	var ids []int
	overflowMenuMessage.EachComponent(func(c *ComponentData) error {
		ids = append(ids, c.ID)
		return nil
	})
	assert.ElementsMatch(t, []int{1, 2, 3, 4}, ids)
	assert.True(t, HasComponentsWithoutFlow(&overflowMenuMessage, map[string]int{}))
	assert.False(t, HasComponentsWithoutFlow(&overflowMenuMessage, map[string]int{"flow-a": 1}))

	data := overflowMenuMessage.Copy()
	require.NoError(t, data.EachString(func(s *string) error {
		*s = strings.ReplaceAll(*s, "{{user}}", "merlin")
		return nil
	}))
	assert.Equal(t, "Actions for {{user}}", overflowMenuMessage.Components[0].Components[0].Groups[0].Label)

	raw, err := json.Marshal(data.ToSendMessageData(ConvertOptions{
		ComponentIDFactory: func(c *ComponentData) discord.ComponentID {
			return discord.ComponentID("custom-" + c.FlowSourceID)
		},
	}).Components)
	require.NoError(t, err)

	var got []map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))
	menu := got[0]["components"].([]any)[0].(map[string]any)
	assert.EqualValues(t, ComponentTypeOverflowMenu, menu["type"])
	group := menu["groups"].([]any)[0].(map[string]any)
	assert.Equal(t, "Actions for merlin", group["label"])
	items := group["components"].([]any)
	item := items[0].(map[string]any)
	assert.EqualValues(t, ComponentTypeMenuItem, item["type"])
	assert.EqualValues(t, 2, item["style"])
	assert.Equal(t, "Delete it, merlin", item["description"])
	assert.Equal(t, "custom-flow-a", item["custom_id"])
	link := items[1].(map[string]any)
	assert.Equal(t, "https://kite.onl/docs", link["url"])
	assert.NotContains(t, link, "custom_id")
}
