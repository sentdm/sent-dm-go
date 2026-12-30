// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package sentdm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/sentdm/sent-dm-go/internal/apijson"
	shimjson "github.com/sentdm/sent-dm-go/internal/encoding/json"
	"github.com/sentdm/sent-dm-go/internal/requestconfig"
	"github.com/sentdm/sent-dm-go/option"
	"github.com/sentdm/sent-dm-go/packages/param"
	"github.com/sentdm/sent-dm-go/packages/respjson"
)

// Send a message and follow what happened to it.
//
// One endpoint sends on any channel: pass `channel: "sent"` and we pick between
// SMS, WhatsApp and RCS per recipient using your routing rules, or name a channel
// to pin it. A send is accepted asynchronously — `POST /v3/messages` returns an
// id, and delivery is reported through `GET /v3/messages/{id}`, its activities, or
// a webhook.
//
// **A message needs a sender.** What you can send, where, and at what cost is
// decided by the markets under **Channels**. A `202` can be followed by a routing
// failure if there is no sender for the destination. Check the individual message
// status.
//
// **A message can be resent.** `POST /v3/messages/{id}/resend` sends a finished
// message — typically one BLOCKED for insufficient balance — again, as a new
// message with its own id. It is a new send, not a free retry: every policy runs
// again, the new message is billed, and its status webhooks fire for its own id. A
// FILTERED message is never resendable.
//
// **A scheduled message can be called off.** `POST /v3/messages/{id}/cancel`
// cancels a send you scheduled with `scheduled_at`, as long as it has not been
// released yet. Cancelling is free, fires `message.cancelled`, and is final — a
// cancelled message cannot be resent.
//
// MessageService contains methods and other services that help with interacting
// with the Sent API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMessageService] method instead.
type MessageService struct {
	Options []option.RequestOption
}

// NewMessageService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewMessageService(opts ...option.RequestOption) (r MessageService) {
	r = MessageService{}
	r.Options = opts
	return
}

