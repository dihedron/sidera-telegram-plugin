//go:build lab

package telegram

import (
	"os"
	"testing"
	"time"

	"github.com/dihedron/sidera/pkg/sdk"
	"github.com/dihedron/sidera/pkg/sdk/sdktest"
)

// TestLab sends every kind of notice to Telegram itself, for a person to look at.
// TELEGRAM_TOKEN_FILE is a file with the token of a bot, by its absolute path, and
// TELEGRAM_CHAT the number of a chat that it may write to.
func TestLab(t *testing.T) {
	file, chat := os.Getenv("TELEGRAM_TOKEN_FILE"), os.Getenv("TELEGRAM_CHAT")
	if file == "" || chat == "" {
		t.Fatal("set TELEGRAM_TOKEN_FILE and TELEGRAM_CHAT")
	}
	sdktest.Channel(t, Plugin(), "telegram", "token: file:"+file+"\nchat: "+chat+"\n", func(n sdk.Notice) {
		t.Logf("%s: %s", n.Event, n.Subject)
		time.Sleep(3500 * time.Millisecond) // a group takes 20 messages a minute
	})
	t.Setenv("TELEGRAM_TOKEN", "123:"+word)
	sdktest.ChannelFails(t, Plugin(), "telegram", "token: env:TELEGRAM_TOKEN\nchat: 1\n", "permission")
	sdktest.ChannelFails(t, Plugin(), "telegram", "token: file:"+file+"\nchat: 1\n", "not_found")
}
