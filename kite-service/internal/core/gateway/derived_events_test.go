package gateway

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/state"
	"github.com/diamondburned/arikawa/v3/utils/ws"
	"github.com/kitecloud/kite/kite-service/pkg/guildevent"
)

type fakeCache struct {
	messages    map[discord.MessageID]discord.Message
	voiceStates map[discord.UserID]discord.VoiceState
	members     map[discord.UserID]discord.Member
	roles       map[discord.RoleID]discord.Role
}

var errNotCached = errors.New("not cached")

func (c fakeCache) Message(channelID discord.ChannelID, id discord.MessageID) (*discord.Message, error) {
	m, ok := c.messages[id]
	if !ok || m.ChannelID != channelID {
		return nil, errNotCached
	}
	return &m, nil
}

func (c fakeCache) VoiceState(guildID discord.GuildID, userID discord.UserID) (*discord.VoiceState, error) {
	v, ok := c.voiceStates[userID]
	if !ok || v.GuildID != guildID {
		return nil, errNotCached
	}
	return &v, nil
}

func (c fakeCache) Member(guildID discord.GuildID, id discord.UserID) (*discord.Member, error) {
	m, ok := c.members[id]
	if !ok {
		return nil, errNotCached
	}
	return &m, nil
}

func (c fakeCache) Role(guildID discord.GuildID, id discord.RoleID) (*discord.Role, error) {
	r, ok := c.roles[id]
	if !ok {
		return nil, errNotCached
	}
	return &r, nil
}

const (
	boosterRole      = discord.RoleID(30)
	botRole          = discord.RoleID(31)
	plainRole        = discord.RoleID(32)
	subscriptionRole = discord.RoleID(33)
)

