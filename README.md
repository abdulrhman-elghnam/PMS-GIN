# Server

The API of the project management system, in Go with PostgreSQL and Redis.

## Settings

The settings hold passwords, so they are not in git. Each file has an example beside it, which explains every line:

| File               | Read by             | Example                    |
| ------------------ | ------------------- | -------------------------- |
| `.env.development` | `go run ./source`   | `.env.development.example` |
| `.env.production`  | `docker compose up` | `.env.production.example`  |

On a new computer, copy the one you need and fill in the empty values. `-n` keeps a file that is already there:

```bash
cp -n .env.development.example .env.development
cp -n .env.production.example .env.production
```

- `openssl rand -hex 32` makes a value for `ACCESS_TOKEN_SECRET`, `ENCRYPTION_KEY` and `POSTGRES_PASSWORD`. Make a new one for each.
- Email and signing in with Google may stay empty in `.env.development`. Codes then show in the terminal. In Docker the server does not start without them.
- For signing in with Google, make a client of the type "Web application" in the [Google console](https://console.cloud.google.com/apis/credentials). Its "Authorized redirect URIs" need the address of the server, not the one of the app: `http://localhost:8080/api/v1/auth/google/callback`, and for Docker `http://localhost/api/v1/auth/google/callback`.

A new setting belongs in the example files too, without its private value.

## While you work on it

This needs Go, and PostgreSQL and Redis running on this computer. `DATABASE_URL` must name a database that exists; it may be empty.

```bash
go run ./source
```

The server creates and updates its tables at every start and answers at http://localhost:8080. All endpoints are described at http://localhost:8080/docs/.

## In Docker

nginx shows the app and passes everything under `/api/` on to the server. PostgreSQL and Redis run beside it. Only nginx can be reached from outside, at port 80.

Docker 25 or newer must be running, and the folders `client` and `server` must stand next to each other.

1. In `client`: `npm install` the first time, then `npm run build`
2. In `server`: `docker compose up -d --build`
3. Open http://localhost

After a change in the app, repeat step 1. After a change in the server or in `.env.production`, repeat step 2. After a change in `docker/nginx`, run `docker compose restart nginx`.

| To                            | Run in `server`                                                       |
| ----------------------------- | --------------------------------------------------------------------- |
| see what is running           | `docker compose ps`                                                   |
| read the log of the server    | `docker compose logs -f server`                                       |
| stop, and keep the data       | `docker compose down`                                                 |
| copy the database into a file | `docker compose exec -T postgres pg_dump -U tasks tasks > backup.sql` |
| delete everything, data too   | `docker compose down -v`                                              |

- Docker has its own, empty database. Accounts made with `go run` are not in it.
- The app in Docker and the one of `npm start` use the same cookie. Open one of them in a private window, or each signs you out of the other.

## On a rented server

`.env.production` is not in git. Copy it there yourself, or make a new one from the example. Without a domain, `CLIENT_ORIGIN` and `SERVER_ORIGIN` are both `http://` and the address of the server.

- Without a domain there is no HTTPS, so passwords travel unprotected. Use it for tests only.
- Google accepts `localhost` and real domains, but no plain addresses such as `http://203.0.113.5`.
- If no emails arrive, the company may block port 465. Try `MAIL_PORT=587`, or empty `MAIL_HOST` to send through Resend.

## With a domain

1. Point the domain to the server with an A record. An AAAA record would not work, because nginx only listens on IPv4.
2. Get a certificate, and give nginx a `server` block for port 443 with it. Port 443 also has to be opened in `docker/services.yaml`.
3. Set `CLIENT_ORIGIN` and `SERVER_ORIGIN` to `https://` and the domain. From then on, signing in only works over HTTPS.
4. Add `https://<domain>/api/v1/auth/google/callback` to the "Authorized redirect URIs" in the Google console.
