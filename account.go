package hikyak

import (
	"context"
	"net/url"
	"strconv"
)

type ServerPage struct {
	TotalCount int      `json:"TotalCount"`
	Servers    []Server `json:"Servers"`
}

type Server struct {
	ID                     int64      `json:"ID"`
	Name                   string     `json:"Name"`
	Color                  string     `json:"Color"`
	ApiTokens              []string   `json:"ApiTokens"`
	DeliveryType           string     `json:"DeliveryType"`
	InboundAddress         *string    `json:"InboundAddress"`
	InboundHookUrl         string     `json:"InboundHookUrl"`
	RawEmailEnabled        bool       `json:"RawEmailEnabled"`
	SmtpApiActivated       bool       `json:"SmtpApiActivated"`
	InboundSpamThreshold   int        `json:"InboundSpamThreshold"`
	TrackOpens             bool       `json:"TrackOpens"`
	TrackLinks             TrackLinks `json:"TrackLinks"`
	InboundDomains         []string   `json:"InboundDomains"`
	InboundDomain          string     `json:"InboundDomain"`
	DomainIsolationEnabled bool       `json:"DomainIsolationEnabled"`
	AuthorizedDomains      []string   `json:"AuthorizedDomains"`
}

type ServerTokenInput struct {
	Name string `json:"Name,omitempty"`
}

// SendingKeySecret contains a token that is returned once.
type SendingKeySecret struct {
	ID    string `json:"ID"`
	Token string `json:"Token"`
}

type SendingKeyInput struct {
	Name         string `json:"Name"`
	SenderDomain string `json:"SenderDomain,omitempty"`
}

type SendingKeyPage struct {
	TotalCount  int          `json:"TotalCount"`
	Offset      int          `json:"Offset"`
	SendingKeys []SendingKey `json:"SendingKeys"`
}

type SendingKey struct {
	ID                  string  `json:"ID"`
	Prefix              string  `json:"Prefix"`
	Name                *string `json:"Name"`
	CreatedAt           string  `json:"CreatedAt"`
	LastUsedAt          *string `json:"LastUsedAt"`
	RevokedAt           *string `json:"RevokedAt"`
	Permission          string  `json:"Permission"`
	SenderDomain        string  `json:"SenderDomain"`
	ActiveReplacementID string  `json:"ActiveReplacementID"`
}

type DomainPage struct {
	TotalCount int             `json:"TotalCount"`
	Domains    []DomainSummary `json:"Domains"`
}

type DomainSummary struct {
	ID                       int64  `json:"ID"`
	Name                     string `json:"Name"`
	SPFVerified              bool   `json:"SPFVerified"`
	DKIMVerified             bool   `json:"DKIMVerified"`
	WeakDKIM                 bool   `json:"WeakDKIM"`
	ReturnPathDomainVerified bool   `json:"ReturnPathDomainVerified"`
	VerificationStatus       string `json:"VerificationStatus"`
}

type Domain struct {
	ID                         int64       `json:"ID"`
	Name                       string      `json:"Name"`
	SPFVerified                bool        `json:"SPFVerified"`
	SPFHost                    *string     `json:"SPFHost"`
	SPFTextValue               string      `json:"SPFTextValue"`
	DKIMVerified               bool        `json:"DKIMVerified"`
	WeakDKIM                   bool        `json:"WeakDKIM"`
	DKIMHost                   string      `json:"DKIMHost"`
	DKIMTextValue              string      `json:"DKIMTextValue"`
	DKIMPendingHost            string      `json:"DKIMPendingHost"`
	DKIMPendingTextValue       string      `json:"DKIMPendingTextValue"`
	DKIMUpdateStatus           string      `json:"DKIMUpdateStatus"`
	ReturnPathDomain           *string     `json:"ReturnPathDomain"`
	ReturnPathDomainVerified   bool        `json:"ReturnPathDomainVerified"`
	ReturnPathDomainCNAMEValue string      `json:"ReturnPathDomainCNAMEValue"`
	DNSRecords                 []DNSRecord `json:"DNSRecords"`
	VerificationStatus         string      `json:"VerificationStatus"`
}

type DNSRecord struct {
	Type     string `json:"Type"`
	Host     string `json:"Host"`
	Value    string `json:"Value"`
	Purpose  string `json:"Purpose"`
	Verified bool   `json:"Verified"`
	Priority int    `json:"Priority"`
}

type DomainInput struct {
	Name             string `json:"Name"`
	ReturnPathDomain string `json:"ReturnPathDomain,omitempty"`
	Kind             string `json:"Kind,omitempty"`
}

type DomainDeliverability struct {
	CheckedAt *string                    `json:"CheckedAt"`
	Items     []DomainDeliverabilityItem `json:"Items"`
}

type DomainDeliverabilityItem struct {
	ID      string                      `json:"ID"`
	Label   string                      `json:"Label"`
	Status  string                      `json:"Status"`
	Owner   string                      `json:"Owner"`
	Reason  string                      `json:"Reason"`
	Host    string                      `json:"Host"`
	Type    string                      `json:"Type"`
	Answers []string                    `json:"Answers"`
	Record  *DomainDeliverabilityRecord `json:"Record"`
}

