package fetch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
)

func serve(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestClientRefusesPrivateAddresses(t *testing.T) {
	asked := false
	local := serve(t, func(http.ResponseWriter, *http.Request) { asked = true })
	port := local[strings.LastIndex(local, ":"):]

	for _, link := range []string{local, "http://localhost" + port, "http://[::ffff:127.0.0.1]" + port} {
		if resp, err := NewClient().Get(link); err == nil {
			resp.Body.Close()
			t.Errorf("a request to %s was answered, want it refused", link)
		}
	}

	redirected := false
	redirect := serve(t, func(w http.ResponseWriter, r *http.Request) {
		redirected = true
		http.Redirect(w, r, local, http.StatusFound)
	})
	client := newClient(func(network, address string, c syscall.RawConn) error {
		if "http://"+address == redirect {
			return nil
		}
		return refusePrivate(network, address, c)
	})
	if resp, err := client.Get(redirect); err == nil {
		resp.Body.Close()
		t.Error("a redirect to localhost was followed, want it refused")
	}
	if !redirected {
		t.Error("the page that redirects to localhost never got a request, so nothing followed its redirect")
	}
	if asked {
		t.Error("the server on localhost got a request")
	}

	for address, want := range map[string]bool{
		"127.0.0.1:80":              false,
		"10.0.0.5:80":               false,
		"172.16.0.1:443":            false,
		"192.168.1.1:80":            false,
		"169.254.169.254:80":        false,
		"100.64.0.1:80":             false,
		"0.0.0.0:80":                false,
		"[::1]:80":                  false,
		"[fd00::1]:80":              false,
		"[fe80::1%eth0]:80":         false,
		"[::ffff:10.0.0.5]:80":      false,
		"0.1.2.3:80":                false,
		"192.0.0.8:80":              false,
		"198.18.0.1:80":             false,
		"240.0.0.1:80":              false,
		"[64:ff9b::10.0.0.5]:80":    false,
		"[64:ff9b:1::a00:5]:80":     false,
		"[2001::a00:5]:80":          false,
		"[2001:db8::1]:80":          false,
		"[2002:a00:5::1]:80":        false,
		"[fec0::1]:80":              false,
		"93.184.215.14:443":         true,
		"[2606:4700::6810:1]:443":   true,
		"[::ffff:93.184.215.14]:80": true,
	} {
		if err := refusePrivate("tcp", address, nil); (err == nil) != want {
			t.Errorf("refusePrivate(%s) = %v, want allowed: %v", address, err, want)
		}
	}
}
