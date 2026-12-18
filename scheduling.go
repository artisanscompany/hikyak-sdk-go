package hikyak

import "context"

type ScheduledMessage struct {
	MessageID   string `json:"MessageID"`
	ScheduledAt string `json:"ScheduledAt"`
}

type ScheduleInput struct {
	ScheduledAt string `json:"ScheduledAt"`
}

var (
	cancelScheduledMessageOperation = operation{"POST", "/messages/outbound/{messageid}/cancel"}
	rescheduleMessageOperation      = operation{"PATCH", "/messages/outbound/{messageid}/schedule"}
)

func (c *Client) CancelScheduledMessage(ctx context.Context, messageID string) error {
	return requestEmpty(ctx, c, cancelScheduledMessageOperation, nil, requestOptions{ids: []string{messageID}})
}

func (c *Client) RescheduleMessage(ctx context.Context, messageID string, input ScheduleInput) (ScheduledMessage, error) {
	return requestJSON[ScheduledMessage](ctx, c, rescheduleMessageOperation, input, requestOptions{ids: []string{messageID}})
}
