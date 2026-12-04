// F1 Koppeling: a tiny local bridge so the F1 Live Tracker website may talk to MultiViewer.
// It only listens on this computer (127.0.0.1:10102), only forwards to MultiViewer's API
// (127.0.0.1:10101/api/graphql) and only answers the F1 Live Tracker website.
// With an F1 TV token (see f1.go) it also fetches real car positions and telemetry from F1,
// and it fetches team radio files so the dashboard can write them out (see radio.go).
package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const target = "http://127.0.0.1:10101/api/graphql"

// Only the dashboard itself, plus a copy on this computer for testing. No "null" (local files, sandboxed frames)
// and an exact host match, so http://localhost.example.com does not pass.
func allowed(origin string) bool {
	if origin == "https://unlucky89lj.github.io" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" || u.Path != "" {
		return false
	}
	h := u.Hostname()
	return h == "localhost" || h == "127.0.0.1"
}

// Against DNS rebinding: a website that points its own name at 127.0.0.1 still sends its own name as Host.
func localHost(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}
	return h == "127.0.0.1" || h == "localhost"
}

func cors(w http.ResponseWriter, r *http.Request) bool {
	if !localHost(r.Host) {
		http.Error(w, "host not allowed", http.StatusForbidden)
		return false
	}
	o := r.Header.Get("Origin")
	if o != "" && !allowed(o) {
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return false
	}
	if o != "" {
		w.Header().Set("Access-Control-Allow-Origin", o)
		w.Header().Set("Vary", "Origin")
	}
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Private-Network", "true")
	w.Header().Set("Access-Control-Max-Age", "600")
	return true
}

func main() {
	client := &http.Client{Timeout: 10 * time.Second}
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		if !cors(w, r) {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"app":"F1 Koppeling","version":"1.3","f1tv":true,"radio":true}`)
	})
	mux.HandleFunc("/quit", func(w http.ResponseWriter, r *http.Request) {
		if !cors(w, r) || r.Method != http.MethodPost {
			return
		}
		fmt.Fprint(w, `{"ok":true}`)
		go func() { time.Sleep(200 * time.Millisecond); os.Exit(0) }()
	})
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		if !cors(w, r) {
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		req, _ := http.NewRequest(http.MethodPost, target, strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			fmt.Fprint(w, `{"errors":[{"message":"MultiViewer is niet open"}]}`)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})
	F1.routes(mux)
	radioRoute(mux)
	go F1.loop()
	ln, err := net.Listen("tcp", "127.0.0.1:10102")
	if err != nil { // already running
		os.Exit(0)
	}
	http.Serve(ln, mux)
}
