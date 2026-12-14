# go-webhooks

A Go client SDK for the [DIMO Vehicle Triggers API](https://www.dimo.org/docs/api-references/vehicle-triggers-api).

Real-time event notifications from vehicles — speed thresholds, charging state, harsh braking, and more — delivered to an HTTPS endpoint you control.

## Install

```sh
go get github.com/DIMO-Network/go-webhooks
```

Requires Go 1.23+.

## Quickstart

### Register a webhook

```go
import (
    "context"
    webhooks "github.com/DIMO-Network/go-webhooks"
)

c := webhooks.NewClient(webhooks.WithDeveloperJWT(jwt))

res, err := c.RegisterWebhook(context.Background(), webhooks.RegisterWebhookRequest{
    Service:           webhooks.ServiceSignals,
    MetricName:        "vss.speed",
    Condition:         "valueNumber > 55",
    CoolDownPeriod:    30,
    TargetURL:         "https://example.com/webhook",
    VerificationToken: "my-verification-token",
})
if err != nil {
    log.Fatal(err)
}
log.Printf("created webhook %s", res.ID)
```

Before registration will succeed, `TargetURL` must respond `200 OK` with the
verification token as the body. Use the `receiver` package for that.

### Change the target URL

Changing `TargetURL` on update goes through the same verification, so pass the
token the new endpoint will return:

```go
_, err := c.UpdateWebhook(ctx, webhookID, webhooks.UpdateWebhookRequest{
    TargetURL:         "https://example.com/new-webhook",
    VerificationToken: "my-verification-token",
})
```

### Receive callbacks

```go
import "github.com/DIMO-Network/go-webhooks/receiver"

h := &receiver.Handler{
    VerificationToken: "my-verification-token",
    OnEvent: func(w http.ResponseWriter, r *http.Request, e *receiver.Event) error {
        sig, err := e.AsSignal()
        if err != nil {
            return err
        }
        log.Printf("%s = %v at %s", sig.Name, sig.ValueNumber, sig.Timestamp)
        return nil
    },
}
http.Handle("/webhook", h)
log.Fatal(http.ListenAndServeTLS(":443", "cert.pem", "key.pem", nil))
```

`Handler` answers the registration handshake automatically (GET or empty-body
POST → echoes the token) and routes real callbacks to `OnEvent`.

### Subscribe vehicles

```go
// Subscribe one vehicle by asset DID:
_, err = c.Subscribe(ctx, webhookID, "did:erc721:137:0xbA5...:42")

// Or subscribe every vehicle shared with your developer license:
_, err = c.SubscribeAll(ctx, webhookID)

// Or a specific list in one call:
_, err = c.SubscribeList(ctx, webhookID, []string{did1, did2, did3})
```

## API coverage

All 12 endpoints of the Vehicle Triggers API are implemented:

| Method | Go call |
|---|---|
| `ListWebhooks` | `GET /v1/webhooks` |
| `RegisterWebhook` | `POST /v1/webhooks` |
| `ListSignals` | `GET /v1/webhooks/signals` |
| `ListVehicleSubscriptions` | `GET /v1/webhooks/vehicles/{assetDID}` |
| `ListWebhookVehicles` | `GET /v1/webhooks/{webhookId}` |
| `UpdateWebhook` | `PUT /v1/webhooks/{webhookId}` |
| `DeleteWebhook` | `DELETE /v1/webhooks/{webhookId}` |
| `Subscribe` | `POST /v1/webhooks/{webhookId}/subscribe/{assetDID}` |
| `SubscribeAll` | `POST /v1/webhooks/{webhookId}/subscribe/all` |
| `SubscribeList` | `POST /v1/webhooks/{webhookId}/subscribe/list` |
| `Unsubscribe` | `DELETE /v1/webhooks/{webhookId}/unsubscribe/{assetDID}` |
| `UnsubscribeAll` | `DELETE /v1/webhooks/{webhookId}/unsubscribe/all` |
| `UnsubscribeList` | `DELETE /v1/webhooks/{webhookId}/unsubscribe/list` |

## Client options

```go
webhooks.NewClient(
    webhooks.WithDeveloperJWT(jwt),
    webhooks.WithBaseURL("https://vehicle-triggers-api.dimo.zone"), // default
    webhooks.WithHTTPClient(&http.Client{Timeout: 10 * time.Second}),
    webhooks.WithUserAgent("my-app/1.0"),
)
```

## Error handling

Non-2xx responses return `*webhooks.APIError` with the status code and raw
body. Convenience helpers:

```go
if webhooks.IsNotFound(err) { ... }
if webhooks.IsUnauthorized(err) { ... }
```

## Examples

Runnable programs in `examples/`:

- `examples/register` — create a webhook
- `examples/subscribe-all` — subscribe every shared vehicle
- `examples/receiver` — HTTP server that handles verification + events