// Calls off a message you scheduled with `scheduled_at`, before it is released for
// sending. The message moves to `CANCELLED`, which is terminal, and it is never
// sent.
//
// **Only a SCHEDULED message can be cancelled.** A message that has already been
// released — queued, in flight, or finished — returns 409. The release sweeper
// runs continuously, so a cancellation sent within about a minute of the scheduled
// instant can lose that race and be refused; cancel with time to spare.
//
// **One message per call.** A send to many recipients, or on several channels,
// becomes one message per recipient × channel, each with its own id; cancel the
// ones you want stopped. There is no bulk cancellation.
//
// **Cancelling is free**, and nothing was charged for the hold in the first place
// — a scheduled message is only priced and billed at release.
//
// **The `message.cancelled` event** carries the original `scheduled_at`. Repeating
// the cancellation returns `200` without creating another event. Webhook delivery
// can retry. `Idempotency-Key` is honoured.
//
// A cancelled message cannot be resent — send a new one.
//
// The response is the message itself, in the same shape `GET /v3/messages/{id}`
// returns, so the `status` you read back is the one now stored on the row, and
// `scheduled_at` is the time it would have gone out. `GET /v3/messages/{id}` keeps
// reporting both afterwards.
//
// Sent writes CANCELLED before reading the timeline, so the returned `events`
// includes the cancellation. A separate cached message lookup can briefly show the
// previous state.
func (r *MessageService) Cancel(ctx context.Context, id string, params MessageCancelParams, opts ...option.RequestOption) (res *APIResponseOfCancelledMessage, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/messages/%s/cancel", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Resends a message you already sent, as a new message, without rebuilding the
// request. The typical use is recovering a BLOCKED message — for example one
// refused for insufficient balance — after the account has been topped up.
//
// **A resend is a new message.** It gets its own message id, returned in
// `recipients[0].message_id`, with its own status, delivery attempts and charge.
// The message you resent is left exactly as it was. Each accepted resend is
// billed; a client that resends on every failure is charged on every loop.
//
// **Every policy runs again.** The resend goes back through the full send pipeline
// — consent, balance, KYC and channel quota, template approval, quiet hours and
// channel health — so it can land on BLOCKED, FILTERED or SCHEDULED again rather
// than being sent, exactly as a fresh send would. Status webhooks (message.queued,
// message.sent, message.delivered, message.blocked, message.filtered,
// message.failed) fire for the new message id.
//
// **What can be resent.** A message in a terminal state — DELIVERED, FAILED, READ
// or BLOCKED — or one stuck at SENT for more than 15 minutes. A FILTERED message
// can never be resent: the recipient opted out or a routing rule refused the send.
// A message still in flight (QUEUED, PROCESSED, ROUTED), held for quiet hours
// (SCHEDULED), or SENT less than 15 minutes ago returns 409. A message can be
// resent more than once, one resend at a time: while an earlier resend of it is
// still in flight, a new resend returns 409. Each accepted resend is another new
// message. A resend can itself be resent; the new message's parent is still the
// original.
//
// The resend keeps the channel the message was originally requested on; the
// channel cannot be changed on a resend. To change channels, send a new message.
// An identical retry with the same `Idempotency-Key` can replay a stored success.
// Check the outcome before retrying to avoid duplicate sends.
//
// The response has the same shape as `POST /v3/messages`: `recipients` has a
// single entry whose `message_id` is the new message's id.
func (r *MessageService) Resend(ctx context.Context, id string, params MessageResendParams, opts ...option.RequestOption) (res *MessageSendResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/messages/%s/resend", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Retrieves the activity log for a specific message. Activities track the message
// lifecycle including acceptance, processing, sending, delivery, and any errors.
// Only the newest entry per status is returned, including SCHEDULED, CANCELLED,
// FILTERED and BLOCKED. SCHEDULED and CANCELLED can carry scheduled_at, the latest
// hold's due time. Prices are message totals repeated on each activity.
func (r *MessageService) GetActivities(ctx context.Context, id string, query MessageGetActivitiesParams, opts ...option.RequestOption) (res *APIResponseOfMessageActivities, err error) {
	if !param.IsOmitted(query.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", query.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/messages/%s/activities", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Retrieves the current status and details of a message by ID. Includes delivery
// status, timestamps, and error information if applicable. A message that is or
// was held for a later time (a send you scheduled with scheduled_at, a quiet-hours
// hold, or a message you cancelled while it was held) is returned as a
// ScheduledMessageResponse: the same fields plus scheduled_at, the instant it is
// held for in UTC — or, on a CANCELLED message, the instant that was called off. A
// message sent immediately has no scheduled_at key.
func (r *MessageService) GetStatus(ctx context.Context, id string, query MessageGetStatusParams, opts ...option.RequestOption) (res *APIResponseOfMessage, err error) {
	if !param.IsOmitted(query.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", query.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/messages/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Sends a template or plain text to one or more recipients. A `202` confirms
// acceptance. A missing SMS route can cause a later delivery failure. Supports
// multi-channel broadcast — when multiple channels are specified (e.g. ["sms",
// "whatsapp"]), a separate message is created for each distinct (recipient,
// channel) pair: a recipient or channel listed twice is sent once. To choose which
// of your own numbers a send goes out from, use 'channels': {"sms": [{"from":
// ["+12125550000", "+14155550000"]}]}. Each channel holds a list of entries, each
// with 'from' and optionally 'country' and 'strategy'; 'country' and 'strategy'
// are stored but not acted on yet, so every entry's numbers apply to every
// recipient on that channel. Every number listed must be an active sender on your
// account. Like the other account-level preconditions below, that is checked per
// message rather than when the request is received: the request is still accepted
// with 202, and each affected message is reported as BLOCKED with error code
// BUSINESS_029 on GET /v3/messages/{id} and the message.blocked webhook. Each
// channel's numbers restrict which numbers that channel may use; it does not
// choose channels — 'channel' does, and the two can be combined. With 'channel'
// left at auto-detect, a recipient best served by a channel you listed no numbers
// for still goes out on it. Where several of the listed numbers could serve a
// recipient, routing prefers the one whose area code matches theirs. Keys: sms,
// whatsapp, rcs, mms. Returns immediately with per-recipient message IDs for async
// tracking via webhooks or the GET /v3/messages/{id} endpoint. Use sandbox: true
// to simulate without template lookup, message storage, queueing, callbacks or
// charges. An omitted or false flag allows delivery. On a live send, an unknown
// template returns 404 (RESOURCE_002), and an explicitly requested channel without
// template approval can return 400 (BUSINESS_012). Later preconditions include
// insufficient balance, a template not approved for sending, or free-form content
// with no open conversation with the contact. These later gates can produce
// BLOCKED after 202 on GET /v3/messages/{id} and the message.blocked webhook. To
// send later, set scheduled_at (ISO-8601 with an explicit UTC offset; a value
// without one is rejected) between 1 minute and 30 days ahead: the response is a
// ScheduledSendMessageResponse (the same fields plus scheduled_at; status is still
// QUEUED). A message held as SCHEDULED becomes eligible for asynchronous release
// at that time, and a message.scheduled webhook fires once it is held. Balance and
// template approval are evaluated at release, not at acceptance. Quiet hours are
// not checked when the request is accepted: if the time falls inside a legally
// protected quiet-hours window for a recipient, that message is moved to the next
// allowed time at release and a second message.scheduled webhook reports the new
// scheduled_at. An account may hold at most 1,000,000 scheduled messages at once:
// a message scheduled past that is reported as BLOCKED (LIMIT_001) instead of
// being held. Pass an optional agent_id (UUID of one of your non-retired Sent
// Agents) to hand off each recipient to that agent once their message is accepted
// by the provider (SENT). For scheduled messages, enrollment runs after release
// when the message is sent; cancelled, blocked, or failed sends (including carrier
// failures received before enrollment runs) are not enrolled, and a carrier
// failure arriving after enrollment ends the newly created instance if no turn has
// started yet. The agent's configured mode governs routing and wakes, and the
// transactional send does not count against the agent's spend cap.
func (r *MessageService) Send(ctx context.Context, params MessageSendParams, opts ...option.RequestOption) (res *MessageSendResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "v3/messages"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfCancelledMessage struct {
	// The response data (null if error)
	Data CancelledMessage `json:"data" api:"nullable"`
	// Error information
	Error ErrorDetail `json:"error" api:"nullable"`
	// Request and response metadata
	Meta APIMeta `json:"meta"`
	// Indicates whether the request was successful
	Success bool `json:"success"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Error       respjson.Field
		Meta        respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APIResponseOfCancelledMessage) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfCancelledMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfMessage struct {
	// Message response for v3 API — same shape as v2 with snake_case JSON conventions.
	//
	// The shape of a message that was sent immediately: it never has a scheduled_at
	// key. A message that is or was held for a later instant is a
	// ScheduledMessageResponse, and the endpoint decides which of the two to answer
	// with. From always returns this type.
	Data Message `json:"data" api:"nullable"`
	// Error information
	Error ErrorDetail `json:"error" api:"nullable"`
	// Request and response metadata
	Meta APIMeta `json:"meta"`
	// Indicates whether the request was successful
	Success bool `json:"success"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Error       respjson.Field
		Meta        respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APIResponseOfMessage) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfMessageActivities struct {
	// Response for GET /messages/{id}/activities
	Data MessageActivities `json:"data" api:"nullable"`
	// Error information
	Error ErrorDetail `json:"error" api:"nullable"`
	// Request and response metadata
	Meta APIMeta `json:"meta"`
	// Indicates whether the request was successful
	Success bool `json:"success"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Error       respjson.Field
		Meta        respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APIResponseOfMessageActivities) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfMessageActivities) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Message response for v3 API — same shape as v2 with snake_case JSON conventions.
//
// The shape of a message that was sent immediately: it never has a scheduled_at
// key. A message that is or was held for a later instant is a
// ScheduledMessageResponse, and the endpoint decides which of the two to answer
// with. From always returns this type.
type CancelledMessage struct {
	// The send time that was called off, in UTC — the scheduled_at the message was
	// being held for, whether you set it or the recipient's quiet hours moved it
	// there. Omitted only for a held message that carried no recorded instant.
	ScheduledAt time.Time `json:"scheduled_at" api:"nullable" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ScheduledAt respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Message
}

// Returns the unmodified JSON received from the API
func (r CancelledMessage) RawJSON() string { return r.JSON.raw }
func (r *CancelledMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Message response for v3 API — same shape as v2 with snake_case JSON conventions.
//
// The shape of a message that was sent immediately: it never has a scheduled_at
// key. A message that is or was held for a later instant is a
// ScheduledMessageResponse, and the endpoint decides which of the two to answer
// with. From always returns this type.
type Message struct {
	ID                 string               `json:"id" format:"uuid"`
	ActiveContactPrice float64              `json:"active_contact_price" api:"nullable" format:"decimal"`
	Channel            string               `json:"channel"`
	ContactID          string               `json:"contact_id" format:"uuid"`
	CreatedAt          time.Time            `json:"created_at" format:"date-time"`
	CustomerID         string               `json:"customer_id" format:"uuid"`
	Direction          string               `json:"direction"`
	Events             []MessageStatusEvent `json:"events" api:"nullable"`
	// Structured message body format for database storage. Preserves channel-specific
	// components (header, header media, body, footer, buttons, MMS subject and media).
	//
	// Persisted as the messageBody jsonb column on Messages. Every write path goes
	// through MessageUtils.MessageBodyJsonOptions, which writes nulls, so the envelope
	// shape is stable regardless of channel or status. Anything that rebuilds this
	// object field by field — the four IMessageBodyStrategy implementations and
	// MessageUtils.BuildSegmentBody — has to carry every member, or that member is
	// silently dropped on whichever path forgot it.
	MessageBody MessageBody `json:"message_body" api:"nullable"`
	// When this message is another send of a message you sent earlier, the id of that
	// original message; null for every other message. Always the first message,
	// however many sends lie between them.
	ParentMessageID    string  `json:"parent_message_id" api:"nullable" format:"uuid"`
	Phone              string  `json:"phone"`
	PhoneInternational string  `json:"phone_international"`
	Price              float64 `json:"price" api:"nullable" format:"decimal"`
	// A human-readable sentence for reason_code, for example "Insufficient balance".
	// Omitted whenever reason_code is.
	Reason string `json:"reason" api:"nullable"`
	// Why the message is at its current status, as a stable platform code such as
	// DELIVERY_007, BUSINESS_003 or DELIVERY_003. Present when the current status is
	// FAILED, FILTERED or BLOCKED and the lifecycle was loaded; omitted otherwise.
	// Switch on this rather than on reason: the code is stable, the wording may be
	// improved. It is the platform's classification of the outcome, never a carrier or
	// vendor code.
	ReasonCode string `json:"reason_code" api:"nullable"`
	RegionCode string `json:"region_code"`
	// UTC release time when the message was scheduled. Omitted for immediate sends.
	ScheduledAt      time.Time `json:"scheduled_at" format:"date-time"`
	Status           string    `json:"status"`
	TemplateCategory string    `json:"template_category" api:"nullable"`
	TemplateID       string    `json:"template_id" api:"nullable" format:"uuid"`
	TemplateName     string    `json:"template_name" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		ActiveContactPrice respjson.Field
		Channel            respjson.Field
		ContactID          respjson.Field
		CreatedAt          respjson.Field
		CustomerID         respjson.Field
		Direction          respjson.Field
		Events             respjson.Field
		MessageBody        respjson.Field
		ParentMessageID    respjson.Field
		Phone              respjson.Field
		PhoneInternational respjson.Field
		Price              respjson.Field
		Reason             respjson.Field
		ReasonCode         respjson.Field
		RegionCode         respjson.Field
		ScheduledAt        respjson.Field
		Status             respjson.Field
		TemplateCategory   respjson.Field
		TemplateID         respjson.Field
		TemplateName       respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Message) RawJSON() string { return r.JSON.raw }
func (r *Message) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for GET /messages/{id}/activities
type MessageActivities struct {
	// List of activity events ordered by most recent first
	Activities []MessageActivity `json:"activities"`
	// The message ID these activities belong to
	MessageID string `json:"message_id" format:"uuid"`
	// Pagination metadata for list responses
	Pagination PaginationMeta `json:"pagination"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Activities  respjson.Field
		MessageID   respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageActivities) RawJSON() string { return r.JSON.raw }
func (r *MessageActivities) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A single message activity event for v3 API.
//
// SCHEDULED and CANCELLED can carry scheduled_at.
type MessageActivity struct {
	// Total active contact markup for the message, repeated on each activity to four
	// decimal places.
	ActiveContactPrice string `json:"active_contact_price" api:"nullable"`
	// Human-readable description of the activity
	Description string `json:"description"`
	// Sender phone number for this activity (the customer's sending number for
	// outbound, the external sender for inbound). Null when not reported by the
	// provider.
	From string `json:"from" api:"nullable"`
	// Total channel cost for the message, repeated on each activity to four decimal
	// places.
	Price string `json:"price" api:"nullable"`
	// A human-readable sentence for reason_code, for example "The recipient is not
	// registered on this channel" Omitted whenever reason_code is.
	Reason string `json:"reason" api:"nullable"`
	// Why the message reached this status, as a stable platform code such as
	// DELIVERY_007 or BUSINESS_003. Present on FAILED, FILTERED and BLOCKED
	// activities; omitted on every status that needs no explanation. Switch on this
	// rather than on reason: the code is stable, the wording may be improved. Same
	// wire name and vocabulary as on the message and the webhook.
	ReasonCode string `json:"reason_code" api:"nullable"`
	// Due time in UTC on SCHEDULED or the time called off on CANCELLED. If quiet hours
	// move the hold, the timeline returns only the later SCHEDULED entry.
	ScheduledAt time.Time `json:"scheduled_at" api:"nullable" format:"date-time"`
	// Activity status. Outbound: QUEUED, PROCESSED, ROUTED, SCHEDULED, SENT,
	// DELIVERED, READ, FAILED, CANCELLED, FILTERED, BLOCKED. Inbound (from contact):
	// RECEIVED (terminal).
	Status string `json:"status"`
	// When this activity occurred
	Timestamp time.Time `json:"timestamp" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ActiveContactPrice respjson.Field
		Description        respjson.Field
		From               respjson.Field
		Price              respjson.Field
		Reason             respjson.Field
		ReasonCode         respjson.Field
		ScheduledAt        respjson.Field
		Status             respjson.Field
		Timestamp          respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageActivity) RawJSON() string { return r.JSON.raw }
func (r *MessageActivity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Structured message body format for database storage. Preserves channel-specific
// components (header, header media, body, footer, buttons, MMS subject and media).
//
// Persisted as the messageBody jsonb column on Messages. Every write path goes
// through MessageUtils.MessageBodyJsonOptions, which writes nulls, so the envelope
// shape is stable regardless of channel or status. Anything that rebuilds this
// object field by field — the four IMessageBodyStrategy implementations and
// MessageUtils.BuildSegmentBody — has to carry every member, or that member is
// silently dropped on whichever path forgot it.
type MessageBody struct {
	Buttons []MessageButton `json:"buttons" api:"nullable"`
	// How many RCS rich cards the message sent in its card message: one is a
	// standalone card, more is a carousel. Null on every other message, and on a card
	// message recorded before it was kept (RcsBillingUnits then counts CardMedia).
	// CardMedia cannot say it, as a card needs no image.
	CardCount int64 `json:"cardCount" api:"nullable"`
	// The images and videos of the RCS rich cards a message sent, in card order; null
	// on every other message. The cards' titles and descriptions are lines of Content
	// and their suggestions are in Buttons, so history and the inbox show them as they
	// show any message.
	//
	// Not Media: a replay resends that as the request's attachments
	// (MessageReplayCommandBuilder), which would turn a card's picture into an MMS
	// attachment or a WhatsApp header on the next attempt.
	CardMedia []MessageMedia `json:"cardMedia" api:"nullable"`
	Content   string         `json:"content"`
	// The answers to a WhatsApp Flow, with the message the contact answered. The
	// answers are kept as WhatsApp returned them, keyed by the Flow's own field names,
	// which only the customer who built the Flow knows the meaning of.
	FlowResponse MessageBodyFlowResponse `json:"flowResponse" api:"nullable"`
	Footer       string                  `json:"footer" api:"nullable"`
	Header       string                  `json:"header" api:"nullable"`
	// The media asset that rode a message's header, recorded as sent.
	HeaderMedia MessageHeaderMedia `json:"headerMedia" api:"nullable"`
	// Media recorded with the message, including MMS attachments, RCS files and
	// template media, and captured inbound attachments.
	//
	// Persisted rather than derived because a resend and a curfew release rebuild the
	// send from the stored row — MessageReplayCommandBuilder reads templateId and
	// templateVariables and nothing else — so media that lives only on the original
	// request would silently turn a replayed MMS into a text message.
	Media []MessageMedia `json:"media" api:"nullable"`
	// MMS subject line. Null on every other channel.
	Subject string `json:"subject" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Buttons      respjson.Field
		CardCount    respjson.Field
		CardMedia    respjson.Field
		Content      respjson.Field
		FlowResponse respjson.Field
		Footer       respjson.Field
		Header       respjson.Field
		HeaderMedia  respjson.Field
		Media        respjson.Field
		Subject      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageBody) RawJSON() string { return r.JSON.raw }
func (r *MessageBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The answers to a WhatsApp Flow, with the message the contact answered. The
// answers are kept as WhatsApp returned them, keyed by the Flow's own field names,
// which only the customer who built the Flow knows the meaning of.
type MessageBodyFlowResponse struct {
	Answers any `json:"answers"`
	// The Flow the message's button opened, as the message recorded it.
	FlowID string `json:"flowId" api:"nullable"`
	// The message whose Flow was submitted; null when the reply names none this
	// customer sent.
	InReplyTo string `json:"inReplyTo" api:"nullable" format:"uuid"`
	// The template that message was sent from.
	TemplateID string `json:"templateId" api:"nullable" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Answers     respjson.Field
		FlowID      respjson.Field
		InReplyTo   respjson.Field
		TemplateID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageBodyFlowResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageBodyFlowResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageButton struct {
	// The event a calendar button adds: title, start and end as ISO 8601 date-times,
	// and a description.
	Event MessageButtonEvent `json:"event" api:"nullable"`
	// The place a view_location button shows: its coordinates, and the label on the
	// pin.
	Location     MessageButtonLocation `json:"location" api:"nullable"`
	PostbackData string                `json:"postbackData" api:"nullable"`
	Text         string                `json:"text" api:"nullable"`
	Type         string                `json:"type"`
	Value        string                `json:"value"`
	// A url button whose page RCS opens inside the chat: FULL, HALF or TALL, as Google
	// names the sizes. Null opens it in the browser.
	Webview string `json:"webview" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event        respjson.Field
		Location     respjson.Field
		PostbackData respjson.Field
		Text         respjson.Field
		Type         respjson.Field
		Value        respjson.Field
		Webview      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageButton) RawJSON() string { return r.JSON.raw }
func (r *MessageButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The event a calendar button adds: title, start and end as ISO 8601 date-times,
// and a description.
type MessageButtonEvent struct {
	Description string `json:"description" api:"nullable"`
	End         string `json:"end"`
	Start       string `json:"start"`
	Title       string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *MessageButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The place a view_location button shows: its coordinates, and the label on the
// pin.
type MessageButtonLocation struct {
	Label     string `json:"label" api:"nullable"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Latitude    respjson.Field
		Longitude   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *MessageButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One entry of a channel's list in Channels, e.g. {"country": "US", "from":
// ["+15559990002", "+15559990003"], "strategy": "sticky"}.
type MessageChannelOptionsParam struct {
	// Recipient country this entry is meant for (ISO 3166-1 alpha-2, e.g. US).
	// Optional. Accepted and stored, not acted on yet.
	Country param.Opt[string] `json:"country,omitzero"`
	// How to pick a number from From, e.g. sticky or geo. Optional. Accepted and
	// stored, not acted on yet.
	Strategy param.Opt[string] `json:"strategy,omitzero"`
	// Sender numbers in E.164. Each must be an active sender on your account for this
	// channel. That is account state rather than request shape, so it is decided per
	// message: the request is accepted with 202 and a message naming an unusable
	// number is recorded BLOCKED with error code BUSINESS_029.
	From []string `json:"from,omitzero"`
	paramObj
}

func (r MessageChannelOptionsParam) MarshalJSON() (data []byte, err error) {
	type shadow MessageChannelOptionsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageChannelOptionsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The media asset that rode a message's header, recorded as sent.
type MessageHeaderMedia struct {
	// image, video, document, gif (legacy WhatsApp header) or animation (content
	// template).
	Type string `json:"type"`
	// The https URL the caller supplied for this send. Never the template's stored
	// props.sample, which is Meta's expiring header_handle rather than what was
	// delivered.
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageHeaderMedia) RawJSON() string { return r.JSON.raw }
func (r *MessageHeaderMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One attachment on a message, in either direction — and in both, a URL somebody
// else hosts.
//
// Outbound: the customer supplied a public URL and we handed it to the carrier.
// Inbound: the carrier hosts the file and we record where. sent.dm never holds the
// bytes, so there is no key, no expiry bookkeeping and nothing minted per read —
// what is stored is what is served.
//
// An inbound link expires on the carrier's own schedule and is unauthenticated.
// That is the customer's to manage, and it is documented where they will see it
// rather than only here — a recipient who needs an attachment to outlive that
// window copies it on receipt.
//
// Storing a presigned URL is the specific mistake this shape still avoids:
// M260826130000 and M260826140000 exist because RCS assets were stored as signed
// URLs and went stale. Nothing here is signed.
type MessageMedia struct {
	// One of MmsMediaTypes when the content type is known. Advisory — a reader should
	// trust the fetched object's own Content-Type.
	MediaType string `json:"mediaType" api:"nullable"`
	// Content type as the provider declared it. Null when it declared none.
	MimeType string `json:"mimeType" api:"nullable"`
	// Size as the provider declared it. Never measured here — nothing downloads the
	// file.
	SizeBytes int64 `json:"sizeBytes" api:"nullable"`
	// Inbound only: the SHA-256 the provider declared alongside the attachment, when
	// it declared one. Relayed to the customer so they can verify what they fetch
	// matches what the carrier said it sent. It is the only integrity signal available
	// on an attachment nobody here has read.
	SourceHashSha256 string `json:"sourceHashSha256" api:"nullable"`
	// Outbound RCS only: the picture the phone shows while the file loads. Null when
	// none was given.
	ThumbnailURL string `json:"thumbnailUrl" api:"nullable"`
	// Where the file lives. Outbound: the URL the customer gave us and the carrier
	// fetched. Inbound: the URL the carrier hosts it at, relayed unchanged.
	URL string `json:"url" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MediaType        respjson.Field
		MimeType         respjson.Field
		SizeBytes        respjson.Field
		SourceHashSha256 respjson.Field
		ThumbnailURL     respjson.Field
		URL              respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageMedia) RawJSON() string { return r.JSON.raw }
func (r *MessageMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What one recipient of a send got, as the API reports it.
type MessageRecipient struct {
	// Body preview when available. Automatic routing can show an SMS preview before
	// the final channel is selected. A preview longer than 4,096 characters is cut
	// there. Simulated recipients can omit it.
	Body string `json:"body" api:"nullable"`
	// Requested channel: sms, whatsapp, rcs or mms. Automatic routing returns sent on
	// live requests and can be null in sandbox.
	Channel string `json:"channel" api:"nullable"`
	// Identifier for tracking this recipient's message.
	MessageID string `json:"message_id" format:"uuid"`
	// Recipient as supplied, which can omit the leading plus.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Channel     respjson.Field
		MessageID   respjson.Field
		To          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageRecipient) RawJSON() string { return r.JSON.raw }
func (r *MessageRecipient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type MessageSendResponse struct {
	// The result of a multi-recipient send.
	//
	// Declared here rather than in the service layer. POST /v3/messages used to
	// publish MessageSendResult — a type in Common.Services.Messaging.Contracts — so
	// the public contract was whatever the send service happened to return, and
	// changing that service for an internal reason changed the API. The service keeps
	// its result; this is what a caller sees, and the mapping between them is a
	// decision the endpoint makes.
	//
	// The shape of an immediate send: it never has a scheduled_at key. A send that
	// carried scheduled_at is a ScheduledSendMessageResponse, and the endpoint decides
	// which of the two to answer with. From always returns this type.
	Data MessageSendResult `json:"data" api:"nullable"`
	// Error information
	Error ErrorDetail `json:"error" api:"nullable"`
	// Request and response metadata
	Meta APIMeta `json:"meta"`
	// Indicates whether the request was successful
	Success bool `json:"success"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Error       respjson.Field
		Meta        respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageSendResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageSendResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The result of a multi-recipient send.
//
// Declared here rather than in the service layer. POST /v3/messages used to
// publish MessageSendResult — a type in Common.Services.Messaging.Contracts — so
// the public contract was whatever the send service happened to return, and
// changing that service for an internal reason changed the API. The service keeps
// its result; this is what a caller sees, and the mapping between them is a
// decision the endpoint makes.
//
// The shape of an immediate send: it never has a scheduled_at key. A send that
// carried scheduled_at is a ScheduledSendMessageResponse, and the endpoint decides
// which of the two to answer with. From always returns this type.
type MessageSendResult struct {
	Recipients []MessageRecipient `json:"recipients"`
	// UTC release time when the message was scheduled. Omitted for immediate sends.
	ScheduledAt time.Time `json:"scheduled_at" format:"date-time"`
	// QUEUED: the batch is accepted. A request that carried scheduled_at is QUEUED
	// here too; each message moves to SCHEDULED once it is held, as GET
	// /v3/messages/{id} and the message.scheduled webhook report.
	Status       string `json:"status"`
	TemplateID   string `json:"template_id" format:"uuid"`
	TemplateName string `json:"template_name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Recipients   respjson.Field
		ScheduledAt  respjson.Field
		Status       respjson.Field
		TemplateID   respjson.Field
		TemplateName respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageSendResult) RawJSON() string { return r.JSON.raw }
func (r *MessageSendResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Represents a status change event in a message's lifecycle (v3)
type MessageStatusEvent struct {
	Status      string    `json:"status" api:"required"`
	Timestamp   time.Time `json:"timestamp" api:"required" format:"date-time"`
	Description string    `json:"description" api:"nullable"`
	// A human-readable sentence for reason_code. Omitted whenever reason_code is.
	Reason string `json:"reason" api:"nullable"`
	// Why the message reached this status, as a stable platform code such as
	// DELIVERY_007. Present on FAILED, FILTERED and BLOCKED events; omitted on every
	// status that needs no explanation. Same wire name and vocabulary as on the
	// activities list and the webhook.
	ReasonCode string `json:"reason_code" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Timestamp   respjson.Field
		Description respjson.Field
		Reason      respjson.Field
		ReasonCode  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageStatusEvent) RawJSON() string { return r.JSON.raw }
func (r *MessageStatusEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageCancelParams struct {
	MutationRequest MutationRequestParam
	IdempotencyKey  param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID      param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

func (r MessageCancelParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.MutationRequest)
}
func (r *MessageCancelParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageResendParams struct {
	MutationRequest MutationRequestParam
	IdempotencyKey  param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID      param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

func (r MessageResendParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.MutationRequest)
}
func (r *MessageResendParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageGetActivitiesParams struct {
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

type MessageGetStatusParams struct {
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

type MessageSendParams struct {
	// Optional Sent Agent ID to hand this conversation off to. The agent must belong
	// to your account and must not be stopped or archived. Each recipient is enrolled
	// with the agent asynchronously once their message is accepted by the provider
	// (SENT), including when a scheduled message is released, and the agent's
	// configured mode governs routing and wakes. Cancelled, blocked, or failed sends
	// (including carrier failures received before enrollment runs) are not enrolled,
	// and a carrier failure arriving after enrollment ends the newly created instance
	// if no turn has started yet. Transactional sends with agent_id do not count
	// against the agent's spend cap or billing.
	AgentID param.Opt[string] `json:"agent_id,omitzero" format:"uuid"`
	// Optional future send time as an ISO-8601 timestamp with an explicit UTC offset,
	// e.g. 2026-10-01T09:00:00+02:00 or 2026-10-01T07:00:00Z. A value without an
	// offset is rejected (400) rather than read in the server's zone. The offset only
	// fixes the instant: it is stored and echoed in UTC as scheduled_at. Omit to send
	// now. Must be at least one minute ahead and at most 30 days ahead. The initial
	// response is QUEUED. A held message becomes SCHEDULED and eligible for
	// asynchronous release at that time. Quiet hours, balance and template approval
	// are evaluated at release, not at acceptance: a message whose time falls inside a
	// recipient's protected quiet-hours window is moved to the next allowed time and a
	// second message.scheduled webhook reports the new scheduled_at.
	ScheduledAt param.Opt[time.Time] `json:"scheduled_at,omitzero" format:"date-time"`
	// Subject line for this send, overriding the template's. MMS only; ignored on
	// every other channel. Most handsets render it above the body, some ignore it
	// entirely.
	Subject param.Opt[string] `json:"subject,omitzero"`
	// Plain-text (free-form) message body, at most 4,096 characters. Provide either
	// Template or this.
	Text param.Opt[string] `json:"text,omitzero"`
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox        param.Opt[bool]   `json:"sandbox,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID     param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	// Channels to broadcast on, e.g. ["whatsapp", "sms"]. Each channel produces a
	// separate message per recipient. A channel listed more than once is sent on once,
	// so each recipient gets at most one message per distinct channel. "sent" =
	// auto-detect. Defaults to ["sent"] (auto-detect) if omitted.
	Channel []string `json:"channel,omitzero"`
	// Which of your own numbers to send from, keyed by channel, each channel holding a
	// list of entries: {"sms": [{"country": "US", "from": ["+12125550000",
	// "+14155550000"]}, {"from": ["+447700800001"]}]}. Any real channel may be a key;
	// sent, which is auto-detect rather than a channel, is rejected. country and
	// strategy are accepted and stored but not acted on yet: every entry's numbers
	// apply to every recipient on that channel.
	//
	// This does not choose channels — Channel does, and the two combine: "channel":
	// ["sms"] with an sms list sends on SMS from those numbers. Each list only narrows
	// which of its own channel's routes may win, so with Channel left at auto-detect a
	// recipient best served by a channel with no list still goes out on it. Routing
	// itself is unchanged: the same rules are scored and ranked the same way, with
	// routes pinned to numbers you did not list removed from the running.
	//
	// Each channel's list is independent: an sms list does not restrict MMS. To choose
	// the numbers a message may go out from as MMS, name them under mms. MMS sends
	// from your SMS numbers, so an mms list may name any of your active SMS numbers
	// whose market carries MMS — the ones listed under mms in your channels.
	//
	// Every number must be an active sender on your account. The request itself is
	// still accepted (202) if one is not — like every other send-time rule, that is
	// decided per message, so each affected message is recorded BLOCKED with error
	// code BUSINESS_029 and reported on GET /v3/messages and the status webhook.
	Channels map[string][]MessageChannelOptionsParam `json:"channels,omitzero"`
	// Attachments for this send, as publicly fetchable https URLs. Used by the MMS
	// channel and ignored by every other one.
	//
	// Supplying these replaces the media on the template's mms body rather than adding
	// to it, so a template can hold a default creative while a caller still sends
	// something recipient-specific.
	//
	// Their presence is also what makes a message eligible for MMS on an auto-detect
	// send: a message with nothing attached is delivered as SMS, because an MMS with
	// no media is a more expensive text message. For the same reason a send that names
	// mms in channel with nothing attached, here or on the template, is refused with
	// a 400.
	//
	// The recipient's carrier fetches each URL after the send is accepted, so it must
	// stay publicly reachable — a link that expires, or one behind auth, arrives as a
	// failed message.
	MediaURLs []string `json:"media_urls,omitzero"`
	// SDK-style template reference: resolve by id, by slug or by name (exactly one),
	// with optional parameters.
	Template TemplateRefParam `json:"template,omitzero"`
	// Recipient numbers that can be normalized to E.164. Responses can echo the input
	// without a leading plus. A number listed more than once, in any format, is sent
	// to once. The deployment's recipient limit applies (default 1,000 per request).
	To []string `json:"to,omitzero"`
	paramObj
}

func (r MessageSendParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageSendParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageSendParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
