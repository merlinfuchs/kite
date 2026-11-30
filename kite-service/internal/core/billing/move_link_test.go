package billing

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMoveLink(t *testing.T) {
	signer := NewMoveLinkSigner("secret")
	now := time.Unix(1_800_000_000, 0)
	link := MoveLink{SubscriptionID: "sub-1", AppID: "app-1", ExpiresAt: now.Add(time.Hour)}
	token := signer.Sign(link)

	got, err := signer.Verify(token, now)
	require.NoError(t, err)
	assert.Equal(t, link.SubscriptionID, got.SubscriptionID)
	assert.Equal(t, link.AppID, got.AppID)
	assert.True(t, link.ExpiresAt.Equal(got.ExpiresAt))

	_, err = signer.Verify(token, now.Add(time.Hour))
	assert.ErrorIs(t, err, ErrInvalidMoveLink, "expired")

	other := signer.Sign(MoveLink{SubscriptionID: "sub-2", AppID: "app-1", ExpiresAt: link.ExpiresAt})
	payload, _, _ := strings.Cut(other, ".")
	_, sig, _ := strings.Cut(token, ".")
	_, err = signer.Verify(payload+"."+sig, now)
	assert.ErrorIs(t, err, ErrInvalidMoveLink, "signature of another link")

	for _, bad := range []string{"", ".", "abc", token + "x"} {
		_, err = signer.Verify(bad, now)
		assert.ErrorIs(t, err, ErrInvalidMoveLink, bad)
	}
}
