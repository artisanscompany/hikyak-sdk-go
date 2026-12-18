package hikyak

import "context"

type WebhookEventPage struct {
	TotalCount int            `json:"TotalCount"`
	Offset     int            `json:"Offset"`
	Events     []WebhookEvent `json:"Events"`
}

type WebhookEvent struct {
	WebhookID        string  `json:"WebhookID"`
	EventID          string  `json:"EventID"`
	EventType        string  `json:"EventType"`
	OccurredAt       string  `json:"OccurredAt"`
	MessageID        *string `json:"MessageID"`
	DeliveryID       string  `json:"DeliveryID"`
	Status           string  `json:"Status"`
	Attempts         int     `json:"Attempts"`
	LastResponseCode *int    `json:"LastResponseCode"`
	NextRetryAt      *string `json:"NextRetryAt"`
	LeaseUntil       *string `json:"LeaseUntil"`
}

type WebhookAttemptPage struct {
	WebhookID          string           `json:"WebhookID"`
	DeliveryID         string           `json:"DeliveryID"`
	PreparationFailure string           `json:"PreparationFailure"`
	MessageEventID     *string          `json:"MessageEventID"`
	InboundMessageID   *string          `json:"InboundMessageID"`
	NextRetryAt        *string          `json:"NextRetryAt"`
	LeaseUntil         *string          `json:"LeaseUntil"`
	TotalCount         int              `json:"TotalCount"`
	Offset             int              `json:"Offset"`
	Attempts           []WebhookAttempt `json:"Attempts"`
}

type WebhookAttempt struct {
	ID           string  `json:"ID"`
	Sequence     int     `json:"Sequence"`
	AttemptedAt  string  `json:"AttemptedAt"`
	SucceededAt  *string `json:"SucceededAt"`
	ResponseCode *int    `json:"ResponseCode"`
}

var (
	listWebhookEventsOperation   = operation{"GET", "/webhooks/{id}/events"}
	getWebhookEventOperation     = operation{"GET", "/webhooks/{id}/events/{eventid}"}
	listWebhookAttemptsOperation = operation{"GET", "/webhooks/{id}/deliveries/{deliveryid}/attempts"}
)

func (c *Client) ListWebhookEvents(ctx context.Context, webhookID string, offset int) (WebhookEventPage, error) {
	return requestJSON[WebhookEventPage](ctx, c, listWebhookEventsOperation, nil, requestOptions{ids: []string{webhookID}, query: offsetQuery(offset)})
}

func (c *Client) GetWebhookEvent(ctx context.Context, webhookID string, eventID string) (WebhookEvent, error) {
	return requestJSON[WebhookEvent](ctx, c, getWebhookEventOperation, nil, requestOptions{ids: []string{webhookID, eventID}})
}

func (c *Client) ListWebhookAttempts(ctx context.Context, webhookID string, deliveryID string, offset int) (WebhookAttemptPage, error) {
	return requestJSON[WebhookAttemptPage](ctx, c, listWebhookAttemptsOperation, nil, requestOptions{ids: []string{webhookID, deliveryID}, query: offsetQuery(offset)})
}
