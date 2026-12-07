package kitecluster

import (
	"net/http/httptest"
	"testing"

	"github.com/caddyserver/caddy/v2/modules/caddyhttp/reverseproxy"
)

// The same cases as for util.CluserForKey in kite-service.
func TestClusterForKey(t *testing.T) {
	cases := []struct {
		key  string
		want [3]int // for 2, 4 and 5 clusters
	}{
		{"", [3]int{0, 0, 0}},
		{"a", [3]int{1, 2, 2}},
		{"1234567890123456789", [3]int{1, 3, 4}},
		{"1300000000000000002", [3]int{1, 2, 3}},
		{"1300000000000000003", [3]int{0, 0, 0}},
		{"1300000000000000004", [3]int{0, 1, 2}},
		{"1300000000000000007", [3]int{0, 1, 1}},
	}

	for _, c := range cases {
		if got := clusterForKey(c.key, 1); got != 0 {
			t.Errorf("clusterForKey(%q, 1) = %d, want 0", c.key, got)
		}
		for i, count := range []int{2, 4, 5} {
			if got := clusterForKey(c.key, count); got != c.want[i] {
				t.Errorf("clusterForKey(%q, %d) = %d, want %d", c.key, count, got, c.want[i])
			}
		}
	}
}

func TestSelect(t *testing.T) {
	pool := reverseproxy.UpstreamPool{
		{Dial: "127.0.0.1:8080"},
		{Dial: "127.0.0.1:8081"},
		{Dial: "127.0.0.1:8082"},
		{Dial: "127.0.0.1:8083"},
	}

	cases := []struct {
		path string
		want int
	}{
		{"/v1/apps/1234567890123456789/commands", 3},
		{"/v1/apps/1300000000000000004/", 1},
		{"/v1/webhooks/1300000000000000002/abc", 2},
		{"/v1/apps/1234567890123456789", 0},
		{"/v1/apps", 0},
		{"/v1/users/@me", 0},
		{"/v1/billing/webhook", 0},
		{"/", 0},
	}

	for _, c := range cases {
		r := httptest.NewRequest("GET", c.path, nil)
		if got := (Selection{}).Select(pool, r, nil); got != pool[c.want] {
			t.Errorf("Select(%q) = %s, want %s", c.path, got.Dial, pool[c.want].Dial)
		}
	}

	if got := (Selection{}).Select(nil, httptest.NewRequest("GET", "/", nil), nil); got != nil {
		t.Errorf("Select with no upstreams = %s, want nil", got.Dial)
	}
}
