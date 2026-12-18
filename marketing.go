package hikyak

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

type ContactPage struct {
	Contacts   []ContactSummary `json:"Contacts"`
	NextCursor *string          `json:"NextCursor"`
}

type ContactSummary struct {
	ID        string `json:"ID"`
	CreatedAt string `json:"CreatedAt"`
	UpdatedAt string `json:"UpdatedAt"`
	Email     string `json:"Email"`
	FirstName string `json:"FirstName"`
	LastName  string `json:"LastName"`
}

type Contact struct {
	ContactSummary
	Source     string                   `json:"Source"`
	Suppressed bool                     `json:"Suppressed"`
	Properties map[string]PropertyValue `json:"Properties"`
}

// PropertyValue holds a string, number or boolean. Date values use YYYY-MM-DD strings.
type PropertyValue = any

type ContactInput struct {
	Email      string                   `json:"Email"`
	FirstName  string                   `json:"FirstName,omitempty"`
	LastName   string                   `json:"LastName,omitempty"`
	Properties map[string]PropertyValue `json:"Properties,omitempty"`
}

type ContactPropertyPage struct {
	Definitions []ContactProperty `json:"Definitions"`
}

type ContactProperty struct {
	Key       string              `json:"Key"`
	Type      ContactPropertyType `json:"Type"`
	UpdatedAt string              `json:"UpdatedAt"`
	Fallback  PropertyValue       `json:"Fallback"`
}

type ContactPropertyType string

const (
	PropertyString  ContactPropertyType = "string"
	PropertyNumber  ContactPropertyType = "number"
	PropertyBoolean ContactPropertyType = "boolean"
	PropertyDate    ContactPropertyType = "date"
)

type ContactPropertyCreate struct {
	Key      string              `json:"Key"`
	Type     ContactPropertyType `json:"Type"`
	Fallback PropertyValue       `json:"Fallback,omitempty"`
}

type ContactPropertyInput struct {
	Type     ContactPropertyType `json:"Type"`
	Fallback PropertyValue       `json:"Fallback,omitempty"`
}

type TopicList struct {
	Topics []Topic `json:"Topics"`
}

type Topic struct {
	ID          string        `json:"ID"`
	Name        string        `json:"Name"`
	Description string        `json:"Description"`
	Default     ConsentChoice `json:"Default"`
	Visibility  string        `json:"Visibility"`
	UpdatedAt   string        `json:"UpdatedAt"`
}

type ConsentChoice string

const (
	OptedIn  ConsentChoice = "opted_in"
	OptedOut ConsentChoice = "opted_out"
)

type TopicCreate struct {
	Name        string        `json:"Name"`
	Description string        `json:"Description,omitempty"`
	Default     ConsentChoice `json:"Default"`
	Visibility  string        `json:"Visibility"`
}

type TopicInput struct {
	Name        string `json:"Name"`
	Description string `json:"Description,omitempty"`
	Visibility  string `json:"Visibility"`
}

type ContactPreferences struct {
	ContactID    string            `json:"ContactID"`
	GlobalOptOut bool              `json:"GlobalOptOut"`
	Suppressed   bool              `json:"Suppressed"`
	Topics       []TopicPreference `json:"Topics"`
	History      []ConsentEvent    `json:"History"`
	NextBefore   *string           `json:"NextBefore"`
}

type TopicPreference struct {
	ID          string        `json:"ID"`
	Name        string        `json:"Name"`
	Description string        `json:"Description"`
	State       ConsentChoice `json:"State"`
	Source      string        `json:"Source"`
}

type ConsentEvent struct {
	ID         string  `json:"ID"`
	TopicID    *string `json:"TopicID"`
	TopicName  *string `json:"TopicName"`
	Action     string  `json:"Action"`
	Source     string  `json:"Source"`
	Evidence   string  `json:"Evidence"`
	ActorID    *string `json:"ActorID"`
	OccurredAt string  `json:"OccurredAt"`
}

type ConsentInput struct {
	TopicID  *string `json:"TopicID,omitempty"`
	Action   string  `json:"Action"`
	Evidence string  `json:"Evidence,omitempty"`
}

type SegmentList struct {
	Segments []Segment `json:"Segments"`
}

type Segment struct {
	ID                string            `json:"ID"`
	Name              string            `json:"Name"`
	Description       string            `json:"Description"`
	UpdatedAt         string            `json:"UpdatedAt"`
	Definition        SegmentDefinition `json:"Definition"`
	InvalidConditions []SegmentIssue    `json:"InvalidConditions"`
}

