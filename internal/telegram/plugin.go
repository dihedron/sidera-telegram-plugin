// Package telegram is the plugin: the kind of channel telegram, which sends the
// notices of "sidera serve" to Telegram (.specs/sidera-telegram-plugin.md).
package telegram

import (
	"github.com/dihedron/sidera-telegram-plugin/pkg/metadata"
	"github.com/dihedron/sidera/pkg/sdk"
)

// Plugin is the plugin that a worker of "sidera serve" starts.
func Plugin() *sdk.Plugin {
	return &sdk.Plugin{
		Name:    "telegram",
		Version: metadata.VersionMajor + "." + metadata.VersionMinor + "." + metadata.VersionPatch,
		Sidera:  "[0.25.0,)",
		Doc:     "Sends the notices of sidera serve to Telegram.",
		Channels: []sdk.Channel{sdk.ChannelOf[settings]{
			Kind: "telegram", Doc: "A chat, a group or a channel of Telegram, through a bot", Send: send,
		}},
	}
}
