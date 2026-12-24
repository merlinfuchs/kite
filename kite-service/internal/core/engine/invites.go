package engine

import (
	"context"
	"encoding/json"
	"log/slog"
	"regexp"
	"sync"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/state"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/pkg/eval"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
)

const (
	// inviteWaitTimeout is how long a Member Join flow waits to know which
	// invite was used, before it runs with an empty invite.
	inviteWaitTimeout = 5 * time.Second
	// inviteJoinExpiry is how long the invite of a join is kept for the
	// listeners of the join, which all ask for it right after it.
	inviteJoinExpiry = time.Minute
)

// invitePlaceholderPattern matches the invite placeholders in a flow.
var invitePlaceholderPattern = regexp.MustCompile(`\binvite\.(code|url|uses|inviter|is_vanity)\b`)

// usesInvitePlaceholders reports whether a listener needs to know which invite
// a member joined with. Only Member Join listeners whose flow reads the invite
// do, so other apps don't ask Discord for their invites.
func usesInvitePlaceholders(listener *model.EventListener) bool {
	if listener.Source != model.EventSourceDiscord || listener.Type != model.EventListenerTypeDiscordGuildMemberAdd {
		return false
	}
	return flowUsesInvitePlaceholders(listener.FlowSource)
}

func flowUsesInvitePlaceholders(source flow.FlowData) bool {
	raw, err := json.Marshal(source)
	if err != nil {
		return false
	}
	return invitePlaceholderPattern.Match(raw)
}

// InviteTracker works out which invite a member joined with. Discord doesn't
// say, so it keeps how often each invite of a server was used and compares
// that with the invites after a member joins. An invite that was used up is
// deleted, so an invite that is gone and had one use left was used.
//
// Listing invites needs the Manage Server permission. Without it, and when
// several members join at once, the invite isn't known.
type InviteTracker struct {
	mu     sync.Mutex
	guilds map[inviteGuildKey]*guildInvites
}

type inviteGuildKey struct {
	appID   string
	guildID discord.GuildID
}

type guildInvites struct {
	// fetch is held while asking Discord, so the joins of a server are
	// compared one after another.
	fetch sync.Mutex
	// loaded is false until the invites were listed once. A join before
	// that can't be compared with anything.
	loaded  bool
	invites map[string]trackedInvite

	// joins are guarded by the mutex of the tracker.
	joins map[discord.UserID]*inviteJoin
}

type trackedInvite struct {
	invite discord.Invite
	vanity bool
}

type inviteJoin struct {
	done   chan struct{}
	at     time.Time
	invite *eval.InviteEnv
}

func NewInviteTracker() *InviteTracker {
	return &InviteTracker{guilds: make(map[inviteGuildKey]*guildInvites)}
}

func (t *InviteTracker) guild(appID string, guildID discord.GuildID) *guildInvites {
	t.mu.Lock()
	defer t.mu.Unlock()

	key := inviteGuildKey{appID: appID, guildID: guildID}
	g, ok := t.guilds[key]
	if !ok {
		g = &guildInvites{joins: make(map[discord.UserID]*inviteJoin)}
		t.guilds[key] = g
	}
	return g
}

// Load lists the invites of a server, so the next join can be compared with
// them. It doesn't block.
func (t *InviteTracker) Load(appID string, session *state.State, guildID discord.GuildID) {
	if t == nil || session == nil || !guildID.IsValid() {
		return
	}
	g := t.guild(appID, guildID)
	go func() {
		g.fetch.Lock()
		defer g.fetch.Unlock()

		invites, ok := listInvites(appID, session, guildID)
		if !ok {
			return
		}
		g.invites = invites
		g.loaded = true
	}()
}