type SegmentDefinition struct {
	Version    int                `json:"Version"`
	Match      string             `json:"Match"`
	Conditions []SegmentCondition `json:"Conditions"`
}

type SegmentCondition struct {
	Kind      string              `json:"Kind"`
	Operator  string              `json:"Operator"`
	Key       string              `json:"Key,omitempty"`
	Type      ContactPropertyType `json:"Type,omitempty"`
	TopicID   string              `json:"TopicID,omitempty"`
	EventName string              `json:"EventName,omitempty"`
	Value     PropertyValue       `json:"Value,omitempty"`
}

type SegmentIssue struct {
	Index   int    `json:"Index"`
	Message string `json:"Message"`
}

type SegmentSaved struct {
	Segment
	Evaluation SegmentEvaluation `json:"Evaluation"`
}

type SegmentEvaluation struct {
	Matching   int            `json:"Matching"`
	Eligible   *int           `json:"Eligible"`
	Exclusions map[string]int `json:"Exclusions"`
}

type SegmentInput struct {
	Name        string            `json:"Name"`
	Description string            `json:"Description,omitempty"`
	Definition  SegmentDefinition `json:"Definition"`
	TopicID     string            `json:"TopicID,omitempty"`
}

type SegmentPreview struct {
	SegmentEvaluation
	Contacts []SegmentPreviewContact `json:"Contacts"`
}

type SegmentPreviewContact struct {
	ContactSummary
	Exclusion string `json:"Exclusion"`
}

type SegmentDraft struct {
	Definition SegmentDefinition `json:"Definition"`
	TopicID    string            `json:"TopicID,omitempty"`
}

type ContactEvent struct {
	ID            string                   `json:"ID"`
	Name          string                   `json:"Name"`
	ContactID     string                   `json:"ContactID"`
	SchemaVersion int                      `json:"SchemaVersion"`
	Payload       map[string]PropertyValue `json:"Payload"`
	OccurredAt    string                   `json:"OccurredAt"`
}

type ContactEventInput struct {
	Name          string                   `json:"Name"`
	ContactID     string                   `json:"ContactID,omitempty"`
	Email         string                   `json:"Email,omitempty"`
	CreateContact bool                     `json:"CreateContact,omitempty"`
	Payload       map[string]PropertyValue `json:"Payload,omitempty"`
	OccurredAt    string                   `json:"OccurredAt,omitempty"`
}

type Broadcast struct {
	BroadcastSummary
	Totals BroadcastTotals `json:"Totals"`
}

type BroadcastSummary struct {
	BroadcastInput
	ID            string  `json:"ID"`
	State         string  `json:"State"`
	UpdatedAt     string  `json:"UpdatedAt"`
	ScheduledAt   *string `json:"ScheduledAt"`
	StartedAt     *string `json:"StartedAt"`
	FinishedAt    *string `json:"FinishedAt"`
	StoppedAt     *string `json:"StoppedAt"`
	FailedAt      *string `json:"FailedAt"`
	FailureReason *string `json:"FailureReason"`
}

type BroadcastInput struct {
	Name          string `json:"Name"`
	ServerID      int64  `json:"ServerID"`
	MessageStream string `json:"MessageStream"`
	TopicID       string `json:"TopicID"`
	SegmentID     string `json:"SegmentID,omitempty"`
	From          string `json:"From"`
	ReplyTo       string `json:"ReplyTo,omitempty"`
	Subject       string `json:"Subject"`
	HtmlBody      string `json:"HtmlBody,omitempty"`
	TextBody      string `json:"TextBody,omitempty"`
}

type BroadcastTotals struct {
	Pending    int            `json:"Pending"`
	Accepted   int            `json:"Accepted"`
	Skipped    int            `json:"Skipped"`
	Failed     int            `json:"Failed"`
	Exclusions map[string]int `json:"Exclusions"`
}

type BroadcastTestResult struct {
	MessageID string `json:"MessageID"`
}

type BroadcastResults struct {
	Totals       BroadcastResultTotals      `json:"Totals"`
	Rates        BroadcastResultRates       `json:"Rates"`
	ClickedLinks []BroadcastClickedLink     `json:"ClickedLinks"`
	Recipients   []BroadcastRecipientResult `json:"Recipients"`
	NextCursor   *string                    `json:"NextCursor"`
}

