package message

import (
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
)

type ConvertOptions struct {
	ComponentIDFactory componentIDFactory
	// SentAt replaces the current time for embeds with TimestampNow, so an edit
	// keeps the time the message was sent.
	SentAt time.Time
}

func (m *MessageData) ToSendMessageData(opts ConvertOptions) api.SendMessageData {
	if m == nil {
		return api.SendMessageData{}
	}

	data := api.SendMessageData{
		Content:         m.Content,
		Flags:           m.messageFlags(),
		Embeds:          m.toEmbeds(opts),
		Components:      m.toComponents(opts),
		AllowedMentions: m.AllowedMentions.ToAllowedMentions(),
	}

	if m.IsComponentsV2() {
		data.Content = ""
		data.Embeds = nil
	}

	return data
}

func (m *MessageData) ToEditMessageData(opts ConvertOptions) api.EditMessageData {
	if m == nil {
		return api.EditMessageData{}
	}

	embeds := m.toEmbeds(opts)
	components := m.toComponents(opts)

	// Discord only lets edits set these flags. Others, like ephemeral or
	// suppress notifications, only apply when the message is sent.
	var flags *discord.MessageFlags
	if f := m.messageFlags() & (discord.SuppressEmbeds | discord.IsComponentsV2); f != 0 {
		flags = &f
	}

	data := api.EditMessageData{
		Content:         option.NewNullableString(m.Content),
		Flags:           flags,
		Embeds:          &embeds,
		Components:      &components,
		AllowedMentions: m.AllowedMentions.ToAllowedMentions(),
	}

	if m.IsComponentsV2() {
		// Content and embeds have to be cleared when a classic message is turned into a components v2 message.
		data.Content = option.NullString
		data.Embeds = &[]discord.Embed{}
	}

	return data
}

func (m *MessageData) ToEditInteractionResponseData(opts ConvertOptions) api.EditInteractionResponseData {
	edit := m.ToEditMessageData(opts)

	return api.EditInteractionResponseData{
		Content:         edit.Content,
		Embeds:          edit.Embeds,
		Components:      edit.Components,
		AllowedMentions: edit.AllowedMentions,
		// A deferred response isn't components v2 yet, so the edit has to set the flag.
		Flags: edit.Flags,
	}
}

func (m *MessageData) ToInteractionResponseData(opts ConvertOptions) api.InteractionResponseData {
	if m == nil {
		return api.InteractionResponseData{}
	}

	embeds := m.toEmbeds(opts)
	components := m.toComponents(opts)

	data := api.InteractionResponseData{
		Content:         option.NewNullableString(m.Content),
		Flags:           m.messageFlags(),
		Embeds:          &embeds,
		Components:      &components,
		AllowedMentions: m.AllowedMentions.ToAllowedMentions(),
	}

	if m.IsComponentsV2() {
		data.Content = option.NullString
		data.Embeds = &[]discord.Embed{}
	}

	return data
}

func (m *MessageData) messageFlags() discord.MessageFlags {
	flags := discord.MessageFlags(m.Flags)
	if m.IsComponentsV2() {
		flags |= discord.IsComponentsV2
	}
	return flags
}

func (m *MessageData) toEmbeds(opts ConvertOptions) []discord.Embed {
	sentAt := opts.SentAt
	if sentAt.IsZero() {
		sentAt = time.Now()
	}

	embeds := make([]discord.Embed, len(m.Embeds))
	for i, embed := range m.Embeds {
		embeds[i] = embed.ToEmbed(sentAt)
	}
	return embeds
}

func (m *MessageData) toComponents(opts ConvertOptions) discord.TopLevelComponents {
	components := make(discord.TopLevelComponents, 0, len(m.Components))
	for i := range m.Components {
		if c, ok := m.Components[i].ToComponent(opts).(discord.TopLevelComponent); ok {
			components = append(components, c)
		}
	}
	return components
}

func (m *EmbedData) ToEmbed(sentAt time.Time) discord.Embed {
	if m == nil {
		return discord.Embed{}
	}

	fields := make([]discord.EmbedField, len(m.Fields))
	for i, field := range m.Fields {
		fields[i] = field.ToEmbedField()
	}

	var timestamp discord.Timestamp
	if m.TimestampNow {
		timestamp = discord.NewTimestamp(sentAt)
	} else if m.Timestamp != nil {
		timestamp = discord.NewTimestamp(*m.Timestamp)
	}

	return discord.Embed{
		Title:       m.Title,
		Description: m.Description,
		URL:         m.URL,
		Timestamp:   timestamp,
		Color:       discord.Color(m.Color.Value),
		Footer:      m.Footer.ToEmbedFooter(),
		Image:       m.Image.ToEmbedImage(),
		Thumbnail:   m.Thumbnail.ToEmbedThumbnail(),
		Author:      m.Author.ToEmbedAuthor(),
		Fields:      fields,
	}
}