// Join starts working out which invite a member joined with. It doesn't
// block, Invite waits for the answer.
func (t *InviteTracker) Join(appID string, session *state.State, guildID discord.GuildID, userID discord.UserID) {
	if t == nil || session == nil || !guildID.IsValid() {
		return
	}
	g := t.guild(appID, guildID)

	join := &inviteJoin{done: make(chan struct{}), at: time.Now()}
	t.mu.Lock()
	for id, old := range g.joins {
		if time.Since(old.at) > inviteJoinExpiry {
			delete(g.joins, id)
		}
	}
	g.joins[userID] = join
	t.mu.Unlock()

	go func() {
		defer close(join.done)

		g.fetch.Lock()
		defer g.fetch.Unlock()

		invites, ok := listInvites(appID, session, guildID)
		if !ok {
			return
		}
		if g.loaded {
			if used, ok := usedInvite(g.invites, invites); ok {
				join.invite = eval.NewInviteEnv(used.invite, used.vanity)
			}
		}
		g.invites = invites
		g.loaded = true
	}()
}

// Invite waits until it's known which invite a member joined with. It's an
// empty invite if that isn't known.
func (t *InviteTracker) Invite(ctx context.Context, appID string, guildID discord.GuildID, userID discord.UserID) *eval.InviteEnv {
	if t == nil {
		return eval.NewEmptyInviteEnv()
	}
	g := t.guild(appID, guildID)

	t.mu.Lock()
	join := g.joins[userID]
	t.mu.Unlock()
	if join == nil {
		return eval.NewEmptyInviteEnv()
	}

	timer := time.NewTimer(inviteWaitTimeout)
	defer timer.Stop()
	select {
	case <-join.done:
	case <-timer.C:
		return eval.NewEmptyInviteEnv()
	case <-ctx.Done():
		return eval.NewEmptyInviteEnv()
	}

	if join.invite == nil {
		return eval.NewEmptyInviteEnv()
	}
	return join.invite
}

// usedInvite returns the invite whose uses went up, or the invite with a
// limit that is gone and had one use left. It's false if no invite or several
// invites fit, like when several members joined at once.
func usedInvite(before, after map[string]trackedInvite) (trackedInvite, bool) {
	var used []trackedInvite
	for code, invite := range after {
		if invite.invite.Uses > before[code].invite.Uses {
			used = append(used, invite)
		}
	}

	if len(used) == 0 {
		for code, invite := range before {
			if _, ok := after[code]; ok {
				continue
			}
			if limit := invite.invite.MaxUses; limit > 0 && invite.invite.Uses+1 >= limit {
				invite.invite.Uses++
				used = append(used, invite)
			}
		}
	}

	if len(used) != 1 {
		return trackedInvite{}, false
	}
	return used[0], true
}

// listInvites lists the invites of a server with how often they were used,
// and its vanity invite. It's false if Discord doesn't list them, like
// without the Manage Server permission.
func listInvites(appID string, session *state.State, guildID discord.GuildID) (map[string]trackedInvite, bool) {
	invites, err := session.GuildInvites(guildID)
	if err != nil {
		slog.Debug(
			"Failed to list invites of server",
			slog.String("app_id", appID),
			slog.String("guild_id", guildID.String()),
			slog.String("error", err.Error()),
		)
		return nil, false
	}

	res := make(map[string]trackedInvite, len(invites)+1)
	for _, invite := range invites {
		res[invite.Code] = trackedInvite{invite: invite}
	}

	if guild, err := session.Cabinet.Guild(guildID); err == nil && guild.VanityURLCode != "" {
		vanity, err := session.GuildVanityInvite(guildID)
		if err == nil && vanity.Code != "" {
			res[vanity.Code] = trackedInvite{invite: *vanity, vanity: true}
		}
	}
	return res, true
}

// inviteContextKey carries the invite of a Member Join event to the flow
// context, see withInvite.
type inviteContextKey struct{}

func withInvite(ctx context.Context, invite *eval.InviteEnv) context.Context {
	return context.WithValue(ctx, inviteContextKey{}, invite)
}

func inviteFromContext(ctx context.Context) *eval.InviteEnv {
	invite, _ := ctx.Value(inviteContextKey{}).(*eval.InviteEnv)
	return invite
}
