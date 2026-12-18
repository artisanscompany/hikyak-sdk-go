package hikyak

import (
	"context"
	"net/url"
	"strconv"
)

func (c *Client) Send(ctx context.Context, email Email, idempotencyKey string) (SendResult, error) {
	return requestJSON[SendResult](ctx, c, sendOperation, email, requestOptions{key: idempotencyKey})
}

func (c *Client) SendBatch(ctx context.Context, emails []BatchEmail) ([]SendResult, error) {
	if emails == nil {
		emails = []BatchEmail{}
	}
	return requestJSON[[]SendResult](ctx, c, batchOperation, emails, requestOptions{})
}

func (c *Client) SendWithTemplate(ctx context.Context, email TemplateEmail, idempotencyKey string) (SendResult, error) {
	return requestJSON[SendResult](ctx, c, templateOperation, email, requestOptions{key: idempotencyKey})
}

type MessageFilters struct {
	Count         int
	Offset        int
	Recipient     string
	FromEmail     string
	Tag           string
	FromDate      string
	ToDate        string
	MessageStream string
}

type OutboundFilters struct {
	MessageFilters
	Status string
}

func (filters MessageFilters) query() url.Values {
	query := make(url.Values)
	for name, value := range map[string]string{
		"recipient": filters.Recipient, "fromemail": filters.FromEmail, "tag": filters.Tag,
		"fromdate": filters.FromDate, "todate": filters.ToDate, "messagestream": filters.MessageStream,
	} {
		if value != "" {
			query.Set(name, value)
		}
	}
	if filters.Count != 0 {
		query.Set("count", strconv.Itoa(filters.Count))
	}
	if filters.Offset != 0 {
		query.Set("offset", strconv.Itoa(filters.Offset))
	}
	return query
}

func (c *Client) SearchOutbound(ctx context.Context, filters OutboundFilters) (OutboundPage, error) {
	query := filters.query()
	if filters.Status != "" {
		query.Set("status", filters.Status)
	}
	return requestJSON[OutboundPage](ctx, c, outboundOperation, nil, requestOptions{query: query})
}

func (c *Client) GetOutbound(ctx context.Context, messageID string) (OutboundDetails, error) {
	return requestJSON[OutboundDetails](ctx, c, outboundDetailsOperation, nil, requestOptions{ids: []string{messageID}})
}

type Receipt struct {
	MessageID string `json:"MessageID"`
}

func (c *Client) GetReceipt(ctx context.Context, idempotencyKey string) (Receipt, error) {
	return requestJSON[Receipt](ctx, c, receiptOperation, nil, requestOptions{key: idempotencyKey})
}

func (c *Client) ListInbound(ctx context.Context, filters MessageFilters) (InboundPage, error) {
	return requestJSON[InboundPage](ctx, c, inboundOperation, nil, requestOptions{query: filters.query()})
}

func (c *Client) GetInbound(ctx context.Context, messageID string) (InboundDetails, error) {
	return requestJSON[InboundDetails](ctx, c, inboundDetailsOperation, nil, requestOptions{ids: []string{messageID}})
}

func (c *Client) DownloadRaw(ctx context.Context, messageID string) ([]byte, error) {
	return c.request(ctx, rawOperation, nil, requestOptions{ids: []string{messageID}, accept: "message/rfc822"})
}

func (c *Client) Reply(ctx context.Context, messageID string, email ReplyEmail, idempotencyKey string) (SendResult, error) {
	return requestJSON[SendResult](ctx, c, replyOperation, email, requestOptions{ids: []string{messageID}, key: idempotencyKey})
}

func (c *Client) Forward(ctx context.Context, messageID string, email ForwardEmail, idempotencyKey string) (SendResult, error) {
	return requestJSON[SendResult](ctx, c, forwardOperation, email, requestOptions{ids: []string{messageID}, key: idempotencyKey})
}
