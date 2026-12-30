<p align="center"><img src="assets/logo/sidera.svg" width="96" height="96" alt="sidera: a white four-pointed star with an S cut out of it, in a starry sky"></p>

# sidera-telegram-plugin

Sends the notices of `sidera serve`, the server of [sidera](https://github.com/dihedron/sidera), to Telegram: when a voyage fails, waits for an answer or works again, a bot writes to a chat, a group or a channel.

The design is in [.specs/sidera-telegram-plugin.md](.specs/sidera-telegram-plugin.md), and in sidera's repository in [sidera-serve-notices.md](https://github.com/dihedron/sidera/blob/main/.specs/sidera-serve-notices.md).

## Status

Version 0.1.0, a preview, for trying the plugin out and commenting on it. Until 1.0.0, its settings may change between releases. It needs sidera 0.25.0 or later.

New in 0.1.0:

- **The kind of channel `telegram`**, with the token of a bot, the number of a chat and, in a group with topics, of a topic.
- **A message for each notice**: what happened, who asked for the run and when, and the address of the page. No name in it can make a link or call anybody.
- **The sidera-telegram-plugin Manual**, attached to the release as a PDF: setup, operation and architecture and design.

Known limits:

- Telegram can read the messages, which have the names of voyages and people: chats with bots are not encrypted from end to end.
- The bot only sends: nobody can answer a run through it.
- No proxy: the workers have to reach `api.telegram.org` over HTTPS directly.

## Install

Check the release, then install the package on each worker of `sidera serve`; there are an `.rpm` and an `.apk` too:

```bash
repo=https://raw.githubusercontent.com/dihedron/sidera-telegram-plugin/main
curl -fsSLO $repo/packaging/signing-key.asc
gpg --import signing-key.asc
gpg --verify checksums.txt.asc checksums.txt      # "Good signature from sidera-telegram-plugin packaging"
sha256sum --check --ignore-missing checksums.txt
sudo apt install ./sidera-telegram-plugin_0.1.0_linux_amd64.deb
sha256sum /usr/lib/sidera/plugins/telegram/0.1.0/linux_amd64/sidera-telegram    # for the configuration
```

## Use

Make a bot with `@BotFather`, add it to a group, and find the number of the group; the manual says how. Put the token into a file that only the worker reads, and name the plugin and the channel in the configuration of the workers:

```yaml
channels:
  - name: ops-telegram
    kind: telegram
    plugin: telegram 0.1.0
    settings:
      token: file:/etc/sidera/worker/telegram
      chat: -1001234567890
plugins:
  - {name: telegram, version: 0.1.0, sha256: 5f2c...}
```

Restart the workers, and make a rule for `ops-telegram` on the page of a voyage or a project. The button *Send a test* tries it.

The manual says more: errors, limits, the threat model.

## Build

```bash
make          # lint, then build for the current platform into dist/
make test     # tests with coverage and the race detector
make lab      # every kind of notice, to Telegram itself
make help     # every target
```

Building needs Go (the version in `go.mod`), [GoReleaser](https://goreleaser.com) v2 and golangci-lint v2.14.

[RELEASING.md](RELEASING.md) says how a release is made.

## License

AGPL-3.0-only; see [LICENSE](LICENSE). sidera is under the same license, and runs the plugin as a separate program.
