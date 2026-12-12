package paycloudhelper

import "time"

const CmdTransactionTrace = "transaction-trace"

const (
	TraceKindHop       = "hop"
	TraceKindMilestone = "milestone"
	TraceKindPoll      = "poll"

	TraceLegCreateOrder  = "create_order"
	TraceLegCallback     = "callback"
	TraceLegLifecycle    = "lifecycle"
	TraceLegCreate       = "create"
	TraceLegPayment      = "payment"
	TraceLegDisbursement = "disbursement"

	TraceDomainFundtransfer = "fundtransfer"

	TraceDirectionInbound  = "inbound"
	TraceDirectionOutbound = "outbound"
	TraceDirectionInternal = "internal"

	TraceStatusProcessing = "processing"
	TraceStatusSuccess    = "success"
	TraceStatusFailed     = "failed"
	TraceStatusExpired    = "expired"
	TraceStatusAborted    = "aborted"
	TraceStatusSkipped    = "skipped"
)

// TraceHTTP describes the HTTP side of a hop. Headers are never carried.
type TraceHTTP struct {
	Method string `json:"method,omitempty"`
	URL    string `json:"url,omitempty"`
	Status int    `json:"status,omitempty"`
}

// TransactionTrace is one inbound/outbound hop or lifecycle milestone of a
// transaction. Field names are the owner's search vocabulary; keep them stable.
// createdAt, expireAt and truncated are written by the consumer, not here.
type TransactionTrace struct {
	V         int    `json:"v"`
	Event     string `json:"event"`
	Kind      string `json:"kind"`
	Leg       string `json:"leg"`
	Direction string `json:"direction"`
	Service   string `json:"service"`
	Function  string `json:"function"`
	Peer      string `json:"peer,omitempty"`
	Transport string `json:"transport"`
	Status    string `json:"status"`

	MId            int64  `json:"mId,omitempty"`
	MerchantCode   string `json:"merchantCode,omitempty"`
	TrxId          int64  `json:"trxId,omitempty"`
	TrxNo          string `json:"trxNo,omitempty"`
	TrxReferenceNo string `json:"trxReferenceNo,omitempty"`
	TrxPayCode1    string `json:"trxPayCode1,omitempty"`
	TrxPcId        int    `json:"trxPcId,omitempty"`
	TicketId       string `json:"ticketId,omitempty"`
	ExternalId     string `json:"externalId,omitempty"`
	RequestId      string `json:"requestId,omitempty"`
	// TokenId is the merchant JWT id (jti, a random UUID, never the token itself).
	// It links a merchant.b2b_token record to the QR records that used the token.
	TokenId     string `json:"tokenId,omitempty"`
	Traceparent string `json:"traceparent,omitempty"`

	// Fund transfer keys (schema v2). Go-only until the first Rust FT producer (FT-219 D5).
	Domain                   string `json:"domain,omitempty"`
	TransferId               int64  `json:"transferId,omitempty"`
	ReferenceNumber          string `json:"referenceNumber,omitempty"`
	PartnerReferenceNo       string `json:"partnerReferenceNo,omitempty"`
	DetailId                 int64  `json:"detailId,omitempty"`
	DetailPartnerReferenceNo string `json:"detailPartnerReferenceNo,omitempty"`
	VendorReferenceNo        string `json:"vendorReferenceNo,omitempty"`
	MerchantId               int64  `json:"merchantId,omitempty"`

	// Callback hops only (ADR D10): both directions are countable per attempt.
	CallbackDirection string `json:"callbackDirection,omitempty"` // vendor_to_paycloud | paycloud_to_merchant
	AttemptId         string `json:"attemptId,omitempty"`         // vendor X-External-Id / requestId, or <trxNo>:<cycle>:<attempt>
	Cycle             int    `json:"cycle,omitempty"`             // 1 auto, 2+ temporal replay, 100+ manual
	Attempt           int    `json:"attempt,omitempty"`           // 1..N within the cycle

	HTTP       *TraceHTTP `json:"http,omitempty"`
	Request    any        `json:"request,omitempty"`
	Response   any        `json:"response,omitempty"`
	Message    string     `json:"message,omitempty"`
	ErrorCode  string     `json:"errorCode,omitempty"`
	DurationMs int64      `json:"durationMs,omitempty"`

	// StartTime is the span start (RFC3339Nano). Set by FinishSpan; empty on
	// milestones and on records from producers that do not measure a start.
	StartTime string `json:"startTime,omitempty"`
	// EventTime is the span end (RFC3339Nano).
	EventTime string `json:"eventTime"`
	// omitzero, not omitempty: encoding/json still emits a zero time.Time
	// under omitempty. The consumer writes createdAt; producers leave it zero.
	CreatedAt time.Time `json:"createdAt,omitzero"`
}