func TestDeriveEvents(t *testing.T) {
	edited := discord.NewTimestamp(time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC))
	c := fakeCache{
		messages: map[discord.MessageID]discord.Message{
			7: {ID: 7, ChannelID: 5, GuildID: 2, Content: "hello"},
			9: {ID: 9, ChannelID: 5, GuildID: 2, Content: "hello, edited", EditedTimestamp: edited},
		},
		voiceStates: map[discord.UserID]discord.VoiceState{
			2: {UserID: 2, GuildID: 2, ChannelID: 5},
			3: {UserID: 3, GuildID: 2, ChannelID: 5},
		},
		members: map[discord.UserID]discord.Member{
			40: {User: discord.User{ID: 40}, RoleIDs: []discord.RoleID{boosterRole, plainRole}},
			41: {User: discord.User{ID: 41}, RoleIDs: []discord.RoleID{botRole, plainRole}},
			43: {User: discord.User{ID: 43}, RoleIDs: []discord.RoleID{subscriptionRole}},
		},
		roles: map[discord.RoleID]discord.Role{
			boosterRole:      {ID: boosterRole, Managed: true, Tags: discord.RoleTags{PremiumSubscriber: true}},
			botRole:          {ID: botRole, Managed: true, Tags: discord.RoleTags{BotID: 99}},
			plainRole:        {ID: plainRole},
			subscriptionRole: {ID: subscriptionRole, Managed: true},
		},
	}

	memberUpdate := func(userID discord.UserID, roles ...discord.RoleID) *gateway.GuildMemberUpdateEvent {
		return &gateway.GuildMemberUpdateEvent{GuildID: 2, User: discord.User{ID: userID}, RoleIDs: roles}
	}

	tests := []struct {
		name  string
		event gateway.Event
		want  []ws.EventType
	}{
		{"cached message deleted", &gateway.MessageDeleteEvent{ID: 7, ChannelID: 5, GuildID: 2}, []ws.EventType{guildevent.MessageDeleteType}},
		// Listeners still run, with only the IDs as before.
		{"unknown message deleted", &gateway.MessageDeleteEvent{ID: 8, ChannelID: 5, GuildID: 2}, []ws.EventType{guildevent.MessageDeleteType}},
		// Message Delete listeners don't run for DMs and bulk deletes.
		{"message deleted in DM", &gateway.MessageDeleteEvent{ID: 7, ChannelID: 5}, nil},
		{"messages deleted in bulk", &gateway.MessageDeleteBulkEvent{IDs: []discord.MessageID{7}, ChannelID: 5, GuildID: 2}, nil},
		{"cached message edited", &gateway.MessageUpdateEvent{Message: discord.Message{ID: 7, ChannelID: 5, GuildID: 2, Content: "hello, edited", EditedTimestamp: edited}}, []ws.EventType{"MESSAGE_UPDATE"}},
		{"unknown message edited", &gateway.MessageUpdateEvent{Message: discord.Message{ID: 8, ChannelID: 5, GuildID: 2, EditedTimestamp: edited}}, []ws.EventType{"MESSAGE_UPDATE"}},
		// Link previews and pins update the message without editing it.
		{"link preview added", &gateway.MessageUpdateEvent{Message: discord.Message{ID: 7, ChannelID: 5, GuildID: 2, Content: "hello"}}, nil},
		{"cached link preview added after an edit", &gateway.MessageUpdateEvent{Message: discord.Message{ID: 9, ChannelID: 5, GuildID: 2, EditedTimestamp: edited}}, nil},
		{"message edited in DM", &gateway.MessageUpdateEvent{Message: discord.Message{ID: 7, ChannelID: 5, EditedTimestamp: edited}}, nil},
		{"voice join", &gateway.VoiceStateUpdateEvent{VoiceState: discord.VoiceState{UserID: 1, GuildID: 2, ChannelID: 5}}, []ws.EventType{guildevent.VoiceStateUpdateType}},
		{"voice leave", &gateway.VoiceStateUpdateEvent{VoiceState: discord.VoiceState{UserID: 2, GuildID: 2, ChannelID: 0}}, []ws.EventType{guildevent.VoiceStateUpdateType}},
		{"voice move", &gateway.VoiceStateUpdateEvent{VoiceState: discord.VoiceState{UserID: 3, GuildID: 2, ChannelID: 6}}, []ws.EventType{guildevent.VoiceStateUpdateType}},
		// Muting and the like keep the channel.
		{"voice mute", &gateway.VoiceStateUpdateEvent{VoiceState: discord.VoiceState{UserID: 2, GuildID: 2, ChannelID: 5, SelfMute: true}}, nil},
		{"unrelated event", &gateway.MessageCreateEvent{}, nil},
		{"booster role taken away", memberUpdate(40, plainRole), []ws.EventType{guildevent.BoostRemoveType}},
		{"booster role kept", memberUpdate(40, boosterRole), nil},
		{"other role taken away", memberUpdate(40, boosterRole, plainRole), nil},
		// Bot and integration roles are managed too, but aren't the booster role.
		{"bot role taken away", memberUpdate(41, plainRole), nil},
		// Role subscriptions have managed roles without a bot or integration.
		{"subscription role taken away", memberUpdate(43), nil},
		// Without the cached member there's nothing to compare with.
		{"uncached member", memberUpdate(42), nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := deriveEvents(c, newEditTimes(), tt.event)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d events, want %d", len(got), len(tt.want))
			}
			for i, e := range got {
				if e == nil {
					t.Fatalf("event %d is nil", i)
				}
				if e.EventType() != tt.want[i] {
					t.Errorf("event %d is %q, want %q", i, e.EventType(), tt.want[i])
				}
			}
		})
	}
}

