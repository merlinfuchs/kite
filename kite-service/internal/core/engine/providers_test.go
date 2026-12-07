package engine

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/diamondburned/arikawa/v3/discord"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/state"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
	"github.com/kitecloud/kite/kite-service/pkg/thing"
	"gopkg.in/guregu/null.v4"
)

type fakeMessageStore struct {
	store.MessageStore
	messages map[string]*model.Message
}

func (f *fakeMessageStore) Message(ctx context.Context, appID string, id string) (*model.Message, error) {
	msg, ok := f.messages[id]
	if !ok || msg.AppID != appID {
		return nil, store.ErrNotFound
	}
	return msg, nil
}

// Template IDs in flow data are user-authored, so a flow must not be able to
// send or link another app's template.
func TestMessageTemplateProviderScopedToApp(t *testing.T) {
	messages := &fakeMessageStore{messages: map[string]*model.Message{
		"own":   {ID: "own", AppID: "app"},
		"other": {ID: "other", AppID: "other_app"},
	}}
	p := NewMessageTemplateProvider("app", messages, nil)

	if _, err := p.MessageTemplate(context.Background(), "own"); err != nil {
		t.Errorf("own template: %v", err)
	}
	if _, err := p.MessageTemplate(context.Background(), "other"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("other app's template: got %v, want ErrNotFound", err)
	}
}

type fakeVariableStore struct {
	store.VariableStore
	variables []*model.Variable
	loads     int
}

func (f *fakeVariableStore) VariablesByAppWithoutTotals(ctx context.Context, appID string) ([]*model.Variable, error) {
	f.loads++
	return f.variables, nil
}

func TestVariableProviderVariableScoped(t *testing.T) {
	variables := &fakeVariableStore{variables: []*model.Variable{
		{ID: "scoped", Scoped: true},
		{ID: "unscoped", Scoped: false},
	}}
	p := NewVariableProvider("app", variables, nil)

	for id, want := range map[string]bool{"scoped": true, "unscoped": false, "unknown": false} {
		scoped, err := p.VariableScoped(context.Background(), id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if scoped != want {
			t.Errorf("%s: got scoped %v, want %v", id, scoped, want)
		}
	}
	if variables.loads != 1 {
		t.Errorf("loaded variables %d times, want 1", variables.loads)
	}
}

type fakeVariableValueStore struct {
	store.VariableValueStore
	values map[string]*model.VariableValue
}

func (f *fakeVariableValueStore) VariableValue(ctx context.Context, appID string, variableID string, scope null.String) (*model.VariableValue, error) {
	if v, ok := f.values[variableID+":"+scope.String]; ok {
		return v, nil
	}
	return nil, store.ErrNotFound
}

func TestVariableProviderDefaultValue(t *testing.T) {
	variables := &fakeVariableStore{variables: []*model.Variable{
		{ID: "with_default", Scoped: true, DefaultValue: null.StringFrom("fallback")},
		{ID: "no_default", Scoped: true},
	}}
	values := &fakeVariableValueStore{values: map[string]*model.VariableValue{
		"with_default:stored": {VariableID: "with_default", Scope: null.StringFrom("stored"), Data: thing.NewString("actual")},
	}}
	p := NewVariableProvider("app", variables, values)

	got, err := p.Variable(context.Background(), "with_default", null.StringFrom("stored"))
	if err != nil || got.String() != "actual" {
		t.Fatalf("stored scope: got %v, %v", got, err)
	}

	got, err = p.Variable(context.Background(), "with_default", null.StringFrom("missing"))
	if err != nil || got.String() != "fallback" {
		t.Fatalf("missing scope with default: got %v, %v", got, err)
	}

	_, err = p.Variable(context.Background(), "no_default", null.StringFrom("missing"))
	if !errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("missing scope without default: got %v, want ErrNotFound", err)
	}
}

