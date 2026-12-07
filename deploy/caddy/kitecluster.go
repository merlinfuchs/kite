// Package kitecluster is a load balancing policy for Caddy's reverse proxy,
// lb_policy kite_cluster. It sends the API requests of an app to the cluster
// of kite-service that runs it, which util.CluserForKey picks. deploy/caddy.sh
// builds Caddy with it.
package kitecluster

import (
	"encoding/binary"
	"net/http"
	"regexp"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp/reverseproxy"
)

func init() {
	caddy.RegisterModule(Selection{})
}

// Selection picks upstream N for the apps of cluster N, so the upstreams must
// be the clusters in order. Requests that aren't for an app go to cluster 0.
//
// It doesn't skip upstreams that are down, like Caddy's own policies do.
// Requests for an app must never go to a cluster that doesn't run it.
type Selection struct{}

func (Selection) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.reverse_proxy.selection_policies.kite_cluster",
		New: func() caddy.Module { return new(Selection) },
	}
}

var appPath = regexp.MustCompile(`^/v1/(?:apps|webhooks)/([^/]+)/`)

func (Selection) Select(pool reverseproxy.UpstreamPool, r *http.Request, _ http.ResponseWriter) *reverseproxy.Upstream {
	if len(pool) == 0 {
		return nil
	}
	m := appPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		return pool[0]
	}
	return pool[clusterForKey(m[1], len(pool))]
}

func (s *Selection) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	d.Next() // consume policy name
	if d.NextArg() {
		return d.ArgErr()
	}
	return nil
}

// clusterForKey is a copy of util.CluserForKey in kite-service, which is
// internal to its module. It splits the 32-bit MurmurHash2 of the key into
// equal ranges, one for each cluster.
func clusterForKey(key string, clusterCount int) int {
	if clusterCount == 0 {
		return 0
	}
	h := murmurHash2_32([]byte(key), 0)
	return int(uint32((uint64(h) * uint64(clusterCount)) >> 32))
}

func murmurHash2_32(data []byte, seed uint32) uint32 {
	const (
		m uint32 = 0x5bd1e995
		r uint32 = 24
	)

	h := seed ^ uint32(len(data))

	for len(data) >= 4 {
		k := binary.LittleEndian.Uint32(data)

		k *= m
		k ^= k >> r
		k *= m

		h *= m
		h ^= k

		data = data[4:]
	}

	switch len(data) {
	case 3:
		h ^= uint32(data[2]) << 16
		fallthrough
	case 2:
		h ^= uint32(data[1]) << 8
		fallthrough
	case 1:
		h ^= uint32(data[0])
		h *= m
	}

	h ^= h >> 13
	h *= m
	h ^= h >> 15

	return h
}

var (
	_ reverseproxy.Selector = (*Selection)(nil)
	_ caddyfile.Unmarshaler = (*Selection)(nil)
)