func TestTrackDerivedEventsKeepsDeletedMessage(t *testing.T) {
	session := state.New("Bot token")
	derived := make(chan gateway.Event, 1)
	TrackDerivedEvents(session, func(e gateway.Event) { derived <- e })

	// Events go through the session like they do when Discord sends them, so
	// the state removes the message from its cache before handlers run.
	dispatch := func(e any) { session.Session.Handler.Call(e) }

	const channelID = discord.ChannelID(10)
	author := discord.User{ID: 5, Username: "jack"}

	dispatch(&gateway.MessageCreateEvent{Message: discord.Message{
		ID:        1000,
		ChannelID: channelID,
		GuildID:   20,
		Author:    author,
		Content:   "hello",
	}})
	dispatch(&gateway.MessageUpdateEvent{Message: discord.Message{
		ID:        1000,
		ChannelID: channelID,
		GuildID:   20,
		Author:    author,
		Content:   "hello, edited",
	}})
	dispatch(&gateway.MessageDeleteEvent{ID: 1000, ChannelID: channelID, GuildID: 20})

	var e gateway.Event
	select {
	case e = <-derived:
	case <-time.After(time.Second):
		t.Fatal("no event derived from the delete")
	}

	if _, err := session.Cabinet.Message(channelID, 1000); err == nil {
		t.Fatal("deleted message is still in the cache")
	}

	del, ok := e.(*guildevent.MessageDelete)
	if !ok {
		t.Fatalf("got %T, want *guildevent.MessageDelete", e)
	}
	if del.ID != 1000 || del.ChannelID != channelID || del.GuildID != 20 {
		t.Errorf("IDs = %d, %d, %d, want those of the deleted message", del.ID, del.ChannelID, del.GuildID)
	}
	if del.Message == nil || del.Message.Content != "hello, edited" || del.Message.Author.ID != author.ID {
		t.Fatalf("message = %+v, want the edited content by %d", del.Message, author.ID)
	}
}

