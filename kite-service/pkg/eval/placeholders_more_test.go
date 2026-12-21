package eval

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/state"
	"github.com/diamondburned/arikawa/v3/state/store/defaultstore"
)

func TestChannelInfoPlaceholders(t *testing.T) {
	session := testSession(t)
	voice := discord.Channel{ID: 300, GuildID: testGuildID, Name: "Lounge", Type: discord.GuildVoice, Position: 4}
	text := discord.Channel{
		ID:            175928847299117063,
		GuildID:       testGuildID,
		Name:          "general",
		Type:          discord.GuildText,
		Topic:         "Say hi",
		UserRateLimit: 30,
		NSFW:          true,
		Position:      2,
	}
	thread := discord.Channel{ID: 302, GuildID: testGuildID, Name: "help", Type: discord.GuildPublicThread, ParentID: text.ID}
	for _, channel := range []discord.Channel{voice, text, thread} {
		if err := session.Cabinet.ChannelSet(&channel, true); err != nil {
			t.Fatal(err)
		}
	}
	for _, user := range []discord.UserID{1, 2, 3} {
		channelID := voice.ID
		if user == 3 {
			channelID = 999
		}
		state := discord.VoiceState{GuildID: testGuildID, ChannelID: channelID, UserID: user}
		if err := session.Cabinet.VoiceStateSet(testGuildID, &state, true); err != nil {
			t.Fatal(err)
		}
	}

	c := Context{Env: Env{
		"channel": currentChannelEnv(session, text.ID, nil),
		"voice":   currentChannelEnv(session, voice.ID, nil),
		"thread":  currentChannelEnv(session, thread.ID, nil),
	}}

	got := evalString(t, c, "{{channel.topic}}|{{channel.slowmode}}|{{channel.is_nsfw}}|{{channel.position}}|{{channel.created_at}}")
	if want := "Say hi|30|true|2|1462015105"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := evalString(t, c, "{{voice.voice_member_count}}|{{channel.voice_member_count}}"); got != "2|0" {
		t.Errorf("voice_member_count: got %q", got)
	}
	got = evalString(t, c, "{{thread.parent_id}}|{{thread.parent_mention}}|{{thread.parent_name}}")
	if want := "175928847299117063|<#175928847299117063>|general"; got != want {
		t.Errorf("parent: got %q, want %q", got, want)
	}
	// The parent of a channel is its category, which category_id already is.
	if got := evalString(t, c, "{{channel.parent_id}}|{{channel.parent_name}}"); got != "|" {
		t.Errorf("parent of a channel: got %q", got)
	}
}

func TestGuildInfoPlaceholders(t *testing.T) {
	session := testSession(t)
	guild, err := session.Cabinet.Guild(testGuildID)
	if err != nil {
		t.Fatal(err)
	}
	guild.Verification = discord.HighVerification
	guild.PreferredLocale = "en-US"
	guild.Features = []discord.GuildFeature{"COMMUNITY", discord.Partnered}
	guild.Splash = "def"
	if err := session.Cabinet.GuildSet(guild, true); err != nil {
		t.Fatal(err)
	}

	env := NewEventEnv(&gateway.GuildMemberAddEvent{
		GuildID: testGuildID,
		Member:  discord.Member{User: discord.User{ID: testUserID}},
	}, session)
	c := Context{Env: Env{"guild": env.Guild}}

	got := evalString(t, c, "{{guild.verification_level}}|{{guild.locale}}|{{'community' in guild.features}}|{{guild.splash_url}}")
	if want := "high|en-US|true|https://cdn.discordapp.com/splashes/100/def.png"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	// A server that only has an ID doesn't claim to need no verification.
	partial := Context{Env: Env{"guild": NewGuildEnv(discord.Guild{ID: 5})}}
	if got := evalString(t, partial, "{{guild.verification_level}}"); got != "" {
		t.Errorf("verification_level of a partial server: got %q", got)
	}
}

func TestGuildCountsOfBlockResultFail(t *testing.T) {
	c := Context{Env: Env{"guild": NewGuildEnv(discord.Guild{ID: 5, Name: "Elsewhere"})}}
	for _, field := range []string{"online_count", "human_count", "bot_count", "sticker_count"} {
		_, err := EvalTemplateToString(context.Background(), "{{guild."+field+"}}", c)
		if err == nil || !strings.Contains(err.Error(), "block result") {
			t.Errorf("%s: got error %v", field, err)
		}
	}
}