type DomainDeliverabilityRecord struct {
	Value    string `json:"Value"`
	Priority int    `json:"Priority"`
}

type PageFilters struct {
	Count  int
	Offset int
}

type ServerFilters struct {
	PageFilters
	Name string
}

func optionalQuery(name, value string) url.Values {
	query := make(url.Values)
	if value != "" {
		query.Set(name, value)
	}
	return query
}

func offsetQuery(offset int) url.Values {
	if offset == 0 {
		return make(url.Values)
	}
	return url.Values{"offset": {strconv.Itoa(offset)}}
}

func (p PageFilters) query() url.Values {
	query := offsetQuery(p.Offset)
	if p.Count != 0 {
		query.Set("count", strconv.Itoa(p.Count))
	}
	return query
}

func (f ServerFilters) query() url.Values {
	query := f.PageFilters.query()
	if f.Name != "" {
		query.Set("name", f.Name)
	}
	return query
}

var (
	listServersOperation             = operation{"GET", "/servers"}
	getServerOperation               = operation{"GET", "/servers/{publicId}"}
	createServerTokenOperation       = operation{"POST", "/servers/{publicId}/tokens"}
	createSendingKeyOperation        = operation{"POST", "/servers/{publicID}/sending-keys"}
	listSendingKeysOperation         = operation{"GET", "/servers/{publicID}/sending-keys"}
	revokeSendingKeyOperation        = operation{"DELETE", "/servers/{publicID}/sending-keys/{keyID}"}
	listDomainsOperation             = operation{"GET", "/domains"}
	createDomainOperation            = operation{"POST", "/domains"}
	verifyDomainDKIMOperation        = operation{"PUT", "/domains/{id}/verifyDkim"}
	verifyDomainReturnPathOperation  = operation{"PUT", "/domains/{id}/verifyReturnPath"}
	getDomainDeliverabilityOperation = operation{"GET", "/domains/{id}/deliverability"}
)

func (c *Client) ListServers(ctx context.Context, filters ServerFilters) (ServerPage, error) {
	return requestJSON[ServerPage](ctx, c, listServersOperation, nil, requestOptions{account: true, query: filters.query()})
}

func (c *Client) GetServer(ctx context.Context, serverID int64) (Server, error) {
	return requestJSON[Server](ctx, c, getServerOperation, nil, requestOptions{account: true, ids: []string{strconv.FormatInt(serverID, 10)}})
}

// CreateServerToken returns the new secret in ApiTokens only on issuance.
func (c *Client) CreateServerToken(ctx context.Context, serverID int64, input ServerTokenInput) (Server, error) {
	return requestJSON[Server](ctx, c, createServerTokenOperation, input, requestOptions{account: true, ids: []string{strconv.FormatInt(serverID, 10)}})
}

// CreateSendingKey returns a token that is shown once. Store it securely.
func (c *Client) CreateSendingKey(ctx context.Context, serverID int64, input SendingKeyInput) (SendingKeySecret, error) {
	return requestJSON[SendingKeySecret](ctx, c, createSendingKeyOperation, input, requestOptions{account: true, ids: []string{strconv.FormatInt(serverID, 10)}})
}

func (c *Client) ListSendingKeys(ctx context.Context, serverID int64, offset int) (SendingKeyPage, error) {
	return requestJSON[SendingKeyPage](ctx, c, listSendingKeysOperation, nil, requestOptions{account: true, ids: []string{strconv.FormatInt(serverID, 10)}, query: offsetQuery(offset)})
}

func (c *Client) RevokeSendingKey(ctx context.Context, serverID int64, keyID string) error {
	return requestEmpty(ctx, c, revokeSendingKeyOperation, nil, requestOptions{account: true, ids: []string{strconv.FormatInt(serverID, 10), keyID}})
}

func (c *Client) ListDomains(ctx context.Context, filters PageFilters) (DomainPage, error) {
	return requestJSON[DomainPage](ctx, c, listDomainsOperation, nil, requestOptions{account: true, query: filters.query()})
}

func (c *Client) CreateDomain(ctx context.Context, input DomainInput) (Domain, error) {
	return requestJSON[Domain](ctx, c, createDomainOperation, input, requestOptions{account: true})
}

func (c *Client) VerifyDomainDKIM(ctx context.Context, domainID int64) (Domain, error) {
	return requestJSON[Domain](ctx, c, verifyDomainDKIMOperation, nil, requestOptions{account: true, ids: []string{strconv.FormatInt(domainID, 10)}})
}

func (c *Client) VerifyDomainReturnPath(ctx context.Context, domainID int64) (Domain, error) {
	return requestJSON[Domain](ctx, c, verifyDomainReturnPathOperation, nil, requestOptions{account: true, ids: []string{strconv.FormatInt(domainID, 10)}})
}

func (c *Client) GetDomainDeliverability(ctx context.Context, domainID int64) (DomainDeliverability, error) {
	return requestJSON[DomainDeliverability](ctx, c, getDomainDeliverabilityOperation, nil, requestOptions{account: true, ids: []string{strconv.FormatInt(domainID, 10)}})
}
