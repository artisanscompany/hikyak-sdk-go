# Hikyak Go client

The Hikyak client uses the Go standard library.

## Install

Use Go 1.27.5 or later. Run this command from your application's module.

```sh
go get github.com/artisanscompany/hikyak-sdk-go@v0.1.0
```

The client defaults to `https://api.hikyak.com` and a 15-second timeout for the whole operation. Set `BaseURL`, `Timeout` or `HTTPClient` in `Config` to override those defaults. Set `ServerToken`, `AccountToken` or both. Each request sends only the token for that operation. Use a full server token for message lookup, recovery, reply and forward. A sending-only key works for single, batch and template sends. Set `HIKYAK_SERVER_TOKEN` in your application's environment.

## Quickstart

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/artisanscompany/hikyak-sdk-go"
)

func main() {
    client, err := hikyak.New(hikyak.Config{ServerToken: os.Getenv("HIKYAK_SERVER_TOKEN")})
    if err != nil {
        log.Fatal(err)
    }
    result, err := client.Send(context.Background(), hikyak.Email{
        Envelope: hikyak.Envelope{From: "ada@yourdomain.com", To: "friend@example.com"},
        Subject: "Hello from Hikyak",
        TextBody: "It works!",
    }, "example-send-001")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(result.MessageID)
}
```

Generate a fresh idempotency key for each new message. Use `GetReceipt` with a full server token to look up the accepted message ID by that key after a lost send response. Use `GetOutbound` to read the delivery timeline by message ID. Use `SendWithTemplate` with `TemplateId` or `TemplateAlias` and a `TemplateModel` for saved templates.

## Send a batch

```go
results, err := client.SendBatch(ctx, []hikyak.BatchEmail{
    {
        Email: hikyak.Email{
            Envelope: hikyak.Envelope{From: "ada@yourdomain.com", To: "friend@example.com"},
            Subject: "Hello",
            TextBody: "It works!",
        },
        IdempotencyKey: "example-batch-001",
    },
    {
        Email: hikyak.Email{
            Envelope: hikyak.Envelope{From: "ada@yourdomain.com", To: "another@example.com"},
            Subject: "Hello",
            TextBody: "It works!",
        },
        IdempotencyKey: "example-batch-002",
    },
})
if err != nil {
    return err
}
for i, result := range results {
    if result.ErrorCode != 0 {
        fmt.Printf("Item %d failed with code %d\n", i, result.ErrorCode)
        continue
    }
    fmt.Println(result.MessageID)
}
```

Batch results follow input order. Check every result's `ErrorCode`.

## Schedule a send

```go
scheduledAt := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
result, err := client.Send(ctx, hikyak.Email{
    Envelope: hikyak.Envelope{From: "ada@yourdomain.com", To: "friend@example.com"},
    TextBody: "See you later",
    ScheduledAt: scheduledAt,
}, "example-scheduled-001")
if err != nil {
    return err
}
_, err = client.RescheduleMessage(ctx, result.MessageID, hikyak.ScheduleInput{
    ScheduledAt: time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339),
})
return err
```

Set `ScheduledAt` on `TemplateEmail` or on the embedded `Email` in each batch item. Schedule transactional mail between one minute and 30 days ahead. Use a full server token to reschedule or call `CancelScheduledMessage` before dispatch. Cancellation still counts toward quota and usage.

## Issue an account key

```go
account, err := hikyak.New(hikyak.Config{AccountToken: os.Getenv("HIKYAK_ACCOUNT_TOKEN")})
if err != nil {
    return err
}
issued, err := account.CreateSendingKey(ctx, serverID, hikyak.SendingKeyInput{
    Name: "Notifications",
    SenderDomain: "yourdomain.com",
})
if err != nil {
    return err
}
return saveSecret(issued.Token)
```

The sending key’s `Token` and a full server token in `CreateServerToken`’s `ApiTokens` are each shown once. Save them in your secret store. Use `ListSendingKeys` to see key metadata and `RevokeSendingKey` with the key ID to remove access. `VerifyDomainDKIM` refreshes both DKIM and return-path state. `GetDomainDeliverability` reads the latest saved check and returns a nil `CheckedAt` before a check exists. Run deliverability checks from the domain page in the dashboard. [Hikyak API reference](https://app.hikyak.com/docs)

## Create a contact and record consent

```go
contact, err := account.CreateContact(ctx, hikyak.ContactInput{
    Email: "friend@example.com",
    FirstName: "Jo",
})
if err != nil {
    return err
}
return account.ChangeContactConsent(ctx, contact.ID, hikyak.ConsentInput{
    TopicID: &topicID,
    Action: "subscribe",
    Evidence: "Contact opted in on the newsletter signup form",
})
```

Record a subscription only after the contact gives consent. `RecordContactEvent` requires an idempotency key. Reuse the same key when resubmitting the same event after an uncertain response.

## Create and schedule a broadcast

```go
draft, err := account.CreateBroadcast(ctx, hikyak.BroadcastInput{
    Name: "Monthly news", ServerID: serverID, MessageStream: "broadcasts",
    TopicID: topicID, SegmentID: segmentID,
    From: "ada@yourdomain.com", Subject: "Monthly news",
    HtmlBody: `<p>News for this month</p><a href="{{ preferences_url }}">Preferences</a>`,
})
if err != nil {
    return err
}
_, err = account.ScheduleBroadcast(ctx, draft.ID, hikyak.ScheduleInput{
    ScheduledAt: time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339),
})
return err
```

Use `TestBroadcast` with a signed owner or admin session for the same account. Use `GetBroadcastResults` to read recipient outcomes and pass `NextCursor` to continue with the same filters.

## Recover inbound mail

```go
page, err := client.ListInbound(ctx, hikyak.MessageFilters{Count: 50, Offset: offset})
if err != nil {
    return err
}
for _, message := range page.InboundMessages {
    details, err := client.GetInbound(ctx, message.MessageID)
    if err != nil {
        return err
    }
    original, err := client.DownloadRaw(ctx, message.MessageID)
    if err != nil {
        return err
    }
    // Check the original size and SHA-256 against details when supplied.
    // Save the bytes using the destination and message ID for deduplication.
    store(details, original)
}
```

Advance the offset by the number of returned rows and start at zero on the next scan. `Reply` and `Forward` require their own idempotency keys. For selected forward files, use the inbound attachments endpoint to get their IDs. [Hikyak API reference](https://app.hikyak.com/docs)

## Verify a webhook

The same helper verifies outbound events and inbound callbacks. Read the request into a size-bounded byte slice before parsing.

```go
if !hikyak.VerifyWebhook(os.Getenv("HIKYAK_WEBHOOK_SECRET"), request.Header, rawBody, hikyak.WebhookOptions{}) {
    http.Error(w, "Invalid signature", http.StatusUnauthorized)
    return
}
```

The default timestamp tolerance is five minutes in either direction. Handle duplicate callback deliveries in your application.

## Handle errors and retries

```go
var apiErr *hikyak.APIError
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.Status, apiErr.ErrorCode, apiErr.RequestID, apiErr.RetryAfter)
}
```

`APIError.Message` holds the API's message. `RetryAfter` holds the header as received.

The client never retries writes. A lost response can hide an accepted message. After a receipt lookup misses, review the outcome before deciding whether to resend. GET requests retry up to twice after network errors, HTTP 429 or HTTP 5xx. The delay starts at 100 milliseconds and doubles, unless a valid `Retry-After` supplies a delay. Delays above two seconds or beyond the remaining timeout end the request with the current error. Redirects are disabled.

## Versioning

Releases use Go module tags such as `v0.1.0`. Pin a tag in your application's `go.mod`.

## Development

Run `go vet ./...` and `go test ./...` from the module root.
