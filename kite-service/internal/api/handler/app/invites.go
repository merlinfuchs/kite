package app

import (
	"errors"
	"slices"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
)

// HandleUserInviteList lists the invites of the current user to other apps.
func (h *AppHandler) HandleUserInviteList(c *handler.Context) (*wire.UserCollaboratorInviteListResponse, error) {
	user, err := h.userStore.User(c.Context(), c.Session.UserID)
	if err != nil {
		return nil, err
	}

	invites, err := h.appStore.CollaboratorInvitesByUser(c.Context(), user.ID, user.DiscordUsername, time.Now().UTC())
	if err != nil {
		return nil, err
	}

	res := make(wire.UserCollaboratorInviteListResponse, len(invites))
	for i, invite := range invites {
		res[i] = wire.UserCollaboratorInviteToWire(invite)
	}

	return &res, nil
}

// HandleUserInviteAccept makes the current user a collaborator of the app that
// invited them.
func (h *AppHandler) HandleUserInviteAccept(c *handler.Context) (*wire.UserCollaboratorInviteAcceptResponse, error) {
	user, err := h.userStore.User(c.Context(), c.Session.UserID)
	if err != nil {
		return nil, err
	}

	appID := c.Param("appID")
	now := time.Now().UTC()

	invites, err := h.appStore.CollaboratorInvitesByUser(c.Context(), user.ID, user.DiscordUsername, now)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(invites, func(invite *model.AppCollaboratorInvite) bool { return invite.AppID == appID }) {
		return nil, handler.ErrNotFound("unknown_invite", "Invite not found, it might have expired or been revoked")
	}

	_, err = h.appStore.Collaborator(c.Context(), appID, user.ID)
	if err == nil {
		if err := h.appStore.DeclineCollaboratorInvite(c.Context(), appID, user.ID, user.DiscordUsername); err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
		return nil, handler.ErrBadRequest("already_collaborator", "You're already a collaborator of this app")
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}

	// The app's plan might have changed since the invite.
	features, err := h.planManager.AppFeatures(c.Context(), appID)
	if err != nil {
		return nil, err
	}
	if features.MaxCollaborators != 0 {
		collaborators, err := h.appStore.CollaboratorsByApp(c.Context(), appID)
		if err != nil {
			return nil, err
		}
		// The owner and the new collaborator count too.
		if len(collaborators)+2 > features.MaxCollaborators {
			return nil, handler.ErrBadRequest("resource_limit", "This app has no free collaborator seats anymore. Ask its owner to upgrade its plan or remove a collaborator.")
		}
	}

	collaborator, err := h.appStore.AcceptCollaboratorInvite(c.Context(), appID, user.ID, user.DiscordUsername, now)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, handler.ErrNotFound("unknown_invite", "Invite not found, it might have expired or been revoked")
		}
		return nil, err
	}
	collaborator.User = user

	return wire.CollaboratorToWire(collaborator), nil
}

// HandleUserInviteDecline deletes the invite of the current user to the app.
func (h *AppHandler) HandleUserInviteDecline(c *handler.Context) (*wire.UserCollaboratorInviteDeclineResponse, error) {
	user, err := h.userStore.User(c.Context(), c.Session.UserID)
	if err != nil {
		return nil, err
	}

	err = h.appStore.DeclineCollaboratorInvite(c.Context(), c.Param("appID"), user.ID, user.DiscordUsername)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, handler.ErrNotFound("unknown_invite", "Invite not found")
		}
		return nil, err
	}

	return &wire.UserCollaboratorInviteDeclineResponse{}, nil
}
