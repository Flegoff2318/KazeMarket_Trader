package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalGuard(t *testing.T) {
	h := localGuard("127.0.0.1:1234", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	for _, c := range []struct {
		method, host, origin, site string
		status                     int
	}{{"GET", "127.0.0.1:1234", "", "", 200}, {"POST", "127.0.0.1:1234", "http://127.0.0.1:1234", "same-origin", 200}, {"POST", "127.0.0.1:1234", "", "", 403}, {"POST", "127.0.0.1:1234", "https://evil.test", "cross-site", 403}, {"GET", "evil.test", "", "", 403}, {"DELETE", "127.0.0.1:1234", "", "", 405}} {
		r := httptest.NewRequest(c.method, "http://"+c.host+"/", nil)
		r.Header.Set("Origin", c.origin)
		r.Header.Set("Sec-Fetch-Site", c.site)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Fatalf("%+v got %d", c, w.Code)
		}
	}
}
func TestAtomicWrite(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "x.json")
	for _, v := range []string{"[]", "{}"} {
		if e := atomicWrite(d, p, []byte(v)); e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(p)
		if e != nil || string(b) != v {
			t.Fatal(string(b), e)
		}
	}
}
