// Real car positions and telemetry with the user's own F1 TV account.
// The F1 live timing only sends Position and CarData to a subscriber, and only with an
// "Authorization: Bearer <token>" header, which a web page cannot add. F1 Koppeling adds it.
// The token is pasted on F1 Koppeling's own page (http://127.0.0.1:10102/), is kept in a file
// on this computer and is never sent anywhere but to livetiming.formula1.com.
package main

import (
	"bufio"
	"bytes"
	"compress/flate"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const f1URL = "wss://livetiming.formula1.com/signalrcore"

// ---------- token ----------

func tokenPath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "F1Koppeling", "f1tv-token.txt")
}

func loadToken() string {
	b, err := os.ReadFile(tokenPath())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// parseToken accepts the bare token or the whole "login-session" cookie of f1tv.formula1.com
// (URL-encoded JSON with data.subscriptionToken), so nobody needs a decoder website.
func parseToken(in string) (string, error) {
	s := strings.Trim(strings.TrimSpace(in), `"'`)
	for i := 0; i < 2 && strings.Contains(s, "%"); i++ {
		if u, err := url.QueryUnescape(s); err == nil {
			s = u
		}
	}
	if strings.HasPrefix(s, "{") {
		var c struct {
			Data struct {
				SubscriptionToken string `json:"subscriptionToken"`
			} `json:"data"`
		}
		if json.Unmarshal([]byte(s), &c) == nil && c.Data.SubscriptionToken != "" {
			s = c.Data.SubscriptionToken
		}
	}
	if _, err := tokenExp(s); err != nil {
		return "", err
	}
	return s, nil
}

func tokenExp(t string) (time.Time, error) {
	p := strings.Split(t, ".")
	if len(p) != 3 {
		return time.Time{}, errors.New("dit lijkt geen F1 TV-token")
	}
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(p[1], "="))
	if err != nil {
		return time.Time{}, errors.New("dit lijkt geen F1 TV-token")
	}
	var c struct {
		Exp float64 `json:"exp"`
	}
	if json.Unmarshal(b, &c) != nil || c.Exp == 0 {
		return time.Time{}, errors.New("dit lijkt geen F1 TV-token")
	}
	return time.Unix(int64(c.Exp), 0), nil
}

// ---------- shared state ----------

type f1Live struct {
	mu        sync.Mutex
	session   string
	status    string
	pos       []any // latest Position batches
	car       []any // latest CarData entries
	connected bool
	err       string
	lastWant  time.Time
	lastPos   time.Time
	since     time.Time
	tokenCh   chan struct{}
}

var F1 = &f1Live{tokenCh: make(chan struct{}, 1)}

func (f *f1Live) want() {
	f.mu.Lock()
	f.lastWant = time.Now()
	f.mu.Unlock()
}

func (f *f1Live) wanted() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return time.Since(f.lastWant) < 2*time.Minute
}

func (f *f1Live) setErr(e string) {
	f.mu.Lock()
	f.err = e
	f.mu.Unlock()
}

func keepLast(a []any, n int) []any {
	if len(a) > n {
		return append([]any(nil), a[len(a)-n:]...)
	}
	return a
}

func inflate(s string) (map[string]any, error) {
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(flate.NewReader(bytes.NewReader(raw)))
	if err != nil {
		return nil, err
	}
	var m map[string]any
	return m, json.Unmarshal(b, &m)
}

func (f *f1Live) topic(name string, v any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch name {
	case "SessionInfo":
		if m, ok := v.(map[string]any); ok && m["Key"] != nil {
			k := fmt.Sprint(m["Key"])
			if k != f.session {
				f.session, f.pos, f.car = k, nil, nil
			}
		}
	case "SessionStatus":
		if m, ok := v.(map[string]any); ok && m["Status"] != nil {
			f.status = fmt.Sprint(m["Status"])
		}
	case "Position.z", "CarData.z":
		s, ok := v.(string)
		if !ok || s == "" {
			return
		}
		m, err := inflate(s)
		if err != nil {
			return
		}
		if name == "Position.z" {
			if a, ok := m["Position"].([]any); ok && len(a) > 0 {
				f.pos = keepLast(append(f.pos, a...), 40)
				f.lastPos = time.Now()
			}
		} else if a, ok := m["Entries"].([]any); ok {
			f.car = keepLast(append(f.car, a...), 40)
		}
	}
}

