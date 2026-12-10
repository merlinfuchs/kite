package message

import (
	"fmt"
	"strconv"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/pkg/message"
)

// maxFlowInstances caps how many flow-sent instances are listed, since flows
// can send a template many times. The web dashboard mirrors it.
const maxFlowInstances = 100

func (h *MessageHandler) HandleMessageInstanceList(c *handler.Context) (*wire.MessageInstanceListResponse, error) {
	var instances []*model.MessageInstance
	var err error
	if c.Query("sent_by") == "flow" {
		instances, err = h.messageInstanceStore.FlowMessageInstancesByMessage(c.Context(), c.App.ID, c.Message.ID, maxFlowInstances)
	} else {
		instances, err = h.messageInstanceStore.MessageInstancesByMessage(c.Context(), c.App.ID, c.Message.ID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get message instances: %w", err)
	}

	res := make([]*wire.MessageInstance, len(instances))
	for i, instance := range instances {
		res[i] = wire.MessageInstanceToWire(instance)
	}

	return &res, nil
}

func (h *MessageHandler) HandleMessageInstanceCreate(c *handler.Context, req wire.MessageInstanceCreateRequest) (*wire.MessageInstanceCreateResponse, error) {
	client, err := h.appStateManager.AppClient(c.Context(), c.App.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app client: %w", err)
	}

	channelID, _ := strconv.ParseUint(req.DiscordChannelID, 10, 64)

	messageData, err := evalPlaceholders(c.Context(), &c.Message.Data, req.DiscordGuildID, req.DiscordChannelID, time.Now())
	if err != nil {
		return nil, err
	}

	data := messageData.ToSendMessageData(message.ConvertOptions{})
	data.Files, err = h.attachmentsToFiles(c.Context(), c.Message.Data.Attachments)
	if err != nil {
		return nil, fmt.Errorf("failed to get attachments: %w", err)
	}

	// The channel the message ends up in, which is the new thread for forum posts.
	instanceChannelID := req.DiscordChannelID
	var messageID discord.MessageID

	if req.ThreadName != "" {
		tagIDs := make([]discord.TagID, 0, len(req.AppliedTags))
		for _, tag := range req.AppliedTags {
			id, _ := strconv.ParseUint(tag, 10, 64)
			tagIDs = append(tagIDs, discord.TagID(id))
		}

		thread, err := client.StartThreadInForum(discord.ChannelID(channelID), api.StartForumThreadData{
			Name:        req.ThreadName,
			AppliedTags: tagIDs,
			Message:     data,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create forum post: %w", err)
		}

		// The first message of a forum post has the same ID as the post.
		instanceChannelID = thread.ID.String()
		messageID = discord.MessageID(thread.ID)
	} else {
		msg, err := client.SendMessageComplex(discord.ChannelID(channelID), data)
		if err != nil {
			return nil, fmt.Errorf("failed to send message: %w", err)
		}
		messageID = msg.ID
	}

	instance, err := h.messageInstanceStore.CreateMessageInstance(c.Context(), c.App.ID, &model.MessageInstance{
		MessageID:        c.Message.ID,
		DiscordGuildID:   req.DiscordGuildID,
		DiscordChannelID: instanceChannelID,
		DiscordMessageID: messageID.String(),
		FlowSources:      c.Message.FlowSources,
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create message instance: %w", err)
	}

	return wire.MessageInstanceToWire(instance), nil
}

func (h *MessageHandler) HandleMessageInstanceUpdate(c *handler.Context) (*wire.MessageInstanceUpdateResponse, error) {
	instanceID, _ := strconv.ParseUint(c.Param("instanceID"), 10, 64)

	instance, err := h.messageInstanceStore.MessageInstance(c.Context(), c.App.ID, c.Message.ID, instanceID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, handler.ErrNotFound("message_instance_not_found", "message instance not found")
		}
		return nil, fmt.Errorf("failed to get message instance: %w", err)
	}

	if instance.Ephemeral {
		return nil, handler.ErrBadRequest("message_instance_ephemeral", "ephemeral messages can't be updated")
	}

	client, err := h.appStateManager.AppClient(c.Context(), c.App.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app client: %w", err)
	}

	channelID, _ := strconv.ParseUint(instance.DiscordChannelID, 10, 64)
	messageID, _ := strconv.ParseUint(instance.DiscordMessageID, 10, 64)

	sentAt := discord.MessageID(messageID).Time()
	messageData, err := evalPlaceholders(c.Context(), &c.Message.Data, instance.DiscordGuildID, instance.DiscordChannelID, sentAt)
	if err != nil {
		return nil, err
	}

	data := messageData.ToEditMessageData(message.ConvertOptions{
		SentAt: sentAt,
	})
	// The sent message is made to match the template, so embeds hidden before
	// show again unless the template still hides them. Edits otherwise leave
	// the flags out when none are set.
	if data.Flags == nil {
		data.Flags = new(discord.MessageFlags)
	}
	data.Attachments = &[]discord.Attachment{}
	data.Files, err = h.attachmentsToFiles(c.Context(), c.Message.Data.Attachments)
	if err != nil {
		return nil, fmt.Errorf("failed to get attachments: %w", err)
	}

	_, err = client.EditMessageComplex(discord.ChannelID(channelID), discord.MessageID(messageID), data)
	if err != nil {
		return nil, fmt.Errorf("failed to edit message: %w", err)
	}

	instance, err = h.messageInstanceStore.UpdateMessageInstance(c.Context(), c.App.ID, &model.MessageInstance{
		ID:          instance.ID,
		MessageID:   instance.MessageID,
		FlowSources: c.Message.FlowSources,
		UpdatedAt:   time.Now().UTC(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update message instance: %w", err)
	}

	return wire.MessageInstanceToWire(instance), nil
}

func (h *MessageHandler) HandleMessageInstanceDelete(c *handler.Context) (*wire.MessageInstanceDeleteResponse, error) {
	instanceID, _ := strconv.ParseUint(c.Param("instanceID"), 10, 64)

	err := h.messageInstanceStore.DeleteMessageInstance(c.Context(), c.App.ID, c.Message.ID, instanceID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, handler.ErrNotFound("message_instance_not_found", "message instance not found")
		}
		return nil, fmt.Errorf("failed to get message instance: %w", err)
	}

	return &wire.MessageInstanceDeleteResponse{}, nil
}
