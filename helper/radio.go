package main

// /f1/radio fetches one team radio message for the dashboard, so it can write it out straight away.
// F1 does not let a web page read these files (no CORS), only play them. Only F1's own radio files pass.

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

var radioPath = regexp.MustCompile(`^/static/\d{4}/[A-Za-z0-9_\-]+/[A-Za-z0-9_\-]+/TeamRadio/[A-Za-z0-9_\-]+\.mp3$`)
var radioClient = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func radioURL(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "livetiming.formula1.com" || u.RawQuery != "" || u.Fragment != "" || u.User != nil || !radioPath.MatchString(u.Path) {
		return "", false
	}
	return "https://livetiming.formula1.com" + u.Path, true
}

func radioRoute(mux *http.ServeMux) {
	mux.HandleFunc("/f1/radio", func(w http.ResponseWriter, r *http.Request) {
		if !cors(w, r) {
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "GET only", http.StatusMethodNotAllowed)
			return
		}
		u, ok := radioURL(r.URL.Query().Get("u"))
		if !ok {
			http.Error(w, "alleen boardradio van F1", http.StatusBadRequest)
			return
		}
		req, _ := http.NewRequest(http.MethodGet, u, nil)
		req.Header.Set("User-Agent", "F1Koppeling/1.3")
		resp, err := radioClient.Do(req)
		if err != nil {
			http.Error(w, "F1 niet bereikbaar", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			http.Error(w, "F1 gaf "+resp.Status, http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Header().Set("Cache-Control", "max-age=86400")
		io.Copy(w, io.LimitReader(resp.Body, 5<<20))
	})
}