// ---------- a small WebSocket client (RFC 6455), so F1 Koppeling needs no extra packages ----------

type wsConn struct {
	c  net.Conn
	br *bufio.Reader
	mu sync.Mutex
}

type httpStatusErr int

func (e httpStatusErr) Error() string { return fmt.Sprintf("HTTP %d", int(e)) }

func wsDial(raw string, hdr map[string]string) (*wsConn, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	c, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", u.Hostname()+":443", &tls.Config{ServerName: u.Hostname()})
	if err != nil {
		return nil, err
	}
	kb := make([]byte, 16)
	rand.Read(kb)
	key := base64.StdEncoding.EncodeToString(kb)
	var req strings.Builder
	fmt.Fprintf(&req, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n", u.RequestURI(), u.Host, key)
	for k, v := range hdr {
		fmt.Fprintf(&req, "%s: %s\r\n", k, v)
	}
	req.WriteString("\r\n")
	c.SetDeadline(time.Now().Add(15 * time.Second))
	if _, err := c.Write([]byte(req.String())); err != nil {
		c.Close()
		return nil, err
	}
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		c.Close()
		return nil, err
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		c.Close()
		return nil, httpStatusErr(resp.StatusCode)
	}
	h := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	if resp.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(h[:]) {
		c.Close()
		return nil, errors.New("onverwacht antwoord van de live timing")
	}
	c.SetDeadline(time.Time{})
	return &wsConn{c: c, br: br}, nil
}

func (w *wsConn) write(op byte, p []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	h := []byte{0x80 | op}
	switch n := len(p); {
	case n < 126:
		h = append(h, 0x80|byte(n))
	case n < 65536:
		h = append(h, 0x80|126, byte(n>>8), byte(n))
	default:
		h = append(h, 0x80|127)
		h = binary.BigEndian.AppendUint64(h, uint64(n))
	}
	m := make([]byte, 4)
	rand.Read(m)
	h = append(h, m...)
	b := make([]byte, len(p))
	for i := range p {
		b[i] = p[i] ^ m[i%4]
	}
	w.c.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := w.c.Write(append(h, b...))
	return err
}

// read returns the next complete text or binary message, answering pings on the way.
func (w *wsConn) read() ([]byte, error) {
	var msg []byte
	for {
		var h [2]byte
		if _, err := io.ReadFull(w.br, h[:]); err != nil {
			return nil, err
		}
		fin, op, n := h[0]&0x80 != 0, h[0]&0x0f, uint64(h[1]&0x7f)
		switch n {
		case 126:
			var b [2]byte
			if _, err := io.ReadFull(w.br, b[:]); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(b[:]))
		case 127:
			var b [8]byte
			if _, err := io.ReadFull(w.br, b[:]); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(b[:])
		}
		if n > 32<<20 {
			return nil, errors.New("bericht te groot")
		}
		var mask []byte
		if h[1]&0x80 != 0 {
			mask = make([]byte, 4)
			if _, err := io.ReadFull(w.br, mask); err != nil {
				return nil, err
			}
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(w.br, p); err != nil {
			return nil, err
		}
		if mask != nil {
			for i := range p {
				p[i] ^= mask[i%4]
			}
		}
		switch op {
		case 0x8:
			return nil, errors.New("verbinding gesloten door F1")
		case 0x9:
			w.write(0xA, p)
			continue
		case 0xA:
			continue
		}
		msg = append(msg, p...)
		if fin {
			return msg, nil
		}
	}
}

func (w *wsConn) close() { w.c.Close() }

// ---------- SignalR Core: handshake, subscribe, and the "feed" messages ----------

const rs = "\x1e"

