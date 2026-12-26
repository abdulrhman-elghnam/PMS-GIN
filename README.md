# Server

The API of the project management system, in Go with PostgreSQL and Redis.

## While you work on it

`go run ./source` reads `.env.development` and answers at http://localhost:8080. It needs PostgreSQL and Redis on this computer.

## In Docker

nginx shows the app and passes everything under `/api/` on to the server. PostgreSQL and Redis run beside it. Only nginx can be reached from outside, at port 80.

Docker 25 or newer must be running, and the folders `client` and `server` must stand next to each other.

1. In `client`: `npm run build`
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

`.env.production` holds passwords, so it is not in git. Copy it there yourself. Without a domain, `CLIENT_ORIGIN` and `SERVER_ORIGIN` are both `http://` and the address of the server.

- Without a domain there is no HTTPS, so passwords travel unprotected. Use it for tests only.
- Google accepts `localhost` and real domains, but no plain addresses such as `http://203.0.113.5`.
- If no emails arrive, the company may block port 465. Try `MAIL_PORT=587`, or empty `MAIL_HOST` to send through Resend.

## With a domain

1. Point the domain to the server with an A record. An AAAA record would not work, because nginx only listens on IPv4.
2. Get a certificate, and give nginx a `server` block for port 443 with it. Port 443 also has to be opened in `docker/services.yaml`.
3. Set `CLIENT_ORIGIN` and `SERVER_ORIGIN` to `https://` and the domain. From then on, signing in only works over HTTPS.
4. Add `https://<domain>/api/v1/auth/google/callback` to the "Authorized redirect URIs" in the Google console.
