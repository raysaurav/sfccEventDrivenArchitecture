# SFCC Event Receiver POC: Go + Vercel

Receives SFCC webhook JSON, logs the body and **all incoming `x-sf-cc-*` headers**, and returns HTTP 200. No event persistence or replication trigger is implemented.

## Local setup

```bash
export WEBHOOK_TOKEN='a-long-random-secret'
go test ./...
go run .
```

PowerShell: `$env:WEBHOOK_TOKEN='a-long-random-secret'; go run .`

- `GET http://localhost:3000/health`
- `POST http://localhost:3000/api/events`

POST requires `Authorization: Bearer <WEBHOOK_TOKEN>` and `Content-Type: application/json`.

## Postman / curl

```bash
curl -i -X POST 'http://localhost:3000/api/events' \
 -H 'Authorization: Bearer a-long-random-secret' \
 -H 'Content-Type: application/json' \
 -H 'x-sf-cc-event-id: sf.cc.order.placed' \
 -H 'x-sf-cc-example: sample' \
 --data '{"eventType":"sf.cc.order.placed","tenantId":"demo_stg","payload":{"test":true}}'
```

`x-sf-cc-example` is a synthetic test header, **not a documented Salesforce header**. Replace it with headers from a real delivery. Logs contain a JSON `headers` object with lowercase keys and arrays of values, e.g. `{"x-sf-cc-event-id":["sf.cc.order.placed"]}`. Authorization and Cookie are never included in that object.

## Deploy

1. Push these files to `https://github.com/raysaurav/sfccEventDrivenArchitecture`.
2. Import the repository in Vercel, select Go framework preset.
3. Set the `WEBHOOK_TOKEN` environment variable, then deploy.
4. Use `https://<your-vercel-domain>/api/events` as the SFCC webhook destination, provided the connector supports the required Bearer authorization.
5. View Vercel runtime logs and filter `sfcc_event`.

Salesforce reference: https://help.salesforce.com/s/articleView?id=cc.b2c_event_common_headers.htm&type=5

## Security and limitations

- Logs contain the raw body for POC diagnostics. Do not log real order/customer PII in production; redact or disable body logging first.
- The receiver intentionally logs only `x-sf-cc-*` headers, not arbitrary HTTP headers or credentials.
- The Go service does not verify that an authenticated caller is actually Salesforce. Configure the connector's supported authentication and consider additional origin verification for production.
- Vercel logs are not durable storage. Use a database or queue for retention, retries, and deduplication.
- Eventing pilot delivery is best effort.
