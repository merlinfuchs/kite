package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kitecloud/kite/kite-service/internal/db/postgres/pgmodel"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"gopkg.in/guregu/null.v4"
)

func (c *Client) AllApps(ctx context.Context) ([]*model.App, error) {
	rows, err := c.Q.GetAllApps(ctx)
	if err != nil {
		return nil, err
	}

	apps := make([]*model.App, len(rows))
	for i, row := range rows {
		app, err := rowToApp(row)
		if err != nil {
			return nil, err
		}
		apps[i] = app
	}

	return apps, nil
}

func (c *Client) AppsByUser(ctx context.Context, userID string) ([]*model.App, error) {
	rows, err := c.Q.GetAppsByCollaborator(ctx, userID)
	if err != nil {
		return nil, err
	}

	apps := make([]*model.App, len(rows))
	for i, row := range rows {
		app, err := rowToApp(row)
		if err != nil {
			return nil, err
		}
		apps[i] = app
	}

	return apps, nil
}

func (c *Client) CountAppsByUser(ctx context.Context, userID string, withAppID string, now time.Time) (model.AppCounts, error) {
	res, err := c.Q.CountAppsByOwner(ctx, pgmodel.CountAppsByOwnerParams{
		Now:         pgtype.Timestamp{Time: now, Valid: true},
		OwnerUserID: userID,
		WithAppID:   withAppID,
	})
	if err != nil {
		return model.AppCounts{}, err
	}
	return model.AppCounts{Total: int(res.Total), Free: int(res.Free)}, nil
}

func (c *Client) App(ctx context.Context, id string) (*model.App, error) {
	row, err := c.Q.GetApp(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}

	return rowToApp(row)
}

func (c *Client) AppDiscordUserInstallCount(ctx context.Context, id string) (null.Int, error) {
	count, err := c.Q.GetAppDiscordUserInstallCount(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return null.Int{}, store.ErrNotFound
		}
		return null.Int{}, err
	}

	return null.NewInt(int64(count.Int32), count.Valid), nil
}

func (c *Client) AppCredentials(ctx context.Context, id string) (*model.AppCredentials, error) {
	row, err := c.Q.GetAppCredentials(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}

	return &model.AppCredentials{
		DiscordID:    row.DiscordID.String,
		DiscordToken: row.DiscordToken.String,
	}, nil
}

func (c *Client) CreateApp(ctx context.Context, app *model.App) (*model.App, error) {
	row, err := c.Q.CreateApp(ctx, pgmodel.CreateAppParams{
		ID:   app.ID,
		Name: app.Name,
		Description: pgtype.Text{
			String: app.Description.String,
			Valid:  app.Description.Valid,
		},
		OwnerUserID:   app.OwnerUserID,
		CreatorUserID: app.CreatorUserID,
		DiscordToken:  pgtype.Text{String: app.DiscordToken, Valid: app.DiscordToken != ""},
		DiscordID:     pgtype.Text{String: app.DiscordID, Valid: app.DiscordID != ""},
		DiscordVerifyKey: pgtype.Text{
			String: app.DiscordVerifyKey.String,
			Valid:  app.DiscordVerifyKey.Valid,
		},
		DiscordAvatar: pgtype.Text{
			String: app.DiscordAvatar.String,
			Valid:  app.DiscordAvatar.Valid,
		},
		CreatedAt: pgtype.Timestamp{Time: app.CreatedAt.UTC(), Valid: true},
		UpdatedAt: pgtype.Timestamp{Time: app.UpdatedAt.UTC(), Valid: true},
	})
	if err != nil {
		// apps.discord_id is unique, so each bot can only be added once.
		return nil, uniqueViolation(err)
	}

	return rowToApp(row)
}

