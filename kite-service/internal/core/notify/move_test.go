package notify

import (
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/internal/core/billing"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubscriptionMoveMessage(t *testing.T) {
	msg := SubscriptionMoveNotice{
		App:           &model.App{Name: "My_Bot"},
		Target:        &billing.MoveTarget{Plan: &model.Plan{Title: "Premium", YearlyPrice: 59.99}, Yearly: true},
		NextPaymentAt: time.Date(2027, 2, 3, 10, 0, 0, 0, time.UTC),
		URL:           "https://kite.onl/billing/move?token=abc",
	}.message()

	assert.Contains(t, msg.Content, `**Please move the Kite Premium subscription for My\_Bot by December 31.**`)
	assert.Contains(t, msg.Content, "The button opens kite.onl, no login needed.")
	assert.Contains(t, msg.Content, "$59.99 a year stays on February 3, 2027")

	require.Len(t, msg.Components, 1)
	row := msg.Components[0].(*discord.ActionRowComponent)
	button := (*row)[0].(*discord.ButtonComponent)
	assert.Equal(t, discord.LinkButtonStyle("https://kite.onl/billing/move?token=abc"), button.Style)
}

func TestSubscriptionMoveReminder(t *testing.T) {
	msg := SubscriptionMoveNotice{
		App:           &model.App{Name: "My Bot"},
		Target:        &billing.MoveTarget{Plan: &model.Plan{Title: "Plus", Price: 2.99}},
		NextPaymentAt: time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC),
		URL:           "https://kite.onl/billing/move?token=abc",
		Reminder:      true,
	}.message()

	assert.Contains(t, msg.Content, "**Reminder: your Kite Plus subscription for My Bot still needs to move by December 31.**")
	assert.Contains(t, msg.Content, "$2.99 a month stays on December 20, 2026")
	assert.Contains(t, msg.Content, "It can't renew your plan after that.")
}
