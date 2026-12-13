package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

//go:embed assets/kazemarket.ico
var appIcon []byte

//go:embed craft-engine.js
var craftScript []byte

//go:embed money.js
var moneyScript []byte

//go:embed assets/coins/*.png
var coinAssets embed.FS

var mu sync.Mutex
var client = &http.Client{Timeout: 45 * time.Second}

func main() {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	dir = filepath.Join(dir, "KazeMarketTrader")
	releaseDesktop, err := claimDesktopInstance(dir)
	if err != nil {
		reportError("Could not check the existing KazeMarket Trader window: " + err.Error())
		return
	}
	if releaseDesktop == nil {
		return
	}
	defer releaseDesktop()
	if err := os.MkdirAll(dir, 0700); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	session := newDesktopSession()
	mux.HandleFunc("/desktop-session", func(w http.ResponseWriter, r *http.Request) {
		if runtime.GOOS != "windows" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		session.serve(w, r)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/vnd.microsoft.icon")
		w.Write(appIcon)
	})
	mux.HandleFunc("GET /craft-engine.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(craftScript)
	})
	mux.HandleFunc("GET /money.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(moneyScript)
	})
	for _, metal := range []string{"gold", "silver", "copper"} {
		path := "assets/coins/" + metal + ".png"
		icon, err := coinAssets.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		mux.HandleFunc("GET /"+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "public, max-age=3600")
			w.Write(icon)
		})
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/api/")
		var u string
		if strings.HasPrefix(p, "tk/") {
			u = "https://auctionhouse.tk.gg/api/" + strings.TrimPrefix(p, "tk/")
		} else if strings.HasPrefix(p, "ahl/") {
			u = "https://api.ahledger.com/v1/" + strings.TrimPrefix(p, "ahl/")
		} else {
			http.Error(w, "Unknown source", 400)
			return
		}
		if r.URL.RawQuery != "" {
			u += "?" + r.URL.RawQuery
		}
		res, e := client.Get(u)
		if e != nil {
			http.Error(w, e.Error(), 502)
			return
		}
		defer res.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(res.StatusCode)
		io.Copy(w, io.LimitReader(res.Body, 40<<20))
	})
	for _, route := range []string{"portfolio", "wishlist", "tracked", "preferences"} {
		route := route
		mux.HandleFunc("/"+route, func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			defer mu.Unlock()
			f := filepath.Join(dir, route+".json")
			if r.Method == "POST" {
				b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
				if e != nil {
					http.Error(w, "Request body too large or unreadable", 413)
					return
				}
				if e == nil {
					if !json.Valid(b) {
						http.Error(w, "Invalid JSON", 400)
						return
					}
					{
						if old, err := os.ReadFile(f); err == nil {
							if err = atomicWrite(dir, f+".bak", old); err != nil {
								http.Error(w, err.Error(), 500)
								return
							}
						} else if !errors.Is(err, os.ErrNotExist) {
							http.Error(w, "Existing data unreadable", 500)
							return
						}
					}
					tmp, err := os.CreateTemp(dir, route+"-*.tmp")
					if err == nil {
						_, err = tmp.Write(b)
						if err == nil {
							err = tmp.Sync()
						}
						closeErr := tmp.Close()
						if err == nil {
							err = closeErr
						}
						if err == nil {
							err = os.Rename(tmp.Name(), f)
						}
						os.Remove(tmp.Name())
					}
					e = err
				}
				if e != nil {
					http.Error(w, e.Error(), 500)
					return
				}
				w.Write([]byte("ok"))
				return
			}
			b, e := os.ReadFile(f)
			if errors.Is(e, os.ErrNotExist) {
				b = []byte("[]")
			} else if e != nil || !json.Valid(b) {
				http.Error(w, "Local data unreadable or invalid", 500)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write(b)
		})
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	u := "http://" + l.Addr().String()
	srv := &http.Server{Handler: localGuard(l.Addr().String(), mux), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10}
	if runtime.GOOS != "windows" {
		fmt.Println(u)
		log.Fatal(srv.Serve(l))
		return
	}
	go func() {
		if err := srv.Serve(l); err != nil && err != http.ErrServerClosed {
			log.Print(err)
		}
	}()
	launchErr := desktop(u, session)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	if launchErr != nil {
		reportError(launchErr.Error())
	}
}

func localGuard(host string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		if r.Host != host {
			http.Error(w, "Invalid host", 403)
			return
		}
		if r.Method != "GET" && r.Method != "POST" {
			http.Error(w, "Method not allowed", 405)
			return
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "Cross-site request denied", 403)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, e := url.Parse(origin)
			if e != nil || u.Scheme != "http" || u.Host != host {
				http.Error(w, "Invalid origin", 403)
				return
			}
		}
		if r.Method == "POST" && r.Header.Get("Origin") != "http://"+host {
			http.Error(w, "Same-origin POST required", 403)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func atomicWrite(dir, path string, b []byte) error {
	f, e := os.CreateTemp(dir, "backup-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