func TestTrackDerivedEventsBoostRemove(t *testing.T) {
	session := state.New("Bot token")
	derived := make(chan gateway.Event, 1)
	TrackDerivedEvents(session, func(e gateway.Event) { derived <- e })

	dispatch := func(e any) { session.Session.Handler.Call(e) }

	const guildID = discord.GuildID(20)
	user := discord.User{ID: 5, Username: "jack"}

	dispatch(&gateway.GuildCreateEvent{Guild: discord.Guild{
		ID: guildID,
		Roles: []discord.Role{
			{ID: discord.RoleID(guildID), Name: "@everyone"},
			{ID: boosterRole, Name: "Server Booster", Managed: true, Tags: discord.RoleTags{PremiumSubscriber: true}},
		},
	}})
	dispatch(&gateway.GuildMemberAddEvent{GuildID: guildID, Member: discord.Member{
		User:    user,
		RoleIDs: []discord.RoleID{boosterRole},
	}})
	dispatch(&gateway.GuildMemberUpdateEvent{GuildID: guildID, User: user})

	var e gateway.Event
	select {
	case e = <-derived:
	case <-time.After(time.Second):
		t.Fatal("no event derived from the booster role being taken away")
	}

	removed, ok := e.(*guildevent.BoostRemove)
	if !ok {
		t.Fatalf("got %T, want *guildevent.BoostRemove", e)
	}
	if removed.GuildID != guildID || removed.User.ID != user.ID {
		t.Errorf("got %d in %d, want %d in %d", removed.User.ID, removed.GuildID, user.ID, guildID)
	}

	// The cache has the member without the role now, so another update
	// derives nothing.
	dispatch(&gateway.GuildMemberUpdateEvent{GuildID: guildID, User: user})
	select {
	case e := <-derived:
		t.Fatalf("derived %T from a member that wasn't boosting", e)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestTrackDerivedEventsOnlyEdits(t *testing.T) {
	session := state.New("Bot token")
	derived := make(chan gateway.Event, 3)
	TrackDerivedEvents(session, func(e gateway.Event) { derived <- e })
	dispatch := func(e any) { session.Session.Handler.Call(e) }

	msg := discord.Message{ID: 1000, ChannelID: 10, GuildID: 20, Author: discord.User{ID: 5}, Content: "hello"}
	dispatch(&gateway.MessageCreateEvent{Message: msg})

	// The link preview of the message, then an edit and the link preview of
	// the edited content, which keeps the time of the edit.
	dispatch(&gateway.MessageUpdateEvent{Message: msg})
	msg.Content = "hello, edited"
	msg.EditedTimestamp = discord.NewTimestamp(time.Now())
	dispatch(&gateway.MessageUpdateEvent{Message: msg})
	dispatch(&gateway.MessageUpdateEvent{Message: msg})

	select {
	case e := <-derived:
		edit, ok := e.(*guildevent.MessageEdit)
		if !ok || edit.Content != "hello, edited" {
			t.Fatalf("got %+v, want the edit", e)
		}
	case <-time.After(time.Second):
		t.Fatal("no event derived from the edit")
	}
	select {
	case e := <-derived:
		t.Fatalf("got %+v, want only the edit", e)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestDeriveEventsRemembersEditsOfUncachedMessages(t *testing.T) {
	edits := newEditTimes()
	update := func(edited time.Time) []guildevent.Event {
		return deriveEvents(fakeCache{}, edits, &gateway.MessageUpdateEvent{Message: discord.Message{
			ID: 8, ChannelID: 5, GuildID: 2, EditedTimestamp: discord.NewTimestamp(edited),
		}})
	}

	first := time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC)
	if len(update(first)) != 1 {
		t.Fatal("edit of an uncached message isn't an edit")
	}
	// The link preview of the edited content keeps the time of the edit.
	if len(update(first)) != 0 {
		t.Fatal("link preview after the edit is an edit")
	}
	if len(update(first.Add(time.Minute))) != 1 {
		t.Fatal("second edit isn't an edit")
	}
}

func TestRuleNames(t *testing.T) {
	var fetches int
	now := time.Unix(1000, 0)
	names := newRuleNames(func(guildID discord.GuildID, ruleID discord.AutoModerationRuleID) (discord.AutoModerationRule, error) {
		fetches++
		if ruleID == 2 {
			return discord.AutoModerationRule{}, errors.New("missing permissions")
		}
		return discord.AutoModerationRule{ID: ruleID, GuildID: guildID, Name: fmt.Sprintf("Rule %d of %d", ruleID, fetches)}, nil
	})
	names.now = func() time.Time { return now }

	if got := names.name(20, 1); got != "Rule 1 of 1" {
		t.Errorf("first fetch = %q", got)
	}
	// Kept for the next actions of a raid.
	if got := names.name(20, 1); got != "Rule 1 of 1" || fetches != 1 {
		t.Errorf("kept name = %q after %d fetches, want 1", got, fetches)
	}
	// A rule that can't be fetched has no name, and isn't fetched again.
	if got := names.name(20, 2); got != "" {
		t.Errorf("failed fetch = %q, want empty", got)
	}
	names.name(20, 2)
	if fetches != 2 {
		t.Errorf("%d fetches, want 2", fetches)
	}
	// Renamed rules show their new name once the old one expires.
	now = now.Add(ruleNameTTL)
	if got := names.name(20, 1); got != "Rule 1 of 3" {
		t.Errorf("expired name = %q, want it fetched again", got)
	}
}

func TestDeriveVoiceActions(t *testing.T) {
	c := fakeCache{voiceStates: map[discord.UserID]discord.VoiceState{
		2: {UserID: 2, GuildID: 2, ChannelID: 5},
	}}
	tests := []struct {
		userID    discord.UserID
		channelID discord.ChannelID
		action    string
		old       discord.ChannelID
	}{
		{1, 5, "join", 0},
		{2, 0, "leave", 5},
		{2, 6, "move", 5},
	}
	for _, tt := range tests {
		derived := deriveEvents(c, newEditTimes(), &gateway.VoiceStateUpdateEvent{VoiceState: discord.VoiceState{UserID: tt.userID, GuildID: 2, ChannelID: tt.channelID}})
		if len(derived) != 1 {
			t.Fatalf("%s: got %d events", tt.action, len(derived))
		}
		e := derived[0].(*guildevent.VoiceStateUpdate)
		if e.Action != tt.action || e.OldChannelID != tt.old {
			t.Errorf("got %s from %d, want %s from %d", e.Action, e.OldChannelID, tt.action, tt.old)
		}
	}
}