func (f *f1Live) runOnce(token string) error {
	hdr := map[string]string{"User-Agent": "F1Koppeling/1.2"}
	if token != "" {
		hdr["Authorization"] = "Bearer " + token
	}
	ws, err := wsDial(f1URL, hdr)
	if err != nil {
		return err
	}
	defer ws.close()
	if err := ws.write(0x1, []byte(`{"protocol":"json","version":1}`+rs)); err != nil {
		return err
	}
	f.mu.Lock()
	f.connected, f.err, f.since = true, "", time.Now()
	f.mu.Unlock()
	defer func() { f.mu.Lock(); f.connected = false; f.mu.Unlock() }()

	stop := make(chan struct{})
	defer close(stop)
	go func() { // keep-alive, and hang up when the dashboard is no longer asking
		t := time.NewTicker(10 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				if !f.wanted() || loadToken() != token { // idle, or the token was changed or removed
					ws.close()
					return
				}
				if ws.write(0x1, []byte(`{"type":6}`+rs)) != nil {
					return
				}
			}
		}
	}()

	subscribed := false
	for {
		ws.c.SetReadDeadline(time.Now().Add(45 * time.Second))
		data, err := ws.read()
		if err != nil {
			if !f.wanted() {
				return nil
			}
			return err
		}
		for _, part := range strings.Split(string(data), rs) {
			if strings.TrimSpace(part) == "" {
				continue
			}
			var m map[string]any
			if json.Unmarshal([]byte(part), &m) != nil {
				continue
			}
			if !subscribed { // the handshake answer is "{}"
				subscribed = true
				sub := `{"type":1,"invocationId":"1","target":"Subscribe","arguments":[["SessionInfo","SessionStatus","Position.z","CarData.z"]]}` + rs
				if err := ws.write(0x1, []byte(sub)); err != nil {
					return err
				}
				continue
			}
			switch t, _ := m["type"].(float64); t {
			case 3:
				if r, ok := m["result"].(map[string]any); ok {
					for _, k := range []string{"SessionInfo", "SessionStatus", "Position.z", "CarData.z"} {
						if v, ok := r[k]; ok {
							f.topic(k, v)
						}
					}
				}
				if e, ok := m["error"].(string); ok && e != "" {
					return errors.New(e)
				}
			case 1:
				if m["target"] == "feed" {
					if a, ok := m["arguments"].([]any); ok && len(a) >= 2 {
						if name, ok := a[0].(string); ok {
							f.topic(name, a[1])
						}
					}
				}
			case 7:
				return errors.New("verbinding gesloten door F1")
			}
			f.checkPositions()
		}
	}
}

// With a running session and no positions after half a minute, the token did not work.
func (f *f1Live) checkPositions() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if strings.EqualFold(f.status, "Started") && time.Since(f.since) > 30*time.Second && time.Since(f.lastPos) > 30*time.Second {
		f.err = "F1 stuurt geen posities. Het token is waarschijnlijk verlopen, of het account heeft geen F1 TV-abonnement. Plak een nieuw token."
	} else if f.err != "" && time.Since(f.lastPos) < 5*time.Second {
		f.err = ""
	}
}

func (f *f1Live) loop() {
	wait := 5 * time.Second
	for {
		tok := loadToken()
		if tok == "" || !f.wanted() {
			select {
			case <-f.tokenCh:
			case <-time.After(2 * time.Second):
			}
			continue
		}
		if exp, err := tokenExp(tok); err == nil && time.Now().After(exp) {
			f.setErr("Het F1 TV-token is verlopen. Plak een nieuw token.")
			<-f.tokenCh
			continue
		}
		err := f.runOnce(tok)
		var hs httpStatusErr
		switch {
		case err == nil:
			wait = 5 * time.Second
			continue
		case errors.As(err, &hs) && (hs == 401 || hs == 403):
			f.setErr("F1 weigert het token (verlopen?). Plak een nieuw token.")
			<-f.tokenCh // no point retrying with the same token
			wait = 5 * time.Second
			continue
		default:
			f.setErr("Geen verbinding met de live timing van F1: " + err.Error())
		}
		select {
		case <-f.tokenCh:
			wait = 5 * time.Second
		case <-time.After(wait):
			if wait < time.Minute {
				wait *= 2
			}
		}
	}
}

// ---------- HTTP: what the dashboard reads, and the token page ----------

func (f *f1Live) statusJSON() map[string]any {
	tok := loadToken()
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string]any{"token": tok != "", "connected": f.connected, "session": f.session, "err": f.err,
		"positions": time.Since(f.lastPos) < 10*time.Second}
	if exp, err := tokenExp(tok); err == nil {
		out["exp"] = exp.UTC().Format(time.RFC3339)
	}
	return out
}

func samePage(r *http.Request) bool { // a form on F1 Koppeling's own page, never another website
	o := r.Header.Get("Origin")
	return o == "http://127.0.0.1:10102" || o == "http://localhost:10102"
}