func (f *EmbedFieldData) ToEmbedField() discord.EmbedField {
	if f == nil {
		return discord.EmbedField{}
	}

	if f == nil {
		return discord.EmbedField{}
	}

	return discord.EmbedField{
		Name:   f.Name,
		Value:  f.Value,
		Inline: f.Inline,
	}
}

func (f *EmbedFooterData) ToEmbedFooter() *discord.EmbedFooter {
	if f == nil {
		return nil
	}

	return &discord.EmbedFooter{
		Text: f.Text,
		Icon: f.IconURL,
	}
}

func (i *EmbedImageData) ToEmbedImage() *discord.EmbedImage {
	if i == nil {
		return nil
	}

	return &discord.EmbedImage{
		URL: i.URL,
	}
}

func (t *EmbedThumbnailData) ToEmbedThumbnail() *discord.EmbedThumbnail {
	if t == nil {
		return nil
	}

	return &discord.EmbedThumbnail{
		URL: t.URL,
	}
}

func (a *EmbedAuthorData) ToEmbedAuthor() *discord.EmbedAuthor {
	if a == nil {
		return nil
	}

	return &discord.EmbedAuthor{
		Name: a.Name,
		URL:  a.URL,
		Icon: a.IconURL,
	}
}

// ToComponent converts the component to its arikawa representation, returning nil for unsupported types.
func (c *ComponentData) ToComponent(opts ConvertOptions) discord.Component {
	if c == nil {
		return nil
	}

	switch c.Type {
	case ComponentTypeActionRow:
		row := make(discord.ActionRowComponent, 0, len(c.Components))
		for i := range c.Components {
			if ic, ok := c.Components[i].ToComponent(opts).(discord.InteractiveComponent); ok {
				row = append(row, ic)
			}
		}
		return &row
	case ComponentTypeButton:
		return c.toButton(opts)
	case ComponentTypeStringSelect:
		return c.toStringSelect(opts)
	case ComponentTypeUserSelect:
		return &discord.UserSelectComponent{
			CustomID:    c.customID(opts),
			Placeholder: c.Placeholder,
			ValueLimits: [2]int{c.MinValues, c.MaxValues},
			Disabled:    c.Disabled,
		}
	case ComponentTypeRoleSelect:
		return &discord.RoleSelectComponent{
			CustomID:    c.customID(opts),
			Placeholder: c.Placeholder,
			ValueLimits: [2]int{c.MinValues, c.MaxValues},
			Disabled:    c.Disabled,
		}
	case ComponentTypeMentionableSelect:
		return &discord.MentionableSelectComponent{
			CustomID:    c.customID(opts),
			Placeholder: c.Placeholder,
			ValueLimits: [2]int{c.MinValues, c.MaxValues},
			Disabled:    c.Disabled,
		}
	case ComponentTypeChannelSelect:
		channelTypes := make([]discord.ChannelType, len(c.ChannelTypes))
		for i, t := range c.ChannelTypes {
			channelTypes[i] = discord.ChannelType(t)
		}
		return &discord.ChannelSelectComponent{
			CustomID:     c.customID(opts),
			ChannelTypes: channelTypes,
			Placeholder:  c.Placeholder,
			ValueLimits:  [2]int{c.MinValues, c.MaxValues},
			Disabled:     c.Disabled,
		}
	case ComponentTypeSection:
		return &discord.SectionComponent{
			Components: c.childComponents(opts),
			Accessory:  c.Accessory.ToComponent(opts),
		}
	case ComponentTypeTextDisplay:
		return &discord.TextDisplayComponent{
			Content: c.Content,
		}
	case ComponentTypeThumbnail:
		return &discord.ThumbnailComponent{
			Media:       c.Media.toUnfurledMediaItem(),
			Description: c.Description,
			Spoiler:     c.Spoiler,
			Size:        discord.ThumbnailSize(c.Size),
		}
	case ComponentTypeMediaGallery:
		items := make([]discord.MediaGalleryComponentItem, len(c.Items))
		for i, item := range c.Items {
			items[i] = discord.MediaGalleryComponentItem{
				Media:       item.Media.toUnfurledMediaItem(),
				Description: item.Description,
				Spoiler:     item.Spoiler,
			}
		}
		return &discord.MediaGalleryComponent{
			Items: items,
		}
	case ComponentTypeFile:
		return &discord.FileComponent{
			File:    c.File.toUnfurledMediaItem(),
			Spoiler: c.Spoiler,
		}
	case ComponentTypeSeparator:
		return &discord.SeparatorComponent{
			Divider: option.Bool(c.Divider),
			Spacing: discord.SeparatorComponentSpacing(c.Spacing),
		}
	case ComponentTypeContainer:
		var accentColor *discord.Color
		// A color that is still a placeholder is left out.
		if c.AccentColor != nil && c.AccentColor.Template == "" {
			color := discord.Color(c.AccentColor.Value)
			accentColor = &color
		}
		return &discord.ContainerComponent{
			Components:  c.childComponents(opts),
			AccentColor: accentColor,
			Spoiler:     c.Spoiler,
		}
	case ComponentTypeCollapsible:
		items := make([]discord.CollapsibleItem, len(c.Items))
		for i, item := range c.Items {
			items[i] = discord.CollapsibleItem{
				Label:       item.Label,
				Description: item.Description,
				Expanded:    item.Expanded,
				Components:  toComponents(item.Components, opts),
			}
		}
		return &discord.CollapsibleComponent{
			Items: items,
		}
	case ComponentTypeOverflowMenu:
		groups := make([]discord.OverflowMenuGroup, len(c.Groups))
		for i, group := range c.Groups {
			items := make([]discord.MenuActionItemComponent, len(group.Components))
			for j := range group.Components {
				items[j] = *group.Components[j].toMenuItem(opts)
			}
			groups[i] = discord.OverflowMenuGroup{
				Label:      group.Label,
				Components: items,
			}
		}
		return &discord.OverflowMenuComponent{
			Groups: groups,
		}
	case ComponentTypeMenuItem:
		return c.toMenuItem(opts)
	}

	return nil
}

