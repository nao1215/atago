package proxyguard

import "testing"

func TestProxyURLPolicy(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		url           string
		remote, valid bool
	}{
		{"http://127.0.0.1:8080", false, true}, {"https://[::1]", false, true}, {"http://localhost/", false, true},
		{"https://example.invalid", false, false}, {"https://example.invalid", true, true},
		{"http://192.168.1.1", false, false}, {"http://0.0.0.0", false, false},
		{"http://127.0.0.1/api", false, false}, {"http://user:password@127.0.0.1", false, false},
		{"http://127.0.0.1?x=1", false, false}, {"http://127.0.0.1#x", false, false},
		{"file:///tmp/server", true, false}, {"${missing}", false, false}, {"http://127.0.0.1:99999", false, false},
	} {
		t.Run(tc.url, func(t *testing.T) {
			t.Parallel()
			_, err := ProxyURL(tc.url, tc.remote)
			if (err == nil) != tc.valid {
				t.Fatalf("error=%v valid=%t", err, tc.valid)
			}
		})
	}
	if conn, err := DialProxy(t.Context(), "tcp", "203.0.113.1:80", false); err == nil {
		_ = conn.Close()
		t.Fatal("non-loopback dial allowed")
	}
}