type BroadcastResultTotals struct {
	Accepted     int `json:"Accepted"`
	Delivered    int `json:"Delivered"`
	Bounced      int `json:"Bounced"`
	Complaints   int `json:"Complaints"`
	UniqueOpens  int `json:"UniqueOpens"`
	UniqueClicks int `json:"UniqueClicks"`
	Unsubscribes int `json:"Unsubscribes"`
}

type BroadcastResultRates struct {
	BounceRate      float64 `json:"BounceRate"`
	ComplaintRate   float64 `json:"ComplaintRate"`
	OpenRate        float64 `json:"OpenRate"`
	ClickRate       float64 `json:"ClickRate"`
	UnsubscribeRate float64 `json:"UnsubscribeRate"`
}

type BroadcastClickedLink struct {
	URL          string `json:"URL"`
	UniqueClicks int    `json:"UniqueClicks"`
}

type BroadcastRecipientResult struct {
	BroadcastRecipient
	Delivered    bool    `json:"Delivered"`
	SoftBounced  bool    `json:"SoftBounced"`
	HardBounced  bool    `json:"HardBounced"`
	Complained   bool    `json:"Complained"`
	Unsubscribed bool    `json:"Unsubscribed"`
	FirstOpenAt  *string `json:"FirstOpenAt"`
	FirstClickAt *string `json:"FirstClickAt"`
}

type BroadcastRecipient struct {
	ID        string  `json:"ID"`
	ContactID string  `json:"ContactID"`
	Email     string  `json:"Email"`
	Outcome   string  `json:"Outcome"`
	Reason    *string `json:"Reason"`
	MessageID *string `json:"MessageID"`
}

type ContactFilters struct {
	Count  int
	Cursor string
	Search string
}

func marketingPage(count int, cursor string) url.Values {
	query := optionalQuery("Cursor", cursor)
	if count != 0 {
		query.Set("Count", strconv.Itoa(count))
	}
	return query
}

func (f ContactFilters) query() url.Values {
	query := marketingPage(f.Count, f.Cursor)
	if f.Search != "" {
		query.Set("Search", f.Search)
	}
	return query
}

type BroadcastResultFilters struct {
	Count   int
	Cursor  string
	Outcome string
}

func (f BroadcastResultFilters) query() url.Values {
	query := marketingPage(f.Count, f.Cursor)
	if f.Outcome != "" {
		query.Set("Outcome", f.Outcome)
	}
	return query
}

var (
	listContactsOperation             = operation{"GET", "/contacts"}
	getContactOperation               = operation{"GET", "/contacts/{contactID}"}
	getContactByEmailOperation        = operation{"GET", "/contacts/by-email"}
	createContactOperation            = operation{"POST", "/contacts"}
	replaceContactOperation           = operation{"PUT", "/contacts/{contactID}"}
	deleteContactOperation            = operation{"DELETE", "/contacts/{contactID}"}
	listContactPropertiesOperation    = operation{"GET", "/contact-properties"}
	getContactPropertyOperation       = operation{"GET", "/contact-properties/{propertyKey}"}
	createContactPropertyOperation    = operation{"POST", "/contact-properties"}
	replaceContactPropertyOperation   = operation{"PUT", "/contact-properties/{propertyKey}"}
	deleteContactPropertyOperation    = operation{"DELETE", "/contact-properties/{propertyKey}"}
	listTopicsOperation               = operation{"GET", "/topics"}
	createTopicOperation              = operation{"POST", "/topics"}
	updateTopicOperation              = operation{"PUT", "/topics/{topicID}"}
	archiveTopicOperation             = operation{"DELETE", "/topics/{topicID}"}
	getContactPreferencesOperation    = operation{"GET", "/contacts/{contactID}/preferences"}
	changeContactConsentOperation     = operation{"POST", "/contacts/{contactID}/preferences"}
	listSegmentsOperation             = operation{"GET", "/segments"}
	getSegmentOperation               = operation{"GET", "/segments/{segmentID}"}
	createSegmentOperation            = operation{"POST", "/segments"}
	updateSegmentOperation            = operation{"PUT", "/segments/{segmentID}"}
	deleteSegmentOperation            = operation{"DELETE", "/segments/{segmentID}"}
	countSegmentOperation             = operation{"GET", "/segments/{segmentID}/count"}
	previewSegmentOperation           = operation{"GET", "/segments/{segmentID}/preview"}
	previewSegmentDefinitionOperation = operation{"POST", "/segments/preview"}
	recordContactEventOperation       = operation{"POST", "/events"}
	createBroadcastOperation          = operation{"POST", "/broadcasts"}
	testBroadcastOperation            = operation{"POST", "/broadcasts/{broadcastID}/test"}
	scheduleBroadcastOperation        = operation{"POST", "/broadcasts/{broadcastID}/schedule"}
	sendBroadcastOperation            = operation{"POST", "/broadcasts/{broadcastID}/send"}
	stopBroadcastOperation            = operation{"POST", "/broadcasts/{broadcastID}/stop"}
	getBroadcastResultsOperation      = operation{"GET", "/broadcasts/{broadcastID}/results"}
)

