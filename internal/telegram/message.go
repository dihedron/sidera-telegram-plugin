package telegram

import (
	"strings"
	"unicode/utf16"

	"github.com/dihedron/sidera/pkg/sdk"
)

// maxText bounds the text of a notice, in UTF-16 units: a message of Telegram has
// at most 4096, with its title and its address. Those of sidera are far shorter.
const maxText = 2500

// message is what sendMessage of the Bot API takes.
type message struct {
	Chat     int64    `json:"chat_id"`
	Topic    int64    `json:"message_thread_id,omitempty"`
	Text     string   `json:"text"`
	Entities []entity `json:"entities"`
	Preview  preview  `json:"link_preview_options"`
	Silent   bool     `json:"disable_notification,omitempty"`
}

// entity is a format of a part of the text. Offset and Length count units of
// UTF-16.
type entity struct {
	Type   string `json:"type"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

// preview is off: for one, Telegram would open the address of the page.
type preview struct {
	Disabled bool `json:"is_disabled"`
}

// quiet are the events that make no sound, as nobody has to do anything.
var quiet = map[string]bool{"recovered": true, "drift": true, "succeeded": true}

// messageOf makes the message of a notice: the event as a title, the text and the
// address of the page. The names that people chose are in the text only, which is
// a block of code: anywhere else Telegram makes links of addresses, and tells
// people whose name follows an @, whatever the format of the message.
func messageOf(n sdk.Notice, chat, topic int64) message {
	title := "sidera: " + n.Event
	text := cut(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(n.Text), n.URL)), maxText)
	m := message{Chat: chat, Topic: topic, Text: title, Entities: []entity{{"bold", 0, units(title)}}, Preview: preview{true}, Silent: quiet[n.Event]}
	if text != "" {
		m.Entities = append(m.Entities, entity{"pre", units(title) + 1, units(text)})
		m.Text += "\n" + text
	}
	if n.URL != "" {
		m.Text += "\n" + n.URL
	}
	return m
}

// units is the length of a text as Telegram counts it.
func units(text string) int { return len(utf16.Encode([]rune(text))) }

// cut shortens a text to at most limit units.
func cut(text string, limit int) string {
	if units(text) <= limit {
		return text
	}
	n := 0
	for i, r := range text {
		if n += utf16.RuneLen(r); n > limit-3 {
			return strings.TrimSpace(text[:i]) + "..."
		}
	}
	return text
}