func TestMemberPresencePlaceholders(t *testing.T) {
	session := testSession(t)
	presence := discord.Presence{
		User:    discord.User{ID: testUserID},
		GuildID: testGuildID,
		Status:  discord.DoNotDisturbStatus,
		Activities: []discord.Activity{
			{Type: discord.CustomActivity, Name: "Custom Status", State: "sub to jack"},
			{Type: discord.GameActivity, Name: "Minecraft"},
		},
	}
	if err := session.Cabinet.PresenceSet(testGuildID, &presence, true); err != nil {
		t.Fatal(err)
	}

	env := NewEventEnv(&gateway.GuildMemberAddEvent{
		GuildID: testGuildID,
		Member:  discord.Member{User: discord.User{ID: testUserID}},
	}, session)
	c := Context{Env: Env{"user": env.User}}

	got := evalString(t, c, "{{user.status}}|{{user.activity}}|{{user.custom_status}}")
	if want := "dnd|Minecraft|sub to jack"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	// Discord sends no presence for offline members.
	other := NewEventEnv(&gateway.GuildMemberAddEvent{
		GuildID: testGuildID,
		Member:  discord.Member{User: discord.User{ID: 42}},
	}, session)
	c = Context{Env: Env{"user": other.User}}
	if got := evalString(t, c, "{{user.status}}|{{user.activity}}|{{user.custom_status}}"); got != "offline||" {
		t.Errorf("offline member: got %q", got)
	}

	// Outside of a server there is no presence.
	c = Context{Env: Env{"user": NewUserEnv(discord.User{ID: 42})}}
	if got := evalString(t, c, "{{user.status}}"); got != "" {
		t.Errorf("user outside of a server: got %q", got)
	}

	// A member from a block result doesn't know its server.
	c = Context{Env: Env{"user": NewMemberEnv(discord.Member{User: discord.User{ID: 42}})}}
	if _, err := EvalTemplateToString(context.Background(), "{{user.status}}", c); err == nil {
		t.Error("status of a member from a block result didn't fail")
	}
}

func TestAppInviteURL(t *testing.T) {
	session := &state.State{Cabinet: defaultstore.New()}
	c := Context{Env: Env{"app": newAppEnv(session, discord.User{ID: 900})}}

	want := "https://discord.com/oauth2/authorize?client_id=900&integration_type=0&scope=bot%20applications.commands&permissions=8"
	if got := evalString(t, c, "{{app.invite_url}}"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAppCredits(t *testing.T) {
	session := &state.State{Cabinet: defaultstore.New()}
	app := newAppEnv(session, discord.User{ID: 900})
	c := Context{Env: Env{"app": app}}

	if got := evalString(t, c, "{{app.credits_used}}|{{app.credits_left}}"); got != "0|0" {
		t.Errorf("without credits: got %q", got)
	}

	calls := 0
	app.SetCredits(func() (AppCredits, error) {
		calls++
		return AppCredits{Used: 1200, Limit: 1000}, nil
	})
	// Credits left never go below 0, though apps can go over their limit
	// until they are paused.
	if got := evalString(t, c, "{{app.credits_used}}|{{app.credits_left}}"); got != "1200|0" {
		t.Errorf("got %q", got)
	}
	if calls != 1 {
		t.Errorf("credits were loaded %d times", calls)
	}

	app.SetCredits(func() (AppCredits, error) { return AppCredits{}, errors.New("db down") })
	if _, err := EvalTemplateToString(context.Background(), "{{app.credits_left}}", c); err == nil {
		t.Error("a failed lookup didn't fail the placeholder")
	}
}

func TestInvitePlaceholders(t *testing.T) {
	env := NewEventEnv(&gateway.GuildMemberAddEvent{
		GuildID: testGuildID,
		Member:  discord.Member{User: discord.User{ID: testUserID}},
	}, testSession(t))
	c := Context{Env: Env{"event": env, "invite": env.Invite}}

	// Before the engine knows the invite, the fields are empty instead of
	// failing the flow.
	if got := evalString(t, c, "{{invite.code}}|{{invite.uses}}|{{invite.inviter.mention}}|{{invite.is_vanity}}"); got != "|0||false" {
		t.Errorf("unknown invite: got %q", got)
	}

	invite := discord.Invite{
		Code:           "kite",
		Inviter:        &discord.User{ID: 7, Username: "jack"},
		InviteMetadata: discord.InviteMetadata{Uses: 12},
	}
	c.SetInvite(NewInviteEnv(invite, false))
	got := evalString(t, c, "{{invite.code}}|{{invite.url}}|{{invite.uses}}|{{invite.inviter.mention}}|{{invite}}")
	if want := "kite|https://discord.gg/kite|12|<@7>|kite"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := evalString(t, c, "{{event.invite.code}}"); got != "kite" {
		t.Errorf("event.invite: got %q", got)
	}
}
