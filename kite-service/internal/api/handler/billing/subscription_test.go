package billing

import (
	"net/http"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

func TestSubscriptionResume(t *testing.T) {
	cancelled := func() *model.Subscription {
		sub := creditAddonSubscription(model.SubscriptionSourcePaddle, "pro_plus")
		sub.Status = model.SubscriptionStatusCancelled
		sub.EndsAt = null.TimeFrom(time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC))
		return sub
	}
	paddleSubscription := func(nextBilledAt, scheduledChange string) string {
		return `{
			"id": "sub_1",
			"status": "active",
			"customer_id": "ctm_1",
			"created_at": "2026-11-01T00:00:00Z",
			"updated_at": "2026-11-02T00:00:00Z",
			"next_billed_at": ` + nextBilledAt + `,
			"scheduled_change": ` + scheduledChange + `,
			"items": [{"quantity": 1, "price": {"id": "pri_plus", "product_id": "pro_plus"}, "product": {"name": "Plus"}}]
		}`
	}

	t.Run("removes the scheduled cancellation", func(t *testing.T) {
		server := newTestBillingServer(t, BillingHandlerConfig{})
		server.subStore.byApp = []*model.Subscription{cancelled()}
		server.responses = []string{
			paddleSubscription("null", `{"action": "cancel", "effective_at": "2099-01-01T00:00:00Z"}`),
			paddleSubscription(`"2099-01-01T00:00:00Z"`, "null"),
		}

		code, list := request[wire.SubscriptionListResponse](t, server, http.MethodGet, "/v1/subscriptions", "")
		require.Equal(t, http.StatusOK, code)
		require.Len(t, list.Data, 1)
		assert.True(t, list.Data[0].Resumable)

		code, resp := request[wire.Subscription](t, server, http.MethodPost, "/v1/subscriptions/sub-1/resume", "")
		require.Equal(t, http.StatusOK, code, resp.Error)
		assert.Equal(t, model.SubscriptionStatusActive, resp.Data.Status)
		assert.False(t, resp.Data.Resumable)

		require.Len(t, server.requests, 2)
		assert.Equal(t, `PATCH /subscriptions/sub_1 {"scheduled_change":null}`, server.requests[1])
	})

	notResumable := map[string]func(*model.Subscription){
		"that is active":         func(s *model.Subscription) { s.Status = model.SubscriptionStatusActive; s.EndsAt = null.Time{} },
		"that has ended":         func(s *model.Subscription) { s.EndsAt = null.TimeFrom(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)) },
		"from Lemon Squeezy":     func(s *model.Subscription) { s.Source = model.SubscriptionSourceLemonSqueezy },
		"that someone else pays": func(s *model.Subscription) { s.UserID = "user-2" },
	}
	for name, change := range notResumable {
		t.Run("rejects a subscription "+name, func(t *testing.T) {
			server := newTestBillingServer(t, BillingHandlerConfig{})
			sub := cancelled()
			change(sub)
			server.subStore.byApp = []*model.Subscription{sub}

			code, _ := request[wire.Subscription](t, server, http.MethodPost, "/v1/subscriptions/sub-1/resume", "")
			assert.Contains(t, []int{http.StatusBadRequest, http.StatusForbidden}, code)
			assert.Empty(t, server.requests)
		})
	}
}