func (c *ComponentData) toMenuItem(opts ConvertOptions) *discord.MenuActionItemComponent {
	item := &discord.MenuActionItemComponent{
		Style:       discord.MenuActionItemStyle(c.Style),
		Label:       c.Label,
		Description: c.Description,
		Emoji:       c.Emoji.ToEmoji(),
		Disabled:    c.Disabled,
	}
	if c.Style == MenuItemStyleLink {
		item.URL = c.URL
	} else {
		item.CustomID = c.customID(opts)
	}
	return item
}

func (c *ComponentData) childComponents(opts ConvertOptions) []discord.Component {
	return toComponents(c.Components, opts)
}

func toComponents(components []ComponentData, opts ConvertOptions) []discord.Component {
	res := make([]discord.Component, 0, len(components))
	for i := range components {
		if child := components[i].ToComponent(opts); child != nil {
			res = append(res, child)
		}
	}
	return res
}

func (c *ComponentData) toButton(opts ConvertOptions) *discord.ButtonComponent {
	var style discord.ButtonComponentStyle
	switch c.Style {
	case 2:
		style = discord.SecondaryButtonStyle()
	case 3:
		style = discord.SuccessButtonStyle()
	case 4:
		style = discord.DangerButtonStyle()
	case ButtonStyleLink:
		style = discord.LinkButtonStyle(c.URL)
	default:
		style = discord.PrimaryButtonStyle()
	}

	var customID discord.ComponentID
	if c.Style != ButtonStyleLink {
		customID = c.customID(opts)
	}

	return &discord.ButtonComponent{
		Style:    style,
		Label:    c.Label,
		Emoji:    c.Emoji.ToEmoji(),
		Disabled: c.Disabled,
		CustomID: customID,
	}
}

func (c *ComponentData) toStringSelect(opts ConvertOptions) *discord.StringSelectComponent {
	options := make([]discord.SelectOption, len(c.Options))
	for i, option := range c.Options {
		options[i] = discord.SelectOption{
			Label:       option.Label,
			Value:       option.Value,
			Description: option.Description,
			Emoji:       option.Emoji.ToEmoji(),
			Default:     option.Default,
		}
	}

	return &discord.StringSelectComponent{
		CustomID:    c.customID(opts),
		Options:     options,
		Placeholder: c.Placeholder,
		ValueLimits: [2]int{c.MinValues, c.MaxValues},
		Disabled:    c.Disabled,
	}
}

func (c *ComponentData) customID(opts ConvertOptions) discord.ComponentID {
	if opts.ComponentIDFactory != nil {
		return opts.ComponentIDFactory(c)
	}
	return discord.ComponentID(c.FlowSourceID)
}

func (m *UnfurledMediaItemData) toUnfurledMediaItem() discord.UnfurledMediaitem {
	if m == nil {
		return discord.UnfurledMediaitem{}
	}

	return discord.UnfurledMediaitem{
		URL: m.URL,
	}
}

func (e *ComponentEmojiData) ToEmoji() *discord.ComponentEmoji {
	if e == nil {
		return nil
	}

	id, _ := discord.ParseSnowflake(e.ID)

	return &discord.ComponentEmoji{
		Name:     e.Name,
		ID:       discord.EmojiID(id),
		Animated: e.Animated,
	}
}

func (a *AllowedMentionsData) ToAllowedMentions() *api.AllowedMentions {
	if a == nil {
		a = &AllowedMentionsData{Parse: []string{string(api.AllowUserMention)}}
	}

	parse := make([]api.AllowedMentionType, len(a.Parse))
	for i, p := range a.Parse {
		parse[i] = api.AllowedMentionType(p)
	}

	repliedUser := a.RepliedUser

	return &api.AllowedMentions{
		Parse:       parse,
		RepliedUser: &repliedUser,
	}
}

type componentIDFactory func(component *ComponentData) discord.ComponentID
