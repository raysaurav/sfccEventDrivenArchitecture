# SFCC Event Receiver POC (Go + Vercel)

This app receives SFCC eventing webhook POSTs and writes event JSON to runtime logs. It does not initiate replication and does not persist events.

## Local

```bash
export WEBHOOK_TOKEN='replace-with-long-random-secret'
go test ./...
go run .
```

Windows PowerShell: `$env:WEBHOOK_TOKEN='replace-with-long-random-secret'; go run .`

Health: `GET http://localhost:3000/health`.

POST: `http://localhost:3000/api/events` with `Content-Type: application/json` and `Authorization: Bearer <WEBHOOK_TOKEN>`.

## Vercel

Import the GitHub repository, select Go framework preset, set `WEBHOOK_TOKEN` as an environment variable, deploy, then use `https://<project-domain>/api/events` in SFCC Business Manager webhook connector. Configure the connector's Authorization header to match the receiver. If the SFCC connector cannot send a Bearer header, adapt authentication to the supported mechanism before registering the URL.

View logs in Vercel Project > Logs and filter for `sfcc_event`.

## Caveats

- Vercel runtime logs are not durable event storage; use a database/queue for reliable audit and processing.
- The receiver intentionally logs raw payloads for this POC only; redact personal data before using with shopper events.
- SFCC eventing pilot delivery is best effort; do not assume exactly-once or automatic retries.
- Check Salesforce's granular replication event reference for the event IDs enabled in your tenant.
