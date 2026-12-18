package hikyak

import "encoding/json"

type TrackLinks string

const (
	TrackNone        TrackLinks = "None"
	TrackHTMLAndText TrackLinks = "HtmlAndText"
	TrackHTMLOnly    TrackLinks = "HtmlOnly"
	TrackTextOnly    TrackLinks = "TextOnly"
)

type Header struct {
	Name  string `json:"Name"`
	Value string `json:"Value"`
}

type Attachment struct {
	Name        string  `json:"Name"`
	Content     string  `json:"Content"`
	ContentType string  `json:"ContentType,omitempty"`
	ContentID   *string `json:"ContentID"`
}

type Envelope struct {
	From          string            `json:"From"`
	To            string            `json:"To"`
	Cc            string            `json:"Cc,omitempty"`
	Bcc           string            `json:"Bcc,omitempty"`
	ReplyTo       string            `json:"ReplyTo,omitempty"`
	Tag           string            `json:"Tag,omitempty"`
	Headers       []Header          `json:"Headers,omitempty"`
	TrackOpens    *bool             `json:"TrackOpens,omitempty"`
	TrackLinks    TrackLinks        `json:"TrackLinks,omitempty"`
	Metadata      map[string]string `json:"Metadata,omitempty"`
	Attachments   []Attachment      `json:"Attachments,omitempty"`
	MessageStream string            `json:"MessageStream,omitempty"`
}

type Email struct {
	Envelope
	ScheduledAt string `json:"ScheduledAt,omitempty"`
	Subject     string `json:"Subject,omitempty"`
	HtmlBody    string `json:"HtmlBody,omitempty"`
	TextBody    string `json:"TextBody,omitempty"`
}

type BatchEmail struct {
	Email
	IdempotencyKey string `json:"IdempotencyKey,omitempty"`
}

type TemplateEmail struct {
	Envelope
	ScheduledAt   string         `json:"ScheduledAt,omitempty"`
	TemplateId    int64          `json:"TemplateId,omitempty"`
	TemplateAlias string         `json:"TemplateAlias,omitempty"`
	TemplateModel map[string]any `json:"TemplateModel,omitempty"`
	InlineCss     *bool          `json:"InlineCss,omitempty"`
}

type ReplyEmail struct {
	From     string `json:"From"`
	To       string `json:"To"`
	TextBody string `json:"TextBody,omitempty"`
	HtmlBody string `json:"HtmlBody,omitempty"`
}

type ForwardEmail struct {
	From          string   `json:"From"`
	To            string   `json:"To"`
	TextBody      string   `json:"TextBody,omitempty"`
	AttachmentIDs []string `json:"AttachmentIDs,omitempty"`
}

type SendResult struct {
	ScheduledAt  string `json:"ScheduledAt"`
	To           string `json:"To"`
	SubmittedAt  string `json:"SubmittedAt"`
	MessageID    string `json:"MessageID"`
	RfcMessageID string `json:"RfcMessageID"`
	ErrorCode    int    `json:"ErrorCode"`
	Message      string `json:"Message"`
}

type Address struct {
	Email string `json:"Email"`
	Name  string `json:"Name"`
}

type OutboundMessage struct {
	ScheduledAt           string            `json:"ScheduledAt"`
	MessageID             string            `json:"MessageID"`
	DeliveredRfcMessageID *string           `json:"DeliveredRfcMessageID"`
	MessageStream         string            `json:"MessageStream"`
	To                    []Address         `json:"To"`
	Cc                    []Address         `json:"Cc"`
	Bcc                   []Address         `json:"Bcc"`
	Recipients            []string          `json:"Recipients"`
	ReceivedAt            string            `json:"ReceivedAt"`
	From                  string            `json:"From"`
	Subject               *string           `json:"Subject"`
	Attachments           []*string         `json:"Attachments"`
	Status                string            `json:"Status"`
	Tag                   *string           `json:"Tag"`
	Metadata              map[string]string `json:"Metadata"`
}

