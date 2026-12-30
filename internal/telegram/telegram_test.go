package telegram

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/dihedron/sidera/pkg/sdk"
	"github.com/dihedron/sidera/pkg/sdk/sdktest"
)

const (
	word     = "a-token-of-the-test"
	fromEnv  = "token: env:TELEGRAM_TOKEN\nchat: -1001234567890\n"
	withPart = fromEnv + "topic: 7\n"
)

// api is a server of the Bot API that gives one answer and keeps the last
// message.
type api struct {
	mu     sync.Mutex
	status int
	answer string
	last   message
}

func newAPI(t *testing.T) *api {
	a := &api{status: 200, answer: `{"ok":true,"result":{}}`}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if r.Method != http.MethodPost || r.URL.Path != "/bot123:"+word+"/sendMessage" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("%s %s, %v", r.Method, r.URL, r.Header)
		}
		a.last = message{}
		if err := json.NewDecoder(r.Body).Decode(&a.last); err != nil {
			t.Error(err)
		}
		if a.status == 0 {
			select { // a server that hangs
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
			return
		}
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(a.status)
		_, _ = w.Write([]byte(a.answer))
	}))
	t.Cleanup(s.Close)
	was := server
	server = s.URL
	t.Cleanup(func() { server = was })
	t.Setenv("TELEGRAM_TOKEN", "123:"+word)
	return a
}

func (a *api) answers(status int, answer string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.status, a.answer = status, answer
}

func (a *api) message() message {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.last
}

// part is the text that an entity covers.
func part(m message, e entity) string {
	return string(utf16.Decode(utf16.Encode([]rune(m.Text))[e.Offset : e.Offset+e.Length]))
}

func TestChannel(t *testing.T) {
	a := newAPI(t)
	sdktest.Channel(t, Plugin(), "telegram", withPart, func(n sdk.Notice) {
		m := a.message()
		if m.Chat != -1001234567890 || m.Topic != 7 || !m.Preview.Disabled || m.Silent != quiet[n.Event] || len(m.Entities) != 2 {
			t.Fatalf("%+v", m)
		}
		title, text := part(m, m.Entities[0]), part(m, m.Entities[1])
		if m.Entities[0].Type != "bold" || title != "sidera: "+n.Event || m.Entities[1].Type != "pre" || !strings.HasSuffix(m.Text, "\n"+n.URL) {
			t.Errorf("%+v", m)
		}
		// all that people wrote is in the block of code
		if rest := strings.Replace(m.Text, text, "", 1); n.Voyage.Name != "" && (!strings.Contains(text, n.Voyage.Name) || strings.Contains(rest, n.Voyage.Name)) {
			t.Errorf("%q, and %q around it", text, rest)
		}
	})
}

func TestAnswers(t *testing.T) {
	a := newAPI(t)
	for _, c := range []struct {
		status       int
		answer, kind string
	}{
		{401, `{"ok":false,"error_code":401,"description":"Unauthorized"}`, "permission"},
		{404, `{"ok":false,"error_code":404,"description":"Not Found"}`, "permission"},
		{403, `{"ok":false,"error_code":403,"description":"Forbidden: bot was blocked by the user"}`, "permission"},
		{400, `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`, "not_found"},
		{400, `{"ok":false,"error_code":400,"description":"Bad Request: message is too long"}`, "invalid_argument"},
		{400, `{"ok":false,"error_code":400,"description":"Bad Request: group chat was upgraded","parameters":{"migrate_to_chat_id":-100987}}`, "invalid_argument"},
		{429, `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 9","parameters":{"retry_after":9}}`, "unavailable"},
		{502, `<html>`, "unavailable"},
		{302, ``, "invalid_argument"},
		{200, `<html>a page to sign in</html>`, "invalid_argument"},
		{200, `{"ok":false}`, "invalid_argument"},
		{0, ``, "timeout"},
	} {
		a.answers(c.status, c.answer)
		sdktest.ChannelFails(t, Plugin(), "telegram", fromEnv, c.kind)
	}
	err := answer(400, reply{Description: "group \x1b[31m", Parameters: struct {
		MigrateTo int64 `json:"migrate_to_chat_id"`
	}{-100987}})
	if !strings.Contains(err.Error(), "-100987") {
		t.Errorf("the new number is not in %v", err)
	}
	if err := answer(400, reply{Description: "a\x1b[31m\nb"}); strings.ContainsAny(err.Error(), "\x1b\n") {
		t.Errorf("%q", err)
	}
}

func TestToken(t *testing.T) {
	newAPI(t)
	for _, text := range []string{"123", "123:short", "123:" + word + "/../x", "bot123:" + word, "123:" + word + "?x=1"} {
		t.Setenv("TELEGRAM_TOKEN", text)
		sdktest.ChannelFails(t, Plugin(), "telegram", fromEnv, "invalid_argument")
	}
	// nobody listens there
	t.Setenv("TELEGRAM_TOKEN", "123:"+word)
	server = "http://127.0.0.1:1"
	sdktest.ChannelFails(t, Plugin(), "telegram", fromEnv, "unavailable")
	if err := send(t.Context(), settings{Token: sdk.Secret("123:" + word), Chat: 1}, sdk.Notice{}); err == nil || strings.Contains(err.Error(), word) {
		t.Errorf("the token is in the error: %v", err)
	}
}

// FuzzMessage: whatever the names are, the message has a size that Telegram
// takes, and formats that lie within it.
func FuzzMessage(f *testing.F) {
	for _, n := range sdktest.Notices() {
		f.Add(n.Event, n.Text, n.URL)
	}
	f.Add("failed", strings.Repeat("😀", 5000), "")
	f.Add("failed", "\xff\xfe", "")
	f.Fuzz(func(t *testing.T, event, text, url string) {
		if len(event) > 50 || len(url) > 1000 {
			t.Skip("sidera makes them")
		}
		m := messageOf(sdk.Notice{Event: event, Text: text, URL: url}, 1, 0)
		all := units(m.Text)
		if all > 4096 {
			t.Errorf("%d units", all)
		}
		for _, e := range m.Entities {
			if e.Offset < 0 || e.Length < 1 || e.Offset+e.Length > all {
				t.Errorf("%+v in %d units", e, all)
			}
		}
	})
}
