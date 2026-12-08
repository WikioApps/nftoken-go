# Telegram TV sign-in guide

A small Go webhook service for private Telegram chats. The device menu opens official Netflix TV and mobile sign-in pages. Members enter their credentials and TV codes on Netflix.

## Deploy on Deplexo

Select this repository, branch `main`, repository root as the build context, and the root `Dockerfile`. Use a Docker builder with BuildKit and enable a public HTTPS route to container port 8080. Leave the start command empty. Set the following runtime variables in the app dashboard.

| Variable | Value |
| --- | --- |
| WEBHOOK_SECRET | Optional. Automatically generated at startup. Set a stable value for external webhook registration. |
| BOT_TOKEN | Token from BotFather for this bot |
| PUBLIC_URL | Your deployed app's public HTTPS origin (the dashboard URL is for management) |
| PORT | Optional, defaults to 8080. Match the service's internal port. |
| DATA_DIR | Optional, defaults to /app/data in Docker. Mount a volume here to retain approvals. |

The built-in administrator is Telegram user `6986536422`. Start one replica. The volume must be writable by UID 65532. When BOT_TOKEN and PUBLIC_URL are set, startup registers this service as the token's active webhook. Use a dedicated token if another service runs your existing bot. To manage registration externally, omit both variables and register /telegram with the same secret. Check GET /healthz, then send /start from a private chat. The menu starts in members-only mode.

The production build uses the Go standard library, disables module downloads, and caches compiler output on builders that retain BuildKit caches. Image pulls and the first compile still depend on the host.

## Commands

| Command | Action |
| --- | --- |
| /start or /help | Open the device menu |
| /tv | Show the TV sign-in guide |
| /phone or /link | Open device sign-in |
| /approve USER_ID [DAYS] | Grant access (30 days by default) |
| /revoke USER_ID | Remove approval |
| /lock or /unlock | Switch between members-only and public access |
| /status | Show access mode and active approvals |

The last four rows require the administrator account.

## Development

Run `go test ./...` and `go vet ./...`. Run locally with `go run .`, or build with `go build -trimpath -o bot .`. Go 1.22+ is required. For local health checks, omit the webhook registration variables.

| File | Responsibility |
| --- | --- |
| main.go | Configuration, startup, state loading and HTTP routes |
| commands.go | Device menu, formatting and command routing |
| admin.go | Membership commands and access mode |
| store.go | Atomic JSON state writes |
| webhook.go | Authenticate Telegram updates and send formatted replies |
| registration.go | Register the public webhook with Telegram |
| main_test.go | Command access and webhook tests |