type MessageEvent struct {
	Recipient  *string        `json:"Recipient"`
	Type       string         `json:"Type"`
	ReceivedAt string         `json:"ReceivedAt"`
	Details    map[string]any `json:"Details"`
}

type OutboundDetails struct {
	OutboundMessage
	ReplyTo       *string        `json:"ReplyTo"`
	TextBody      *string        `json:"TextBody"`
	HtmlBody      *string        `json:"HtmlBody"`
	Headers       []Header       `json:"Headers"`
	TrackOpens    bool           `json:"TrackOpens"`
	TrackLinks    *TrackLinks    `json:"TrackLinks"`
	MessageEvents []MessageEvent `json:"MessageEvents"`
	DispatchState string         `json:"DispatchState"`
}

type OutboundPage struct {
	TotalCount int               `json:"TotalCount"`
	Messages   []OutboundMessage `json:"Messages"`
}

type InboundAddress struct {
	Email       *string `json:"Email"`
	Name        *string `json:"Name"`
	MailboxHash string  `json:"MailboxHash"`
}

type InboundEnvelope struct {
	MessageID         string           `json:"MessageID"`
	MessageStream     *string          `json:"MessageStream"`
	From              *string          `json:"From"`
	FromName          *string          `json:"FromName"`
	FromFull          *InboundAddress  `json:"FromFull"`
	To                *string          `json:"To"`
	ToFull            []InboundAddress `json:"ToFull"`
	Cc                *string          `json:"Cc"`
	CcFull            []InboundAddress `json:"CcFull"`
	OriginalRecipient string           `json:"OriginalRecipient"`
	MailboxHash       *string          `json:"MailboxHash"`
	Subject           *string          `json:"Subject"`
	Date              *string          `json:"Date"`
	Tag               *string          `json:"Tag"`
	SpamVerdict       *string          `json:"SpamVerdict"`
	VirusVerdict      *string          `json:"VirusVerdict"`
	SpfVerdict        *string          `json:"SpfVerdict"`
	DkimVerdict       *string          `json:"DkimVerdict"`
	ReceivedAt        string           `json:"ReceivedAt"`
	ReceivedAtSource  string           `json:"ReceivedAtSource"`
	ReceiptID         string           `json:"ReceiptID"`
}

type InboundMessage struct {
	InboundEnvelope
	Attachments []*string `json:"Attachments"`
}

type InboundAttachment struct {
	Name          *string `json:"Name"`
	Content       *string `json:"Content"`
	ContentType   string  `json:"ContentType"`
	ContentID     *string `json:"ContentID"`
	ContentLength int64   `json:"ContentLength"`
}

type InboundDetails struct {
	InboundEnvelope
	Bcc               *string              `json:"Bcc"`
	BccFull           []InboundAddress     `json:"BccFull"`
	Attachments       []*InboundAttachment `json:"Attachments"`
	ReplyTo           *string              `json:"ReplyTo"`
	TextBody          *string              `json:"TextBody"`
	HtmlBody          *string              `json:"HtmlBody"`
	StrippedTextReply *string              `json:"StrippedTextReply"`
	Headers           []Header             `json:"Headers"`
	RawEmailUrl       *string              `json:"RawEmailUrl"`
	RawEmailSizeBytes *int64               `json:"RawEmailSizeBytes"`
	RawEmailSHA256    string               `json:"RawEmailSHA256"`
}

type InboundPage struct {
	TotalCount      int              `json:"TotalCount"`
	InboundMessages []InboundMessage `json:"InboundMessages"`
}

// UnmarshalJSON accepts the documented address string and the server's address object.
func (a *Address) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		*a = Address{}
		return json.Unmarshal(data, &a.Email)
	}
	type plain Address
	return json.Unmarshal(data, (*plain)(a))
}

// UnmarshalJSON accepts the documented attachment name and the server's parsed attachment.
func (a *InboundAttachment) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		*a = InboundAttachment{}
		return json.Unmarshal(data, &a.Name)
	}
	type plain InboundAttachment
	return json.Unmarshal(data, (*plain)(a))
}