func (c *Client) UpdateApp(ctx context.Context, opts store.AppUpdateOpts) (*model.App, error) {
	var rawStatus []byte
	if opts.DiscordStatus != nil {
		var err error
		rawStatus, err = json.Marshal(opts.DiscordStatus)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal discord status: %w", err)
		}
	}

	row, err := c.Q.UpdateApp(ctx, pgmodel.UpdateAppParams{
		ID:   opts.ID,
		Name: opts.Name,
		Description: pgtype.Text{
			String: opts.Description.String,
			Valid:  opts.Description.Valid,
		},
		// Shared apps have no token, and keep none.
		DiscordToken:  pgtype.Text{String: opts.DiscordToken, Valid: opts.DiscordToken != ""},
		DiscordStatus: rawStatus,
		Enabled:       opts.Enabled,
		DisabledReason: pgtype.Text{
			String: opts.DisabledReason.String,
			Valid:  opts.DisabledReason.Valid,
		},
		UpdatedAt: pgtype.Timestamp{Time: opts.UpdatedAt.UTC(), Valid: true},
	})
	if err != nil {
		return nil, err
	}

	return rowToApp(row)
}

func (c *Client) DisableApp(ctx context.Context, opts store.AppDisableOpts) (bool, error) {
	n, err := c.Q.DisableApp(ctx, pgmodel.DisableAppParams{
		ID: opts.ID,
		DisabledReason: pgtype.Text{
			String: opts.DisabledReason.String,
			Valid:  opts.DisabledReason.Valid,
		},
		UpdatedAt: pgtype.Timestamp{Time: opts.UpdatedAt.UTC(), Valid: true},
	})
	return n > 0, err
}

func (c *Client) PauseAppForCredits(ctx context.Context, appID string, now time.Time) (bool, error) {
	n, err := c.Q.PauseAppForCredits(ctx, pgmodel.PauseAppForCreditsParams{
		ID:       appID,
		PausedAt: pgtype.Timestamp{Time: now.UTC(), Valid: true},
	})
	return n > 0, err
}

func (c *Client) UnpauseAppForCredits(ctx context.Context, appID string, now time.Time) (bool, error) {
	n, err := c.Q.UnpauseAppForCredits(ctx, pgmodel.UnpauseAppForCreditsParams{
		ID:        appID,
		UpdatedAt: pgtype.Timestamp{Time: now.UTC(), Valid: true},
	})
	return n > 0, err
}

func (c *Client) CreditsPausedAppIDs(ctx context.Context) ([]string, error) {
	return c.Q.GetCreditsPausedAppIDs(ctx)
}

func (c *Client) DeleteApp(ctx context.Context, id string) error {
	return c.Q.DeleteApp(ctx, id)
}

func (c *Client) SharedAppIDs(ctx context.Context) ([]string, error) {
	return c.Q.GetSharedAppIDs(ctx)
}

func (c *Client) EnabledSharedApps(ctx context.Context) ([]*model.App, error) {
	rows, err := c.Q.GetEnabledSharedApps(ctx)
	if err != nil {
		return nil, err
	}

	// One app that can't be decoded doesn't stop the others.
	return decodeRows(rows, rowToApp, func(row pgmodel.App) []any {
		return []any{slog.String("app_id", row.ID)}
	}), nil
}

