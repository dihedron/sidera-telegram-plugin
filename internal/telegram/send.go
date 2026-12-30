package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/dihedron/sidera/pkg/sdk"
)

// settings are what the configuration of the server has under settings.
type settings struct {
	Token sdk.Secret `sidera:"token,required" doc:"the token of the bot, from @BotFather, which is a secret: whoever has it is the bot"`
	Chat  int64      `sidera:"chat,required" doc:"the number of the chat that the bot writes to; those of groups and channels are negative"`
	Topic int64      `sidera:"topic" doc:"the number of a topic, in a group that has topics"`
}

// server is that of the Bot API; the tests have their own.
var server = "https://api.telegram.org"

// client follows no redirect: the message and the token are for Telegram only.
var client = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// token is what a token looks like. It becomes a part of the address.
var token = regexp.MustCompile(`^[0-9]{1,20}:[A-Za-z0-9_-]{10,100}$`)

// reply is what the Bot API answers.
type reply struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
	Parameters  struct {
		MigrateTo int64 `json:"migrate_to_chat_id"`
	} `json:"parameters"`
}

// send posts one notice, once.
func send(ctx context.Context, s settings, n sdk.Notice) error {
	if !token.Match(s.Token) {
		return sdk.Errorf("invalid_argument", "token: want one from @BotFather, a number, a colon and a word")
	}
	body, err := json.Marshal(messageOf(n, s.Chat, s.Topic))
	if err != nil {
		return err
	}
	q, err := http.NewRequestWithContext(ctx, http.MethodPost, server+"/bot"+string(s.Token)+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return sdk.Errorf("invalid_argument", "token: want one from @BotFather")
	}
	q.Header.Set("Content-Type", "application/json")
	r, err := client.Do(q)
	if err != nil {
		// the error of the client has the address in front, and so the token
		if e, ok := errors.AsType[*url.Error](err); ok {
			err = e.Err
		}
		return sdk.Errorf("unavailable", "Telegram cannot be reached: %v", err)
	}
	defer func() { _ = r.Body.Close() }()
	var a reply
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&a); err != nil {
		a = reply{} // not from the Bot API: the status has to do
	}
	return answer(r.StatusCode, a)
}

// answer is the error for an answer of the Bot API.
func answer(code int, a reply) error {
	says := plain(a.Description)
	switch {
	case code == http.StatusOK && a.OK:
		return nil
	case a.Parameters.MigrateTo != 0:
		return sdk.Errorf("invalid_argument", "chat: the group has another number now, %d: change the configuration", a.Parameters.MigrateTo)
	case code == http.StatusUnauthorized || code == http.StatusNotFound:
		return sdk.Errorf("permission", "Telegram answers %d: the token is wrong, or was replaced", code)
	case code == http.StatusForbidden:
		return sdk.Errorf("permission", "Telegram answers 403: the bot may not write to the chat: %s", says)
	case code == http.StatusBadRequest && strings.Contains(says, "not found"):
		return sdk.Errorf("not_found", "Telegram answers 400: %s", says)
	case code == http.StatusTooManyRequests || code >= 500:
		return sdk.Errorf("unavailable", "Telegram answers %d: %s", code, says)
	}
	return sdk.Errorf("invalid_argument", "Telegram answers %d: %s", code, says)
}

// plain is a text of the server for a line of the log.
func plain(text string) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return ' '
	}, text)
	return cut(text, 200)
}