func (c *Client) ListContacts(ctx context.Context, filters ContactFilters) (ContactPage, error) {
	return requestJSON[ContactPage](ctx, c, listContactsOperation, nil, requestOptions{account: true, query: filters.query()})
}

func (c *Client) GetContact(ctx context.Context, contactID string) (Contact, error) {
	return requestJSON[Contact](ctx, c, getContactOperation, nil, requestOptions{account: true, ids: []string{contactID}})
}

func (c *Client) GetContactByEmail(ctx context.Context, email string) (Contact, error) {
	return requestJSON[Contact](ctx, c, getContactByEmailOperation, nil, requestOptions{account: true, query: url.Values{"Email": {email}}})
}

func (c *Client) CreateContact(ctx context.Context, input ContactInput) (Contact, error) {
	return requestJSON[Contact](ctx, c, createContactOperation, input, requestOptions{account: true})
}

func (c *Client) ReplaceContact(ctx context.Context, contactID string, input ContactInput) (Contact, error) {
	return requestJSON[Contact](ctx, c, replaceContactOperation, input, requestOptions{account: true, ids: []string{contactID}})
}

func (c *Client) DeleteContact(ctx context.Context, contactID string) error {
	return requestEmpty(ctx, c, deleteContactOperation, nil, requestOptions{account: true, ids: []string{contactID}})
}

func (c *Client) ListContactProperties(ctx context.Context) (ContactPropertyPage, error) {
	return requestJSON[ContactPropertyPage](ctx, c, listContactPropertiesOperation, nil, requestOptions{account: true})
}

func (c *Client) GetContactProperty(ctx context.Context, propertyKey string) (ContactProperty, error) {
	return requestJSON[ContactProperty](ctx, c, getContactPropertyOperation, nil, requestOptions{account: true, ids: []string{propertyKey}})
}

func (c *Client) CreateContactProperty(ctx context.Context, input ContactPropertyCreate) (ContactProperty, error) {
	return requestJSON[ContactProperty](ctx, c, createContactPropertyOperation, input, requestOptions{account: true})
}

func (c *Client) ReplaceContactProperty(ctx context.Context, propertyKey string, input ContactPropertyInput) (ContactProperty, error) {
	return requestJSON[ContactProperty](ctx, c, replaceContactPropertyOperation, input, requestOptions{account: true, ids: []string{propertyKey}})
}

func (c *Client) DeleteContactProperty(ctx context.Context, propertyKey string) error {
	return requestEmpty(ctx, c, deleteContactPropertyOperation, nil, requestOptions{account: true, ids: []string{propertyKey}})
}

func (c *Client) ListTopics(ctx context.Context) (TopicList, error) {
	return requestJSON[TopicList](ctx, c, listTopicsOperation, nil, requestOptions{account: true})
}

func (c *Client) CreateTopic(ctx context.Context, input TopicCreate) (Topic, error) {
	return requestJSON[Topic](ctx, c, createTopicOperation, input, requestOptions{account: true})
}

func (c *Client) UpdateTopic(ctx context.Context, topicID string, input TopicInput) (Topic, error) {
	return requestJSON[Topic](ctx, c, updateTopicOperation, input, requestOptions{account: true, ids: []string{topicID}})
}

func (c *Client) ArchiveTopic(ctx context.Context, topicID string) error {
	return requestEmpty(ctx, c, archiveTopicOperation, nil, requestOptions{account: true, ids: []string{topicID}})
}

func (c *Client) GetContactPreferences(ctx context.Context, contactID string, before string) (ContactPreferences, error) {
	return requestJSON[ContactPreferences](ctx, c, getContactPreferencesOperation, nil, requestOptions{account: true, ids: []string{contactID}, query: optionalQuery("Before", before)})
}

func (c *Client) ChangeContactConsent(ctx context.Context, contactID string, input ConsentInput) error {
	if input.Action == "subscribe" && strings.TrimSpace(input.Evidence) == "" {
		return errors.New("hikyak: subscribing requires consent evidence")
	}
	return requestEmpty(ctx, c, changeContactConsentOperation, input, requestOptions{account: true, ids: []string{contactID}})
}

