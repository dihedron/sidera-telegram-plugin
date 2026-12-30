# sidera-telegram-plugin

- **Status:** Implemented, for 0.1.0
- **Builds on:** sidera's `.specs/sidera-serve-notices.md` §4 (plugins that bring channels) and its threat model; sidera 0.25.0
- **Why:** anybody can make a bot in a minute, so this plugin also tries the interface against a real service, which Microsoft Teams does not allow without a tenant

What this repository adds to sidera's spec:

1. **The way in.** The method `sendMessage` of the Bot API at `https://api.telegram.org`. The plugin only sends: it reads no message, and nobody can answer a run through it.
2. **The settings.** `token`, a secret; `chat`, a number; `topic`, a number, for groups with topics. The name of a public channel is not taken, as notices do not belong into one.
3. **The message.** The event as a title in bold, the text of the notice as a block of code, the address of the page. Telegram makes links of addresses and tells people whose name follows an `@` in any text, whatever its format, except in code. So whatever people named is there. Formats are given as entities and not as markup, so nothing has to be escaped.
4. **No preview of the page**, as Telegram would open its address for one. No sound for `recovered`, `drift` and `succeeded`.
5. **At most** 2500 units of text, so that a message stays below the 4096 of Telegram; sidera's are much shorter.
6. **The answer.** 200 with `ok` is a success; 401, 403 and 404 are `permission`; 400 with "not found" is `not_found`; 429 and 5xx `unavailable`; the rest `invalid_argument`. A group that became a supergroup has another number, which the error gives. The description of Telegram is in the error, without control characters.
7. **The token** is a part of the address. No error has it: the error of Go's HTTP client has the address in front, and only its cause is kept. What does not look like a token is refused before it becomes a part of an address.
8. **No redirects**, and no try after the first: sidera tries again for a day.
9. **Tests.** Through `sdktest.Channel` and `sdktest.ChannelFails`, against a server in the test; `make lab` sends to Telegram itself.
