package billing

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

// MoveLinkTTL is how long a link to move a subscription works. Lemon Squeezy
// shuts down on 2027-03-31, so the links sent in December last until then.
const MoveLinkTTL = 120 * 24 * time.Hour

// ErrInvalidMoveLink is returned for a move link that's altered or expired.
var ErrInvalidMoveLink = errors.New("invalid or expired move link")

// MoveLink opens the checkout that moves a Lemon Squeezy subscription to
// Paddle, without logging in. It's sent to the owner in a DM, and can only
// start the move of that subscription, which the customer still pays for at
// Paddle's checkout.
type MoveLink struct {
	SubscriptionID string
	// AppID is the app the subscription is for, which the Paddle
	// subscription is put on.
	AppID     string
	ExpiresAt time.Time
}

// MoveLinkSigner signs move links, so they can't be made for other
// subscriptions.
type MoveLinkSigner struct {
	key []byte
}

// NewMoveLinkSigner derives the key of the links from secret, so a key used
// for something else signs nothing else.
func NewMoveLinkSigner(secret string) *MoveLinkSigner {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("kite subscription move link"))
	return &MoveLinkSigner{key: mac.Sum(nil)}
}

// Sign is the token of the link, for its URL.
func (s *MoveLinkSigner) Sign(link MoveLink) string {
	payload := strings.Join([]string{link.SubscriptionID, link.AppID, strconv.FormatInt(link.ExpiresAt.Unix(), 10)}, ".")
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." +
		base64.RawURLEncoding.EncodeToString(s.mac(payload))
}

// Verify is the link of the token, if it's signed and hasn't expired.
func (s *MoveLinkSigner) Verify(token string, now time.Time) (*MoveLink, error) {
	encPayload, encSig, ok := strings.Cut(token, ".")
	if !ok {
		return nil, ErrInvalidMoveLink
	}
	payload, err := base64.RawURLEncoding.DecodeString(encPayload)
	if err != nil {
		return nil, ErrInvalidMoveLink
	}
	sig, err := base64.RawURLEncoding.DecodeString(encSig)
	if err != nil || !hmac.Equal(sig, s.mac(string(payload))) {
		return nil, ErrInvalidMoveLink
	}

	parts := strings.Split(string(payload), ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" {
		return nil, ErrInvalidMoveLink
	}
	expiresAt, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || !now.Before(time.Unix(expiresAt, 0)) {
		return nil, ErrInvalidMoveLink
	}

	return &MoveLink{SubscriptionID: parts[0], AppID: parts[1], ExpiresAt: time.Unix(expiresAt, 0)}, nil
}

func (s *MoveLinkSigner) mac(payload string) []byte {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}
