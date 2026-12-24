package engine

import (
	"context"
	"testing"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
)

func testInvite(code string, uses, maxUses int) trackedInvite {
	return trackedInvite{invite: discord.Invite{
		Code:           code,
		InviteMetadata: discord.InviteMetadata{Uses: uses, MaxUses: maxUses},
	}}
}

func TestUsedInvite(t *testing.T) {
	tests := []struct {
		name   string
		before map[string]trackedInvite
		after  map[string]trackedInvite
		want   string
		uses   int
	}{
		{
			name:   "uses went up",
			before: map[string]trackedInvite{"a": testInvite("a", 3, 0), "b": testInvite("b", 1, 0)},
			after:  map[string]trackedInvite{"a": testInvite("a", 3, 0), "b": testInvite("b", 2, 0)},
			want:   "b",
			uses:   2,
		},
		{
			name:   "new invite was used",
			before: map[string]trackedInvite{"a": testInvite("a", 3, 0)},
			after:  map[string]trackedInvite{"a": testInvite("a", 3, 0), "new": testInvite("new", 1, 0)},
			want:   "new",
			uses:   1,
		},
		{
			name:   "used up invite was deleted",
			before: map[string]trackedInvite{"a": testInvite("a", 3, 0), "once": testInvite("once", 0, 1)},
			after:  map[string]trackedInvite{"a": testInvite("a", 3, 0)},
			want:   "once",
			uses:   1,
		},
		{
			name:   "deleted invite with uses left wasn't used",
			before: map[string]trackedInvite{"a": testInvite("a", 3, 0), "gone": testInvite("gone", 0, 5)},
			after:  map[string]trackedInvite{"a": testInvite("a", 3, 0)},
		},
		{
			name:   "several members joined at once",
			before: map[string]trackedInvite{"a": testInvite("a", 3, 0), "b": testInvite("b", 1, 0)},
			after:  map[string]trackedInvite{"a": testInvite("a", 4, 0), "b": testInvite("b", 2, 0)},
		},
		{
			name:   "nothing changed",
			before: map[string]trackedInvite{"a": testInvite("a", 3, 0)},
			after:  map[string]trackedInvite{"a": testInvite("a", 3, 0)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := usedInvite(tt.before, tt.after)
			if tt.want == "" {
				if ok {
					t.Fatalf("got %q, want none", got.invite.Code)
				}
				return
			}
			if !ok || got.invite.Code != tt.want || got.invite.Uses != tt.uses {
				t.Fatalf("got %q with %d uses (%v), want %q with %d", got.invite.Code, got.invite.Uses, ok, tt.want, tt.uses)
			}
		})
	}
}

func TestUsesInvitePlaceholders(t *testing.T) {
	listener := func(eventType model.EventListenerType, text string) *model.EventListener {
		return &model.EventListener{
			Source: model.EventSourceDiscord,
			Type:   eventType,
			FlowSource: flow.FlowData{Nodes: []flow.FlowNode{
				{ID: "log", Type: flow.FlowNodeTypeActionLog, Data: flow.FlowNodeData{LogMessage: text}},
			}},
		}
	}

	if !usesInvitePlaceholders(listener(model.EventListenerTypeDiscordGuildMemberAdd, "Invited by {{invite.inviter.mention}}")) {
		t.Error("member join listener with an invite placeholder doesn't use invites")
	}
	if usesInvitePlaceholders(listener(model.EventListenerTypeDiscordGuildMemberAdd, "Welcome {{user.mention}}, invite.txt")) {
		t.Error("member join listener without an invite placeholder uses invites")
	}
	if usesInvitePlaceholders(listener(model.EventListenerTypeDiscordGuildMemberRemove, "{{invite.code}}")) {
		t.Error("member leave listener uses invites")
	}
}

func TestInviteWithoutJoin(t *testing.T) {
	tracker := NewInviteTracker()
	invite := tracker.Invite(context.Background(), "app", 1, 2)
	if invite.Code != "" || invite.Inviter == nil {
		t.Fatalf("got %+v", invite)
	}

	var none *InviteTracker
	if invite := none.Invite(context.Background(), "app", 1, 2); invite.Code != "" {
		t.Fatalf("got %+v", invite)
	}
}
