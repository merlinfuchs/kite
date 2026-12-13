package util

import "testing"

// The same cases are in deploy/caddy, whose plugin routes API requests to the
// cluster that runs the app. Change both or neither, otherwise most apps get
// requests on a cluster that doesn't run them.
func TestCluserForKey(t *testing.T) {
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
		if got := CluserForKey(c.key, 1); got != 0 {
			t.Errorf("CluserForKey(%q, 1) = %d, want 0", c.key, got)
		}
		for i, count := range []int{2, 4, 5} {
			if got := CluserForKey(c.key, count); got != c.want[i] {
				t.Errorf("CluserForKey(%q, %d) = %d, want %d", c.key, count, got, c.want[i])
			}
		}
	}
}