func (f *f1Live) routes(mux *http.ServeMux) {
	mux.HandleFunc("/f1/status", func(w http.ResponseWriter, r *http.Request) {
		if !cors(w, r) {
			return
		}
		f.want()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(f.statusJSON())
	})
	mux.HandleFunc("/f1/pos", func(w http.ResponseWriter, r *http.Request) {
		if !cors(w, r) {
			return
		}
		f.want()
		f.mu.Lock()
		out := map[string]any{"session": f.session, "Position": map[string]any{"Position": f.pos}, "CarData": map[string]any{"Entries": f.car}}
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("/f1/token", func(w http.ResponseWriter, r *http.Request) {
		if !localHost(r.Host) || r.Method != http.MethodPost || !samePage(r) {
			http.Error(w, "niet toegestaan", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		msg := "Opgeslagen."
		if r.FormValue("forget") != "" {
			os.Remove(tokenPath())
			msg = "Token verwijderd."
		} else if t, err := parseToken(r.FormValue("t")); err != nil {
			msg = err.Error()
		} else if err := os.MkdirAll(filepath.Dir(tokenPath()), 0o700); err != nil {
			msg = err.Error()
		} else if err := os.WriteFile(tokenPath(), []byte(t), 0o600); err != nil {
			msg = err.Error()
		}
		f.setErr("")
		select {
		case f.tokenCh <- struct{}{}:
		default:
		}
		http.Redirect(w, r, "/?m="+url.QueryEscape(msg), http.StatusSeeOther)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !localHost(r.Host) || r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		st := f.statusJSON()
		state := "Nog geen token opgeslagen."
		if st["token"] == true {
			state = "Token opgeslagen"
			if e, ok := st["exp"].(string); ok {
				if t, err := time.Parse(time.RFC3339, e); err == nil {
					state += ", geldig tot " + t.Local().Format("2 Jan 15:04")
				}
			}
			state += "."
			if st["positions"] == true {
				state += " Er komen nu echte posities binnen."
			}
		}
		if e, _ := st["err"].(string); e != "" {
			state += " " + e
		}
		m := r.URL.Query().Get("m")
		fmt.Fprintf(w, tokenPage, html.EscapeString(m), html.EscapeString(state))
	})
}

const tokenPage = `<!DOCTYPE html><html lang="nl"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>F1 Koppeling</title><style>
body{font:15px/1.5 system-ui,sans-serif;background:#0b0c10;color:#f2f3f5;max-width:640px;margin:30px auto;padding:0 16px}
h1{font-size:22px;border-bottom:3px solid #e10600;padding-bottom:6px}b{color:#fff}.m{color:#ffd400}.s{background:#15161c;border:1px solid #2a2d38;border-radius:8px;padding:10px 12px}
textarea{width:100%%;height:90px;background:#1c1e26;color:#f2f3f5;border:1px solid #2a2d38;border-radius:6px;font:12px monospace}
button{background:#e10600;color:#fff;border:0;border-radius:6px;padding:9px 16px;font-weight:700;cursor:pointer;margin-top:8px}button.g{background:#2a2d38}
li{margin-bottom:6px}.d{color:#8a8f9c;font-size:13px}</style></head><body>
<h1>F1 Koppeling · echte posities met je F1 TV-account</h1>
<p class="m">%s</p><p class="s">%s</p>
<ol>
<li>Log in op <b>f1tv.formula1.com</b> in Chrome, Edge of Firefox.</li>
<li>Druk op <b>F12</b>, kies <b>Application</b> (Firefox: <b>Opslag</b>), dan <b>Cookies</b> en <b>https://f1tv.formula1.com</b>.</li>
<li>Klik op de cookie <b>login-session</b> en kopieer de hele <b>waarde</b>.</li>
<li>Plak hem hieronder en klik op Opslaan. Klik daarna in het dashboard op <b>Live</b>.</li>
</ol>
<form method="post" action="/f1/token"><textarea name="t" placeholder="Plak hier de waarde van login-session (of alleen het token)" autocomplete="off" spellcheck="false"></textarea>
<button type="submit">Opslaan</button> <button class="g" type="submit" name="forget" value="1">Token verwijderen</button></form>
<p class="d">Het token blijft alleen op deze computer en gaat alleen naar livetiming.formula1.com. Het is ongeveer 4 dagen geldig; daarna plak je een nieuw. Dit is geen officiële F1-app: F1 kan deze manier blokkeren. Je wachtwoord heeft F1 Koppeling nooit nodig.</p>
</body></html>`