// The Discord API Request block relies on the session's client to add the
// bot's token, and on failed requests turning into errors.
func TestDiscordProviderAPIRequest(t *testing.T) {
	var got *http.Request
	var gotBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		gotBody, _ = io.ReadAll(r.Body)
		if r.URL.Path == "/api/v9/channels/2" {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"code":10003,"message":"Unknown Channel"}`))
			return
		}
		w.Write([]byte(`{"id":"3"}`))
	}))
	defer server.Close()

	endpoint := api.Endpoint
	api.Endpoint = server.URL + api.Path + "/"
	defer func() { api.Endpoint = endpoint }()

	p := NewDiscordProvider("app", nil, nil, nil, nil, state.New("Bot token"), nil)

	body, err := p.APIRequest(context.Background(), provider.DiscordAPIRequest{
		Method: http.MethodPost,
		Path:   "/channels/1/messages?limit=5",
		Body:   []byte(`{"content":"hi"}`),
		Reason: "because",
	})
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if string(body) != `{"id":"3"}` {
		t.Errorf("response: got %s", body)
	}
	if got.Method != http.MethodPost || got.URL.Path != "/api/v9/channels/1/messages" || got.URL.RawQuery != "limit=5" {
		t.Errorf("request: got %s %s", got.Method, got.URL)
	}
	if got.Header.Get("Authorization") != "Bot token" {
		t.Errorf("authorization: got %q", got.Header.Get("Authorization"))
	}
	if got.Header.Get("X-Audit-Log-Reason") != "because" {
		t.Errorf("audit log reason: got %q", got.Header.Get("X-Audit-Log-Reason"))
	}
	if got.Header.Get("Content-Type") != "application/json" || string(gotBody) != `{"content":"hi"}` {
		t.Errorf("body: got %q %s", got.Header.Get("Content-Type"), gotBody)
	}

	_, err = p.APIRequest(context.Background(), provider.DiscordAPIRequest{
		Method: http.MethodGet,
		Path:   "/channels/2",
	})
	if err == nil || !strings.Contains(err.Error(), "Discord 404 error: Unknown Channel") {
		t.Errorf("failed request: got %v", err)
	}

	// The path of a request that never reaches Discord can have a token.
	server.Close()
	_, err = p.APIRequest(context.Background(), provider.DiscordAPIRequest{
		Method: http.MethodPost,
		Path:   "/webhooks/1/secret-token",
	})
	if err == nil || strings.Contains(err.Error(), "secret-token") {
		t.Errorf("unreachable: got %v", err)
	}
}

func TestDecisionProviderSendsQuestion(t *testing.T) {
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer key" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		w.Write([]byte(`{"model":"typesafe/jev-1.14","answers":{"answer":{"type":"choice","choice":"spam","probabilities":{"spam":0.8,"other":0.2}}},"usage":{"input_tokens":10,"output_tokens":1}}`))
	}))
	defer server.Close()

	p := NewDecisionProvider(server.Client(), "key")
	p.url = server.URL

	decision, err := p.Decide(context.Background(), provider.DecideOpts{
		Model:    "typesafe/jev-1.14",
		Type:     provider.DecisionTypeChoice,
		Question: "What is it?",
		Input:    "Free nitro",
		Options:  map[string]string{"spam": "Advertising", "other": ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Choice != "spam" || decision.Confidence != 0.8 {
		t.Errorf("decision = %+v", decision)
	}

	question := body["questions"].(map[string]any)["answer"].(map[string]any)
	criteria := question["criteria"].(map[string]any)
	if body["state"] != "Free nitro" || question["type"] != "choice" || question["instructions"] != "What is it?" {
		t.Errorf("body = %v", body)
	}
	if criteria["spam"] != "Advertising" || criteria["other"] != nil {
		t.Errorf("criteria = %v", criteria)
	}
}

func TestDecisionProviderReturnsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"code":400,"message":"Too many options"}}`))
	}))
	defer server.Close()

	p := NewDecisionProvider(server.Client(), "key")
	p.url = server.URL

	_, err := p.Decide(context.Background(), provider.DecideOpts{Type: provider.DecisionTypeNoul})
	if err == nil || !strings.Contains(err.Error(), "status 400: Too many options") {
		t.Errorf("err = %v", err)
	}
}

func TestDecisionProviderHidesKeyErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
		w.Write([]byte(`{"error":{"code":402,"message":"Insufficient credits"}}`))
	}))
	defer server.Close()

	p := NewDecisionProvider(server.Client(), "key")
	p.url = server.URL

	_, err := p.Decide(context.Background(), provider.DecideOpts{Type: provider.DecisionTypeNoul})
	if err == nil || strings.Contains(err.Error(), "credits") {
		t.Errorf("err = %v", err)
	}
}

type robloxTransport func(r *http.Request) (int, string)

func (f robloxTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	status, body := f(r)
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func TestRobloxProviderErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		err    string
	}{
		{"rate limited", http.StatusTooManyRequests, `{"errors":[{"code":0,"message":""}]}`, "Roblox is rate limiting requests"},
		{"server error", http.StatusInternalServerError, `{"errors":[{"code":0,"message":"InternalServerError"}]}`, "status 500: InternalServerError"},
		{"no body", http.StatusServiceUnavailable, ``, "status 503"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := NewRobloxProvider(&http.Client{Transport: robloxTransport(func(r *http.Request) (int, string) {
				return tc.status, tc.body
			})})

			user, err := p.UserByID(context.Background(), 1)
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Fatalf("UserByID: got %v, %v, want error with %q", user, err, tc.err)
			}

			users, err := p.UsersByUsername(context.Background(), "builderman")
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Fatalf("UsersByUsername: got %v, %v, want error with %q", users, err, tc.err)
			}

			url, err := p.UserAvatarURL(context.Background(), 1)
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Fatalf("UserAvatarURL: got %q, %v, want error with %q", url, err, tc.err)
			}
		})
	}
}

func TestRobloxProviderUserNotFound(t *testing.T) {
	p := NewRobloxProvider(&http.Client{Transport: robloxTransport(func(r *http.Request) (int, string) {
		return http.StatusNotFound, `{"errors":[{"code":3,"message":"The user id is invalid."}]}`
	})})

	_, err := p.UserByID(context.Background(), 1)
	if !errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestRobloxProviderUserAvatarURL(t *testing.T) {
	tests := []struct {
		body string
		want string
	}{
		{`{"data":[{"targetId":1,"state":"Completed","imageUrl":"https://tr.rbxcdn.com/a.png"}]}`, "https://tr.rbxcdn.com/a.png"},
		{`{"data":[{"targetId":1,"state":"Blocked","imageUrl":"https://tr.rbxcdn.com/blocked.png"}]}`, ""},
		{`{"data":[{"targetId":1,"state":"Pending","imageUrl":null}]}`, ""},
		{`{"data":[]}`, ""},
	}

	for _, tc := range tests {
		p := NewRobloxProvider(&http.Client{Transport: robloxTransport(func(r *http.Request) (int, string) {
			return http.StatusOK, tc.body
		})})

		url, err := p.UserAvatarURL(context.Background(), 1)
		if err != nil || url != tc.want {
			t.Errorf("%s: got %q, %v, want %q", tc.body, url, err, tc.want)
		}
	}
}

// The Kite bot's status is the same in every server, so shared apps can't
// change it.
func TestDiscordProviderSharedPresence(t *testing.T) {
	p := NewDiscordProvider("app", nil, nil, NewBlockRateLimiter(), nil, state.New("Bot token"), nil)
	p.shared = true

	if err := p.UpdatePresence(context.Background(), discord.OnlineStatus, discord.Activity{}); err == nil {
		t.Error("shared app changed the Kite bot's status")
	}
}
