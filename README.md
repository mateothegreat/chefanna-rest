# ChefAnna REST API

Content API for ChefAnna.co: recipes, academy courses and lessons, and blog posts.

## Requirements

- Go 1.26
- Docker
- curl, jq

## Quick Start

1. Ensure a PostgreSQL database is running and accessible at the connection string in `.env.local.yaml`.
2. Generate keys: `go run ./rest/cmd/keygen`
3. Copy `.env.local.base.yaml.example` to `.env.local.base.yaml` and `.env.local.yaml.example` to `.env.local.yaml`. Set the `database.uri` and the `sessions.privateKey`/`sessions.publicKey`.
4. Start the server: `cd rest && make run`
5. Use the CLI to create an admin user: `cd rest && go run ./cmd users add --email admin@chefanna.co --password secret --role admin`

## Configuration

Read from `.env.local.base.yaml` and `.env.local.yaml`:

- `port`: HTTP port
- `environment.name`: e.g. local
- `database.uri`: PostgreSQL connection string
- `sessions.privateKey` / `sessions.publicKey`: Ed25519 PASETO keys
- `session.duration`: Session token validity in hours
- `cors.allowedOrigins`: Comma-separated list of allowed origins

## Roles and Permissions

- **admin** (Super Role): `users.manage`, `recipes.*`, `courses.*`, `posts.*`
- **editor**: `recipes.*`, `courses.*`, `posts.*`
- **author**: `posts.create`, `posts.update`

## Development commands

In `rest/`:

- `make run`: Run the server
- `make start`: Watch and restart the server
- `make test`: Run tests
- `make cli`: Build the CLI
- `make keys`: Generate a PASETO key pair
- `make swagger`: Generate OpenAPI docs

Run verification with `../scripts/verify.sh`.