func (c *Client) SharedAppByGuild(ctx context.Context, guildID string) (*model.App, error) {
	row, err := c.Q.GetSharedAppByGuild(ctx, pgtype.Text{String: guildID, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	return rowToApp(row)
}

func (c *Client) CreateSharedApp(ctx context.Context, opts store.SharedAppCreateOpts) (*model.App, error) {
	row, err := c.Q.CreateSharedApp(ctx, pgmodel.CreateSharedAppParams{
		ID:             opts.ID,
		Name:           opts.Name,
		OwnerUserID:    opts.OwnerUserID,
		DiscordGuildID: pgtype.Text{String: opts.DiscordGuildID, Valid: true},
		Ref:            pgtype.Text{String: opts.Ref.String, Valid: opts.Ref.Valid},
		CreatedAt:      pgtype.Timestamp{Time: opts.CreatedAt.UTC(), Valid: true},
	})
	if err != nil {
		// A server has at most one shared app.
		return nil, uniqueViolation(err)
	}
	return rowToApp(row)
}

func (c *Client) SwitchSharedAppToOwn(ctx context.Context, opts store.SharedAppSwitchOpts) (*model.App, error) {
	row, err := c.Q.SwitchSharedAppToOwn(ctx, pgmodel.SwitchSharedAppToOwnParams{
		AppID:            opts.ID,
		OwnerUserID:      opts.OwnerUserID,
		Name:             opts.Name,
		Description:      pgtype.Text{String: opts.Description.String, Valid: opts.Description.Valid},
		DiscordID:        pgtype.Text{String: opts.DiscordID, Valid: true},
		DiscordToken:     pgtype.Text{String: opts.DiscordToken, Valid: true},
		DiscordVerifyKey: pgtype.Text{String: opts.DiscordVerifyKey.String, Valid: opts.DiscordVerifyKey.Valid},
		DiscordAvatar:    pgtype.Text{String: opts.DiscordAvatar.String, Valid: opts.DiscordAvatar.Valid},
		UpdatedAt:        pgtype.Timestamp{Time: opts.UpdatedAt.UTC(), Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		// The bot is another app's.
		return nil, uniqueViolation(err)
	}
	return rowToApp(row)
}

func (c *Client) RenameSharedApp(ctx context.Context, guildID string, name string, now time.Time) error {
	_, err := c.Q.RenameSharedApp(ctx, pgmodel.RenameSharedAppParams{
		Name:           name,
		UpdatedAt:      pgtype.Timestamp{Time: now.UTC(), Valid: true},
		DiscordGuildID: pgtype.Text{String: guildID, Valid: true},
	})
	return err
}

func (c *Client) EnableSharedAppDisabledWithReason(ctx context.Context, guildID string, reason string, now time.Time) (bool, error) {
	n, err := c.Q.EnableSharedAppDisabledWithReason(ctx, pgmodel.EnableSharedAppDisabledWithReasonParams{
		UpdatedAt:      pgtype.Timestamp{Time: now.UTC(), Valid: true},
		DiscordGuildID: pgtype.Text{String: guildID, Valid: true},
		DisabledReason: pgtype.Text{String: reason, Valid: true},
	})
	return n > 0, err
}

func (c *Client) EnabledAppIDs(ctx context.Context) ([]string, error) {
	return c.Q.GetEnabledAppIDs(ctx)
}

func (c *Client) AppIDsWithGatewayRequirementsChangedSince(ctx context.Context, updatedSince time.Time) ([]string, error) {
	return c.Q.GetAppIDsWithGatewayRequirementsChangedSince(ctx, pgtype.Timestamp{
		Time:  updatedSince.UTC(),
		Valid: true,
	})
}

func (c *Client) AppGatewayRequirements(ctx context.Context, appID string) (*store.AppGatewayRequirementsRow, error) {
	row, err := c.Q.GetAppGatewayRequirements(ctx, appID)
	if err != nil {
		return nil, err
	}

	listenerTypes := make([]model.EventListenerType, len(row.EventListenerTypes))
	for i, t := range row.EventListenerTypes {
		listenerTypes[i] = model.EventListenerType(t)
	}

	res := &store.AppGatewayRequirementsRow{
		EventListenerTypes:  listenerTypes,
		PluginResources:     row.PluginResources,
		HasMessageInstances: row.HasMessageInstances,
		UsesVoice:           row.UsesVoice,
		UsesPresences:       row.UsesPresences,
	}
	for _, block := range row.WaitBlocks {
		nodeType, location, _ := strings.Cut(block, ":")
		inChannel := location != string(flow.WaitLocationDM)
		switch flow.FlowNodeType(nodeType) {
		case flow.FlowNodeTypeSuspendWaitMessage:
			res.WaitsForMessages = true
			res.WaitsInChannelsForMessages = res.WaitsInChannelsForMessages || inChannel
		case flow.FlowNodeTypeSuspendWaitReaction:
			res.WaitsForReactions = true
			res.WaitsInChannelsForReactions = res.WaitsInChannelsForReactions || inChannel
		}
	}
	return res, nil
}

func (c *Client) DisabledAppIDsUpdatedSince(ctx context.Context, updatedSince time.Time) ([]string, error) {
	return c.Q.GetDisabledAppIDsUpdatedSince(ctx, pgtype.Timestamp{
		Time:  updatedSince.UTC(),
		Valid: true,
	})
}

func (c *Client) EnabledAppsUpdatedSince(ctx context.Context, updatedSince time.Time) ([]*model.App, error) {
	rows, err := c.Q.GetEnabledAppsUpdatedSince(ctx, pgtype.Timestamp{
		Time:  updatedSince.UTC(),
		Valid: true,
	})
	if err != nil {
		return nil, err
	}

	return decodeRows(rows, rowToApp, func(row pgmodel.App) []any {
		return []any{slog.String("app_id", row.ID)}
	}), nil
}

func (c *Client) QueueAppCommandsDeploy(ctx context.Context, appID string, force bool) error {
	return c.Q.QueueAppCommandsDeploy(ctx, pgmodel.QueueAppCommandsDeployParams{
		ID:    appID,
		Force: force,
	})
}

func (c *Client) AppIDsWithDueCommandsDeploy(ctx context.Context, limit int) ([]string, error) {
	return c.Q.GetAppIDsWithDueCommandsDeploy(ctx, int32(limit))
}

func (c *Client) FinishAppCommandsDeploy(ctx context.Context, res store.AppCommandsDeployResult) error {
	rawError, err := marshalCommandsDeployError(res.Error)
	if err != nil {
		return err
	}

	return c.Q.FinishAppCommandsDeploy(ctx, pgmodel.FinishAppCommandsDeployParams{
		ID:           res.ID,
		DeployAt:     pgtype.Timestamp{Time: res.DeployAt, Valid: true},
		DeployedHash: pgtype.Text{String: res.DeployedHash.String, Valid: res.DeployedHash.Valid},
		Error:        rawError,
	})
}

func (c *Client) DelayAppCommandsDeploy(ctx context.Context, appID string, deployErr *model.CommandsDeployError) error {
	rawError, err := marshalCommandsDeployError(deployErr)
	if err != nil {
		return err
	}

	return c.Q.DelayAppCommandsDeploy(ctx, pgmodel.DelayAppCommandsDeployParams{
		ID:    appID,
		Error: rawError,
	})
}

func (c *Client) UpdateAppDiscordCounts(ctx context.Context, appID string, guildCount int, userInstallCount int) error {
	return c.Q.UpdateAppDiscordCounts(ctx, pgmodel.UpdateAppDiscordCountsParams{
		ID:                      appID,
		DiscordGuildCount:       pgtype.Int4{Int32: int32(guildCount), Valid: true},
		DiscordUserInstallCount: pgtype.Int4{Int32: int32(userInstallCount), Valid: true},
	})
}

func (c *Client) UpdateAppDiscordVerifyKey(ctx context.Context, appID string, verifyKey string) error {
	return c.Q.UpdateAppDiscordVerifyKey(ctx, pgmodel.UpdateAppDiscordVerifyKeyParams{
		ID:               appID,
		DiscordVerifyKey: pgtype.Text{String: verifyKey, Valid: true},
	})
}

func (c *Client) UpdateAppDiscordAvatar(ctx context.Context, appID string, avatar null.String) (bool, error) {
	n, err := c.Q.UpdateAppDiscordAvatar(ctx, pgmodel.UpdateAppDiscordAvatarParams{
		ID:            appID,
		DiscordAvatar: pgtype.Text{String: avatar.String, Valid: avatar.Valid},
	})
	return n > 0, err
}

func marshalCommandsDeployError(deployErr *model.CommandsDeployError) ([]byte, error) {
	if deployErr == nil {
		return nil, nil
	}
	raw, err := json.Marshal(deployErr)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal commands deploy error: %w", err)
	}
	return raw, nil
}

func (c *Client) HasAppFlows(ctx context.Context, appID string) (bool, error) {
	return c.Q.HasAppFlows(ctx, appID)
}

func (c *Client) AppEntities(ctx context.Context, appID string) ([]*model.AppEntity, error) {
	rows, err := c.Q.GetAppEntities(ctx, appID)
	if err != nil {
		return nil, err
	}

	var entities []*model.AppEntity
	for _, row := range rows {
		entities = append(entities, &model.AppEntity{
			ID:      row.ID,
			Type:    model.AppEntityType(row.Type),
			Name:    row.Name,
			Enabled: row.Enabled,
		})
	}

	return entities, nil
}

func (c *Client) UpdateAppCreditNotices(ctx context.Context, appID string, enabled bool, updatedAt time.Time) (*model.App, error) {
	row, err := c.Q.UpdateAppCreditNotices(ctx, pgmodel.UpdateAppCreditNoticesParams{
		ID:                   appID,
		CreditNoticesEnabled: enabled,
		UpdatedAt:            pgtype.Timestamp{Time: updatedAt.UTC(), Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}

	return rowToApp(row)
}

func rowToApp(row pgmodel.App) (*model.App, error) {
	var status *model.AppDiscordStatus
	if row.DiscordStatus != nil {
		status = &model.AppDiscordStatus{}
		if err := json.Unmarshal(row.DiscordStatus, status); err != nil {
			return nil, fmt.Errorf("failed to unmarshal discord status: %w", err)
		}
	}

	var deployErr *model.CommandsDeployError
	if row.CommandsDeployError != nil {
		deployErr = &model.CommandsDeployError{}
		if err := json.Unmarshal(row.CommandsDeployError, deployErr); err != nil {
			return nil, fmt.Errorf("failed to unmarshal commands deploy error: %w", err)
		}
	}

	return &model.App{
		ID:             row.ID,
		Name:           row.Name,
		Description:    null.NewString(row.Description.String, row.Description.Valid),
		Enabled:        row.Enabled,
		DisabledReason: null.NewString(row.DisabledReason.String, row.DisabledReason.Valid),
		OwnerUserID:    row.OwnerUserID,
		CreatorUserID:  row.CreatorUserID,
		DiscordToken:   row.DiscordToken.String,
		DiscordID:      row.DiscordID.String,
		DiscordStatus:  status,
		BotType:        model.AppBotType(row.BotType),
		DiscordGuildID: null.NewString(row.DiscordGuildID.String, row.DiscordGuildID.Valid),
		Ref:            null.NewString(row.Ref.String, row.Ref.Valid),
		CreatedAt:      row.CreatedAt.Time,
		UpdatedAt:      row.UpdatedAt.Time,

		CommandsDeployAt:     null.NewTime(row.CommandsDeployAt.Time, row.CommandsDeployAt.Valid),
		CommandsDeployedHash: null.NewString(row.CommandsDeployedHash.String, row.CommandsDeployedHash.Valid),
		CommandsDeployError:  deployErr,

		DiscordGuildCount:       null.NewInt(int64(row.DiscordGuildCount.Int32), row.DiscordGuildCount.Valid),
		DiscordUserInstallCount: null.NewInt(int64(row.DiscordUserInstallCount.Int32), row.DiscordUserInstallCount.Valid),
		DiscordCountsUpdatedAt:  null.NewTime(row.DiscordCountsUpdatedAt.Time, row.DiscordCountsUpdatedAt.Valid),
		DiscordVerifyKey:        null.NewString(row.DiscordVerifyKey.String, row.DiscordVerifyKey.Valid),
		DiscordAvatar:           null.NewString(row.DiscordAvatar.String, row.DiscordAvatar.Valid),

		CreditsPausedAt:      null.NewTime(row.CreditsPausedAt.Time, row.CreditsPausedAt.Valid),
		CreditNoticesEnabled: row.CreditNoticesEnabled,
	}, nil
}