func (c *Client) ListSegments(ctx context.Context) (SegmentList, error) {
	return requestJSON[SegmentList](ctx, c, listSegmentsOperation, nil, requestOptions{account: true})
}

func (c *Client) GetSegment(ctx context.Context, segmentID string) (Segment, error) {
	return requestJSON[Segment](ctx, c, getSegmentOperation, nil, requestOptions{account: true, ids: []string{segmentID}})
}

func (c *Client) CreateSegment(ctx context.Context, input SegmentInput) (SegmentSaved, error) {
	return requestJSON[SegmentSaved](ctx, c, createSegmentOperation, input, requestOptions{account: true})
}

func (c *Client) UpdateSegment(ctx context.Context, segmentID string, input SegmentInput) (SegmentSaved, error) {
	return requestJSON[SegmentSaved](ctx, c, updateSegmentOperation, input, requestOptions{account: true, ids: []string{segmentID}})
}

func (c *Client) DeleteSegment(ctx context.Context, segmentID string) error {
	return requestEmpty(ctx, c, deleteSegmentOperation, nil, requestOptions{account: true, ids: []string{segmentID}})
}

func (c *Client) CountSegment(ctx context.Context, segmentID string, topicID string) (SegmentEvaluation, error) {
	return requestJSON[SegmentEvaluation](ctx, c, countSegmentOperation, nil, requestOptions{account: true, ids: []string{segmentID}, query: optionalQuery("TopicID", topicID)})
}

func (c *Client) PreviewSegment(ctx context.Context, segmentID string, topicID string) (SegmentPreview, error) {
	return requestJSON[SegmentPreview](ctx, c, previewSegmentOperation, nil, requestOptions{account: true, ids: []string{segmentID}, query: optionalQuery("TopicID", topicID)})
}

func (c *Client) PreviewSegmentDefinition(ctx context.Context, input SegmentDraft) (SegmentPreview, error) {
	return requestJSON[SegmentPreview](ctx, c, previewSegmentDefinitionOperation, input, requestOptions{account: true})
}

func (c *Client) RecordContactEvent(ctx context.Context, input ContactEventInput, idempotencyKey string) (ContactEvent, error) {
	if strings.TrimSpace(idempotencyKey) == "" {
		return ContactEvent{}, errors.New("hikyak: an idempotency key is required")
	}
	return requestJSON[ContactEvent](ctx, c, recordContactEventOperation, input, requestOptions{account: true, key: idempotencyKey})
}

func (c *Client) CreateBroadcast(ctx context.Context, input BroadcastInput) (Broadcast, error) {
	return requestJSON[Broadcast](ctx, c, createBroadcastOperation, input, requestOptions{account: true})
}

// TestBroadcast requires a signed owner or admin session for the same account.
// Pass the session_token cookie value as received or use an empty string with a cookie jar.
func (c *Client) TestBroadcast(ctx context.Context, broadcastID string, sessionToken string) (BroadcastTestResult, error) {
	return requestJSON[BroadcastTestResult](ctx, c, testBroadcastOperation, struct{}{}, requestOptions{account: true, ids: []string{broadcastID}, session: sessionToken})
}

func (c *Client) ScheduleBroadcast(ctx context.Context, broadcastID string, input ScheduleInput) (Broadcast, error) {
	return requestJSON[Broadcast](ctx, c, scheduleBroadcastOperation, input, requestOptions{account: true, ids: []string{broadcastID}})
}

func (c *Client) SendBroadcast(ctx context.Context, broadcastID string) (Broadcast, error) {
	return requestJSON[Broadcast](ctx, c, sendBroadcastOperation, struct{}{}, requestOptions{account: true, ids: []string{broadcastID}})
}

func (c *Client) StopBroadcast(ctx context.Context, broadcastID string) (Broadcast, error) {
	return requestJSON[Broadcast](ctx, c, stopBroadcastOperation, struct{}{}, requestOptions{account: true, ids: []string{broadcastID}})
}

func (c *Client) GetBroadcastResults(ctx context.Context, broadcastID string, filters BroadcastResultFilters) (BroadcastResults, error) {
	return requestJSON[BroadcastResults](ctx, c, getBroadcastResultsOperation, nil, requestOptions{account: true, ids: []string{broadcastID}, query: filters.query()})
}
