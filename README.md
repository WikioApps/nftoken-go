# Telegram file checker and TV sign-in guide

A small Go webhook service for private Telegram chats with an on-device checker for single text exports. The device menu opens official Netflix TV and mobile sign-in pages. Members enter their credentials and TV codes on Netflix.

## Check one file

In a private Telegram chat, send `/upload`, tap **Check one .txt file**, and choose one uncompressed Netscape-format text export **in the page**. Use the picker directly on your phone or drop one file on desktop. Selecting another file starts a fresh check.

The browser checks the tab-separated rows, flags, path and expiry locally. It reports row counts and up to five line numbers with format errors. It accepts UTF-8, blank lines, comments, HttpOnly rows, LF and CRLF. A result describes the file layout only. The checker never displays the export's contents, contacts an account provider, or saves the file. ZIPs and multiple selections are rejected.

The bot handles chat attachments by directing the sender to the picker. Attaching a file to a chat uploads it to Telegram. The bot never downloads that attachment. The Telegram menu follows the existing member/public setting. The standalone page at `/check/` serves the same static tool to anyone with its URL. All results stay in the browser.

## Deploy on Deplexo

Select this repository, branch `main`, repository root as the build context, and the root `Dockerfile`. Use a Docker builder with BuildKit and enable a public HTTPS route to container port 8080. Leave the start command empty. Set the following runtime variables in the app dashboard.

| Variable | Value |
| --- | --- |
| WEBHOOK_SECRET | Optional. Automatically generated at startup. Set a stable value for external webhook registration. |
| BOT_TOKEN | Token from BotFather for this bot |
| PUBLIC_URL | Your app's public HTTPS origin, used for the webhook and the checker button |
| PORT | Optional, defaults to 8080. Match the service's internal port. |
| DATA_DIR | Optional, defaults to /app/data in Docker. Mount a volume here to retain approvals. |

The built-in administrator is Telegram user `6986536422`. Start one replica. The volume must be writable by UID 65532. When BOT_TOKEN and PUBLIC_URL are set, startup registers this service as the token's active webhook. Use a dedicated token if another service runs your existing bot. For external webhook registration, omit BOT_TOKEN, set PUBLIC_URL for the checker button, and register /telegram with your configured WEBHOOK_SECRET. Check GET /healthz, then send /start from a private chat. The menu starts in members-only mode.

The production build uses the Go standard library, disables module downloads, and caches compiler output on builders that retain BuildKit caches. Image pulls and the first compile still depend on the host.

## Commands

| Command | Action |
| --- | --- |
| /start or /help | Open the device menu |
| /upload | Open the on-device checker for one .txt export |
| /tv | Show the TV sign-in guide |
| /phone or /link | Open device sign-in |
| /approve USER_ID [DAYS] | Grant access (30 days by default) |
| /revoke USER_ID | Remove approval |
| /lock or /unlock | Switch between members-only and public access |
| /status | Show access mode and active approvals |

The last four rows require the administrator account.

## Development

Run `go test ./...` and `go vet ./...`. Run browser-format unit tests with `node --test tests/*.test.mjs` (Node 20+). The container needs only the Go build and bundled static assets. Run locally with `go run .`, or build with `go build -trimpath -o bot .`. Go 1.22+ is required. For a local check, omit the webhook registration variables and open `http://localhost:8080/check/`.

| File | Responsibility |
| --- | --- |
| main.go | Configuration, startup, state loading and HTTP routes |
| commands.go | Device menu, formatting and command routing |
| admin.go | Membership commands and access mode |
| store.go | Atomic JSON state writes |
| webhook.go | Authenticate Telegram updates and send formatted replies |
| registration.go | Register the public webhook with Telegram |
| main_test.go | Command access and webhook tests |
| checker.go | Serve the embedded, read-only browser checker and its Telegram button |
| web/ | File picker, local format validation and styles |
