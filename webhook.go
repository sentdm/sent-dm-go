// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package sentdm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/sentdm/sent-dm-go/internal/apijson"
	"github.com/sentdm/sent-dm-go/internal/apiquery"
	shimjson "github.com/sentdm/sent-dm-go/internal/encoding/json"
	"github.com/sentdm/sent-dm-go/internal/requestconfig"
	"github.com/sentdm/sent-dm-go/option"
	"github.com/sentdm/sent-dm-go/packages/pagination"
	"github.com/sentdm/sent-dm-go/packages/param"
	"github.com/sentdm/sent-dm-go/packages/respjson"
)

// Delivery reports and inbound messages, pushed to you.
//
// Subscribe an endpoint to the event types you care about —
// `GET /v3/webhooks/event-types` lists them — and we POST each one as it happens,
// retrying on failure. Polling `GET /v3/messages/{id}` works and does not scale.
//
// **Verify the signature.** Every delivery is signed with your endpoint's secret;
// an unverified endpoint is one anybody can post to. `rotate-secret` replaces it,
// `test` sends a specimen event, and `GET /v3/webhooks/{id}/events` shows what we
// tried to deliver and what your endpoint answered — which is the first place to
// look when something appears to be missing.
//
// WebhookService contains methods and other services that help with interacting
// with the Sent API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWebhookService] method instead.
type WebhookService struct {
	Options []option.RequestOption
}

// NewWebhookService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewWebhookService(opts ...option.RequestOption) (r WebhookService) {
	r = WebhookService{}
	r.Options = opts
	return
}

// Creates a new webhook endpoint for the authenticated customer. Deliveries are
// signed with the webhook-id, webhook-timestamp and webhook-signature headers and
// retried on a fixed schedule. sender_profile, retry_count and timeout_seconds are
// accepted and ignored; an organization's webhook reaches its sender profiles
// through is_inheritable.
func (r *WebhookService) New(ctx context.Context, params WebhookNewParams, opts ...option.RequestOption) (res *APIResponseWebhook, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "v3/webhooks"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Retrieves a single webhook by ID for the authenticated customer.
func (r *WebhookService) Get(ctx context.Context, id string, query WebhookGetParams, opts ...option.RequestOption) (res *APIResponseWebhook, err error) {
	if !param.IsOmitted(query.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", query.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/webhooks/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates an existing webhook for the authenticated customer. sender_profile,
// retry_count and timeout_seconds are accepted and ignored: a webhook reaches
// sender profiles through is_inheritable, and deliveries are retried on a fixed
// schedule.
func (r *WebhookService) Update(ctx context.Context, id string, params WebhookUpdateParams, opts ...option.RequestOption) (res *APIResponseWebhook, err error) {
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
	path := fmt.Sprintf("v3/webhooks/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Retrieves a paginated list of webhooks for the authenticated customer.
func (r *WebhookService) List(ctx context.Context, params WebhookListParams, opts ...option.RequestOption) (res *pagination.WebhooksPage[WebhookResponse], err error) {
	var raw *http.Response
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v3/webhooks"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Retrieves a paginated list of webhooks for the authenticated customer.
func (r *WebhookService) ListAutoPaging(ctx context.Context, params WebhookListParams, opts ...option.RequestOption) *pagination.WebhooksPageAutoPager[WebhookResponse] {
	return pagination.NewWebhooksPageAutoPager(r.List(ctx, params, opts...))
}

// Deletes a webhook you own. Omit the body for a live deletion. Set
// `sandbox: true` in an application/json body or use `?sandbox=true` to simulate.
// True in either place prevents deletion and returns 204 with `X-Sandbox: true`.
// Malformed JSON, unsupported body types and invalid or repeated sandbox query
// values are refused. Inherited webhooks return 409 CONFLICT_016. Use the owning
// organization's credentials.
func (r *WebhookService) Delete(ctx context.Context, id string, params WebhookDeleteParams, opts ...option.RequestOption) (err error) {
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("v3/webhooks/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, params, nil, opts...)
	return err
}

// Retrieves all available webhook event types that can be subscribed to.
func (r *WebhookService) ListEventTypes(ctx context.Context, query WebhookListEventTypesParams, opts ...option.RequestOption) (res *APIResponseOfWebhookEventTypesList, err error) {
	if !param.IsOmitted(query.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", query.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "v3/webhooks/event-types"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Pages through a window of up to 1,000 delivery events. Totals and `has_more`
// refer to that window. `event_data` can be null if the payload is no longer
// available. For an inheritable webhook, the organization can distinguish profiles
// by `payload.account_id`. Each profile sees only its own events.
func (r *WebhookService) ListEvents(ctx context.Context, id string, params WebhookListEventsParams, opts ...option.RequestOption) (res *pagination.WebhookEventsPage[WebhookDelivery], err error) {
	var raw *http.Response
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/webhooks/%s/events", id)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Pages through a window of up to 1,000 delivery events. Totals and `has_more`
// refer to that window. `event_data` can be null if the payload is no longer
// available. For an inheritable webhook, the organization can distinguish profiles
// by `payload.account_id`. Each profile sees only its own events.
func (r *WebhookService) ListEventsAutoPaging(ctx context.Context, id string, params WebhookListEventsParams, opts ...option.RequestOption) *pagination.WebhookEventsPageAutoPager[WebhookDelivery] {
	return pagination.NewWebhookEventsPageAutoPager(r.ListEvents(ctx, id, params, opts...))
}

// Generates a new signing secret for a webhook you own. Update your receiver
// promptly and allow both secrets during the transition. Inherited webhooks return
// 409 CONFLICT_016. Use the owning organization's credentials.
func (r *WebhookService) RotateSecret(ctx context.Context, id string, params WebhookRotateSecretParams, opts ...option.RequestOption) (res *APIResponseOfWebhookSecret, err error) {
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
	path := fmt.Sprintf("v3/webhooks/%s/rotate-secret", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Sends a test event to the specified webhook endpoint to verify connectivity. A
// version 1 webhook is tested at once and the answer says whether it was
// delivered; a version 2 webhook's test is queued and delivered right after, and
// the answer says it was queued.
func (r *WebhookService) Test(ctx context.Context, id string, params WebhookTestParams, opts ...option.RequestOption) (res *APIResponseOfWebhookTest, err error) {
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
	path := fmt.Sprintf("v3/webhooks/%s/test", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Activates or deactivates a webhook you own. Inherited webhooks return 409
// CONFLICT_016. Use the owning organization's credentials.
func (r *WebhookService) ToggleStatus(ctx context.Context, id string, params WebhookToggleStatusParams, opts ...option.RequestOption) (res *APIResponseWebhook, err error) {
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
	path := fmt.Sprintf("v3/webhooks/%s/toggle-status", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// The envelope Sent POSTs to a subscribed webhook endpoint. Every event shares
// this shape and varies only in Payload.
type AgentEvent struct {
	// The specific event within the family, for example message.delivered,
	// message.received or contact.opt_out. Absent on events that have no subtype, so
	// treat it as optional.
	Event string `json:"event" api:"nullable"`
	// The event family, for example message, templates or contact. Route on this
	// first, then on event for the specific change.
	Field string `json:"field"`
	// Body of an agent.\* webhook (Sent Agents). The event is the agent service's own
	// record, forwarded without renaming: EventId is its id, so a subscriber can
	// dedupe a redelivery.
	Payload AgentEventPayload `json:"payload" api:"nullable"`
	// Groups every delivery that came from one action, so a subscriber can batch
	// without the feed having to send an aggregate event that averages several states.
	// Omitted on families that do not set it.
	RequestID string `json:"request_id" api:"nullable"`
	// When Sent emitted the event, in UTC (yyyy-MM-ddTHH:mm:ssZ). This is the emission
	// time, not the time the underlying change happened. Use the timestamp inside the
	// payload for the latter.
	Timestamp string `json:"timestamp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		Field       respjson.Field
		Payload     respjson.Field
		RequestID   respjson.Field
		Timestamp   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Body of an agent.\* webhook (Sent Agents). The event is the agent service's own
// record, forwarded without renaming: EventId is its id, so a subscriber can
// dedupe a redelivery.
type AgentEventPayload struct {
	// The agent service's event id. The same event is never delivered under two ids.
	EventID string `json:"event_id" api:"required"`
	// When the agent service recorded it, UTC, to the millisecond.
	OccurredAt string `json:"occurred_at" api:"required"`
	// The sender profile the agent runs on.
	AccountID string `json:"account_id" format:"uuid"`
	// Who caused it: system, the agent service's customer, or an approver.
	Actor string `json:"actor" api:"nullable"`
	// The agent.
	AgentID string `json:"agent_id"`
	// The agent's name, as it is listed. Absent for an agent services no longer holds.
	AgentName string `json:"agent_name" api:"nullable"`
	// The version of the agent the event is of: the one its conversation runs, or the
	// active one for an event of the agent itself. Absent when the agent service does
	// not say it.
	AgentVersion int64 `json:"agent_version" api:"nullable"`
	// The contact of that conversation; absent on agent-level events.
	ContactID string `json:"contact_id" api:"nullable"`
	// The contact's phone number, in E.164, so a receiver knows who the event is about
	// without asking for the contact. Read from the account's contacts as the webhook
	// is built: the agent service's own record names a contact by id only. Absent on
	// agent-level events, and for a contact the account no longer holds.
	ContactPhoneNumber string `json:"contact_phone_number" api:"nullable"`
	// Event fields. For a pending plan decision with an ID, Sent can add the
	// decision's reasoning.
	Data any `json:"data"`
	// The conversation (agent × contact) the event belongs to; absent on agent-level
	// events.
	InstanceID string `json:"instance_id" api:"nullable"`
	// Where the event stands among the agent's events: a number that grows with each,
	// so two events of the same second are put in order by it. Not a count: there are
	// gaps between an agent's own. Absent from an agent service that does not say it.
	Sequence int64 `json:"sequence" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EventID            respjson.Field
		OccurredAt         respjson.Field
		AccountID          respjson.Field
		Actor              respjson.Field
		AgentID            respjson.Field
		AgentName          respjson.Field
		AgentVersion       respjson.Field
		ContactID          respjson.Field
		ContactPhoneNumber respjson.Field
		Data               respjson.Field
		InstanceID         respjson.Field
		Sequence           respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentEventPayload) RawJSON() string { return r.JSON.raw }
func (r *AgentEventPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request and response metadata
type APIMeta struct {
	// Unique identifier for this request (for tracing and support)
	RequestID string `json:"request_id"`
	// Server timestamp when the response was generated
	Timestamp time.Time `json:"timestamp" format:"date-time"`
	// API version used for this request
	Version string `json:"version"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RequestID   respjson.Field
		Timestamp   respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APIMeta) RawJSON() string { return r.JSON.raw }
func (r *APIMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfWebhookEventTypesList struct {
	// The webhook event types a customer can subscribe to.
	Data WebhookEventTypesList `json:"data" api:"nullable"`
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
func (r APIResponseOfWebhookEventTypesList) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfWebhookEventTypesList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfWebhookEventsList struct {
	// A paginated list of webhook delivery records.
	Data WebhookEventsList `json:"data" api:"nullable"`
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
func (r APIResponseOfWebhookEventsList) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfWebhookEventsList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfWebhookSecret struct {
	// The response data (null if error)
	Data WebhookSecret `json:"data" api:"nullable"`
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
func (r APIResponseOfWebhookSecret) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfWebhookSecret) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfWebhookTest struct {
	// The response data (null if error)
	Data WebhookTest `json:"data" api:"nullable"`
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
func (r APIResponseOfWebhookTest) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfWebhookTest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfWebhooksList struct {
	// A paginated list of webhooks.
	Data WebhooksList `json:"data" api:"nullable"`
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
func (r APIResponseOfWebhooksList) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfWebhooksList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseWebhook struct {
	// The response data (null if error)
	Data WebhookResponse `json:"data" api:"nullable"`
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
func (r APIResponseWebhook) RawJSON() string { return r.JSON.raw }
func (r *APIResponseWebhook) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The envelope Sent POSTs to a subscribed webhook endpoint. Every event shares
// this shape and varies only in Payload.
type CallEvent struct {
	// The specific event within the family, for example message.delivered,
	// message.received or contact.opt_out. Absent on events that have no subtype, so
	// treat it as optional.
	Event string `json:"event" api:"nullable"`
	// The event family, for example message, templates or contact. Route on this
	// first, then on event for the specific change.
	Field string `json:"field"`
	// Body of a call.initiated, call.answered, call.agent_connected, call.completed,
	// call.failed or call.recording_ready event. Which of them occurred is the
	// envelope's event.
	//
	// Shaped like the message, inbound, template and channel payloads: account_id
	// names the account the event is about, channel names the channel, and updated_at
	// is when the change happened on the call, in the same yyyy-MM-ddTHH:mm:ssZ form.
	// Every event says how the call is handled in mode, and an agent call names its
	// agent in agent_id. duration_seconds and price are added on call.completed,
	// reason on call.failed and recording_id on call.recording_ready; each is omitted
	// rather than sent as null when it does not apply.
	//
	// Casing is snake_case because these ride the same webhook stream customers
	// already parse message_id from; the question/answer contract is a separate
	// surface and stays camelCase. Nothing here is provider-shaped: no provider call
	// id, no namespaced identity.
	Payload CallEventPayload `json:"payload" api:"nullable"`
	// Groups every delivery that came from one action, so a subscriber can batch
	// without the feed having to send an aggregate event that averages several states.
	// Omitted on families that do not set it.
	RequestID string `json:"request_id" api:"nullable"`
	// When Sent emitted the event, in UTC (yyyy-MM-ddTHH:mm:ssZ). This is the emission
	// time, not the time the underlying change happened. Use the timestamp inside the
	// payload for the latter.
	Timestamp string `json:"timestamp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		Field       respjson.Field
		Payload     respjson.Field
		RequestID   respjson.Field
		Timestamp   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallEvent) RawJSON() string { return r.JSON.raw }
func (r *CallEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Body of a call.initiated, call.answered, call.agent_connected, call.completed,
// call.failed or call.recording_ready event. Which of them occurred is the
// envelope's event.
//
// Shaped like the message, inbound, template and channel payloads: account_id
// names the account the event is about, channel names the channel, and updated_at
// is when the change happened on the call, in the same yyyy-MM-ddTHH:mm:ssZ form.
// Every event says how the call is handled in mode, and an agent call names its
// agent in agent_id. duration_seconds and price are added on call.completed,
// reason on call.failed and recording_id on call.recording_ready; each is omitted
// rather than sent as null when it does not apply.
//
// Casing is snake_case because these ride the same webhook stream customers
// already parse message_id from; the question/answer contract is a separate
// surface and stays camelCase. Nothing here is provider-shaped: no provider call
// id, no namespaced identity.
type CallEventPayload struct {
	// Sent's call id, the same one the customer saw on the first question.
	CallID string `json:"call_id" api:"required"`
	// The account the call belongs to: the key's own customer, or the sender profile
	// it acted as.
	AccountID string `json:"account_id" format:"uuid"`
	// The voice agent that answers the call, agent\_…. Only on an agent call.
	AgentID string `json:"agent_id" api:"nullable"`
	// Always voice.
	Channel string `json:"channel"`
	// The currency of price: always USD. Sent with price and omitted without it.
	Currency string `json:"currency" api:"nullable"`
	// How long the call lasted. Only on call.completed.
	DurationSeconds int64 `json:"duration_seconds" api:"nullable"`
	// inapp, a call routed by the number's callback URL, or agent, a call one of the
	// account's voice agents answers. The same value GET /v3/voice/calls returns.
	Mode string `json:"mode"`
	// The customer number that owns the call, in E.164 format.
	Number string `json:"number"`
	// What the call was charged. Only on call.completed, and omitted there until
	// billing has recorded the charge.
	Price float64 `json:"price" api:"nullable" format:"decimal"`
	// The machine-readable reason the call did not complete. Only on call.failed, and
	// omitted when no reason was recorded.
	Reason string `json:"reason" api:"nullable"`
	// The recording that became available, the same id GET
	// /v3/voice/calls/{id}/recordings lists it under. Only on call.recording_ready,
	// which is sent once per recording.
	RecordingID string `json:"recording_id" api:"nullable" format:"uuid"`
	// When the change happened on the call, as opposed to when the event was emitted.
	UpdatedAt string `json:"updated_at"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallID          respjson.Field
		AccountID       respjson.Field
		AgentID         respjson.Field
		Channel         respjson.Field
		Currency        respjson.Field
		DurationSeconds respjson.Field
		Mode            respjson.Field
		Number          respjson.Field
		Price           respjson.Field
		Reason          respjson.Field
		RecordingID     respjson.Field
		UpdatedAt       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallEventPayload) RawJSON() string { return r.JSON.raw }
func (r *CallEventPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The envelope Sent POSTs to a subscribed webhook endpoint. Every event shares
// this shape and varies only in Payload.
type ChannelEvent struct {
	// The specific event within the family, for example message.delivered,
	// message.received or contact.opt_out. Absent on events that have no subtype, so
	// treat it as optional.
	Event string `json:"event" api:"nullable"`
	// The event family, for example message, templates or contact. Route on this
	// first, then on event for the specific change.
	Field string `json:"field"`
	// Body of a channel event: where one of the customer's channels stands in
	// provisioning and compliance. Delivered when a milestone moves — a registration
	// filed, a verdict returned, a resubmission asked for, a sender gone live — so a
	// customer's own onboarding UI does not have to poll GET /v3/channels.
	//
	// The subject is one item, never the account. A customer's "SMS channel" has no
	// status; a market does. Country, NumberType and SenderValue name which one, so a
	// customer terminating only to Kosovo never receives an event about US 10DLC.
	//
	// Status is the stable half of the contract. It is the same five-value set GET
	// /v3/channels publishes, computed through the same code, so an event and a read
	// of the same market cannot disagree. A subscriber that reads nothing but the
	// status and the subject fields is a correct subscriber. The sub-type on the
	// envelope names the specific milestone and is additive — that vocabulary comes
	// from registries and carriers, which are parties Sent does not control.
	//
	// Status means provisioning and compliance are complete, not that a send will
	// succeed right now. An account can be suspended, or a destination blocked by a
	// routing rule, without either showing up here. Those are separate surfaces and
	// deliberately not modelled on this payload.
	Payload ChannelEventPayload `json:"payload" api:"nullable"`
	// Groups every delivery that came from one action, so a subscriber can batch
	// without the feed having to send an aggregate event that averages several states.
	// Omitted on families that do not set it.
	RequestID string `json:"request_id" api:"nullable"`
	// When Sent emitted the event, in UTC (yyyy-MM-ddTHH:mm:ssZ). This is the emission
	// time, not the time the underlying change happened. Use the timestamp inside the
	// payload for the latter.
	Timestamp string `json:"timestamp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		Field       respjson.Field
		Payload     respjson.Field
		RequestID   respjson.Field
		Timestamp   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelEvent) RawJSON() string { return r.JSON.raw }
func (r *ChannelEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Body of a channel event: where one of the customer's channels stands in
// provisioning and compliance. Delivered when a milestone moves — a registration
// filed, a verdict returned, a resubmission asked for, a sender gone live — so a
// customer's own onboarding UI does not have to poll GET /v3/channels.
//
// The subject is one item, never the account. A customer's "SMS channel" has no
// status; a market does. Country, NumberType and SenderValue name which one, so a
// customer terminating only to Kosovo never receives an event about US 10DLC.
//
// Status is the stable half of the contract. It is the same five-value set GET
// /v3/channels publishes, computed through the same code, so an event and a read
// of the same market cannot disagree. A subscriber that reads nothing but the
// status and the subject fields is a correct subscriber. The sub-type on the
// envelope names the specific milestone and is additive — that vocabulary comes
// from registries and carriers, which are parties Sent does not control.
//
// Status means provisioning and compliance are complete, not that a send will
// succeed right now. An account can be suspended, or a destination blocked by a
// routing rule, without either showing up here. Those are separate surfaces and
// deliberately not modelled on this payload.
type ChannelEventPayload struct {
	// ISO 3166-1 alpha-2 destination, e.g. XK. An empty string means the source
	// supplied no country, which can occur on rejection, deactivation and WhatsApp
	// events.
	Country string `json:"country" api:"required"`
	// The account whose market this is, named as on every other family. When an
	// organization receives an event for one of its sender profiles this is the
	// profile, so a reseller compares it with its own id and anything different is one
	// of its profiles. Matches customer_id on GET /v3/channels and the sender
	// profile's id. Together with channel, country, and number_type, it identifies the
	// market.
	AccountID string `json:"account_id" format:"uuid"`
	// The channel this market belongs to: sms, whatsapp, or rcs. Never sent — that
	// value belongs to message events, where it names the smart-routing brand rather
	// than a channel that can be provisioned.
	Channel string `json:"channel"`
	// What a market has been given: the identity it registers under, its programme,
	// and any documents attached.
	//
	// What it does not carry is what the market asks for. That is the subject of GET
	// /v3/compliance/requirements, and it is the same answer for every caller — a
	// description of what a compliance regime wants, not a record of one customer's
	// progress through it. It was reported here as well for a while, which put the
	// same array in six response shapes and left a caller deciding which of two
	// sources to believe.
	//
	// Present on a list read for markets that register (carrying brand and campaign),
	// but with documents absent — documents are not fetched for a list, because a
	// catalog lookup and a document read per market would multiply across a page.
	// Absent documents is distinct from an empty list: absent says they were not
	// fetched; empty says the market has been given none. The parent object is null
	// only when the market registers with nobody and compliance was not computed —
	// nothing to show at all.
	Compliance SuppliedCompliance `json:"compliance" api:"nullable"`
	// The kind of sender the market uses, for example TEN_DLC, LOCAL, or ALPHANUMERIC.
	// Omitted when the subject has no sender type of its own.
	NumberType string `json:"number_type" api:"nullable"`
	// Why the market reached this state, as a sentence to show a person: the specific
	// explanation when one was given (a correction explained, a campaign lapse),
	// otherwise what reason_code means for this market. WhatsApp includes a reason
	// only when one was supplied. Use the code when available.
	Reason string `json:"reason" api:"nullable"`
	// Why the market is not ACTIVE, as a stable code: an ErrorCodes CHANNEL_xxx value
	// such as CHANNEL_001 (something you owe) or CHANNEL_002 (a correction was
	// requested). The same code the channels resource reports for the market. Switch
	// on this rather than on reason. Omitted while ACTIVE and on WhatsApp events.
	ReasonCode string `json:"reason_code" api:"nullable"`
	// The sender itself — a number in E.164, or an alphanumeric sender ID.
	//
	// Always present, and null until a sender exists. The key is on every delivery so
	// a subscriber reads one shape rather than branching on whether the field arrived
	// — the same choice template_id makes on the message payload.
	//
	// It can carry a value at any point in the lifecycle, not only once the market is
	// live: a number ordered and not yet active at the carrier is already known during
	// PROVISIONING, and an alphanumeric sender the customer chose themselves is known
	// before anything is filed. It is null while the market is still waiting on a
	// number, which for a US 10DLC registration is every event up to
	// channel.activated.
	SenderValue string `json:"sender_value" api:"nullable"`
	// Where the market stands: PENDING_REVIEW, ACTION_NEEDED, PROVISIONING, ACTIVE or
	// INACTIVE. PENDING_REVIEW means a registry or a carrier holds it and the wait is
	// theirs; ACTION_NEEDED means it is yours; PROVISIONING means the verdict is in
	// and Sent is acquiring the sender; INACTIVE means it had a working sender and no
	// longer does.
	//
	// Each event name is the transition into one of these, but the two are separate
	// fields and may legitimately differ. A resubmission filed against a market whose
	// sender is already live is channel.submitted carrying ACTIVE: a correction is
	// with the registry and the sender keeps working. Read both.
	Status string `json:"status"`
	// When the transition happened, in UTC (yyyy-MM-ddTHH:mm:ssZ).
	UpdatedAt string `json:"updated_at"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Country     respjson.Field
		AccountID   respjson.Field
		Channel     respjson.Field
		Compliance  respjson.Field
		NumberType  respjson.Field
		Reason      respjson.Field
		ReasonCode  respjson.Field
		SenderValue respjson.Field
		Status      respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelEventPayload) RawJSON() string { return r.JSON.raw }
func (r *ChannelEventPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The envelope Sent POSTs to a subscribed webhook endpoint. Every event shares
// this shape and varies only in Payload.
type ContactEvent struct {
	// The specific event within the family, for example message.delivered,
	// message.received or contact.opt_out. Absent on events that have no subtype, so
	// treat it as optional.
	Event string `json:"event" api:"nullable"`
	// The event family, for example message, templates or contact. Route on this
	// first, then on event for the specific change.
	Field string `json:"field"`
	// Body of a contact.opt_in, contact.opt_out, contact.help or
	// contact.custom_keyword event. Delivered when a contact signals a consent change,
	// asks for help, or sends one of your own auto-reply keywords.
	//
	// These events state the signal outright, so you do not have to recognise keywords
	// in the text of a message.received event. They also cover cases that produce no
	// inbound message at all, such as a network handling an opt-out on your behalf.
	//
	// Two of the four change consent and two do not: contact.help and
	// contact.custom_keyword report the state the contact already had. Read opt_out
	// for the state and the envelope's event for what happened, rather than inferring
	// one from the other.
	//
	// Fields are ordered identity → resulting state → provenance → join keys. The two
	// parties are from and to. Note that the message family has not moved to those
	// names yet — message.received still calls the same two parties inbound_number and
	// outbound_number. Nothing here restates the envelope: which signal occurred is
	// the envelope's event, and when it was emitted is its timestamp. Retries carry
	// the same X-Webhook-Event-ID header, which is what to deduplicate on.
	Payload ContactEventPayload `json:"payload" api:"nullable"`
	// Groups every delivery that came from one action, so a subscriber can batch
	// without the feed having to send an aggregate event that averages several states.
	// Omitted on families that do not set it.
	RequestID string `json:"request_id" api:"nullable"`
	// When Sent emitted the event, in UTC (yyyy-MM-ddTHH:mm:ssZ). This is the emission
	// time, not the time the underlying change happened. Use the timestamp inside the
	// payload for the latter.
	Timestamp string `json:"timestamp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		Field       respjson.Field
		Payload     respjson.Field
		RequestID   respjson.Field
		Timestamp   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactEvent) RawJSON() string { return r.JSON.raw }
func (r *ContactEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Body of a contact.opt_in, contact.opt_out, contact.help or
// contact.custom_keyword event. Delivered when a contact signals a consent change,
// asks for help, or sends one of your own auto-reply keywords.
//
// These events state the signal outright, so you do not have to recognise keywords
// in the text of a message.received event. They also cover cases that produce no
// inbound message at all, such as a network handling an opt-out on your behalf.
//
// Two of the four change consent and two do not: contact.help and
// contact.custom_keyword report the state the contact already had. Read opt_out
// for the state and the envelope's event for what happened, rather than inferring
// one from the other.
//
// Fields are ordered identity → resulting state → provenance → join keys. The two
// parties are from and to. Note that the message family has not moved to those
// names yet — message.received still calls the same two parties inbound_number and
// outbound_number. Nothing here restates the envelope: which signal occurred is
// the envelope's event, and when it was emitted is its timestamp. Retries carry
// the same X-Webhook-Event-ID header, which is what to deduplicate on.
type ContactEventPayload struct {
	// Whether the contact is opted out after this signal — the state to write to your
	// own record. Same meaning as opt_out on the contact resource. On contact.help and
	// contact.custom_keyword this reports the contact's existing state, which neither
	// changes.
	//
	// Two signals from the same contact can arrive out of order, because each one is
	// queued on its own rather than against the contact. Compare the envelope's
	// timestamp before you overwrite a newer state with an older one. That timestamp
	// is second-precision, so treat two signals stamped in the same second as
	// unordered and read the contact resource to settle them.
	OptOut bool `json:"opt_out" api:"required"`
	// How the signal reached us. INBOUND_KEYWORD means the contact sent a message
	// whose text matched one of the keywords; PROVIDER_SIGNAL means the network
	// reported it; AGENT means a Sent agent opted the contact out. A provider signal
	// usually carries no message_id or text, so read both for null rather than
	// inferring them from this field.
	Source string `json:"source" api:"required"`
	// The account the contact belongs to. Present so one endpoint can serve several
	// accounts.
	AccountID string `json:"account_id" format:"uuid"`
	// The RCS agent the signal reached, when it reached one.
	//
	// Omitted entirely on channels that have no agent, rather than sent as null — an
	// SMS or WhatsApp payload does not carry this key at all. On RCS, To is null. An
	// agent-triggered opt-out can also omit the RCS agent ID.
	AgentID string `json:"agent_id" api:"nullable"`
	// The channel the signal arrived on, for example sms or whatsapp.
	Channel string `json:"channel"`
	// The contact who raised the signal. Always populated, including for contact.help
	// or contact.custom_keyword from a number you have not messaged before — the
	// contact is created if it does not exist yet, so this identifier is always
	// resolvable against the contacts API.
	ContactID string `json:"contact_id" format:"uuid"`
	// The contact's number, in E.164 format with the leading + — who raised the
	// signal. The same party message.received publishes as inbound_number.
	From string `json:"from"`
	// The inbound message that carried the signal, matching message_id on the
	// corresponding message.received event so the two can be joined.
	//
	// Sent as null when the signal did not arrive as a message — for example when a
	// network processed an opt-out on your behalf — and also when the message belongs
	// to a different account than this event, which can happen on a shared WhatsApp
	// number. The field is always present, so read it and check for null rather than
	// checking whether the key exists.
	MessageID string `json:"message_id" api:"nullable" format:"uuid"`
	// The auto-reply template whose keyword the contact matched, joinable against the
	// templates API.
	//
	// This is what identifies which signal arrived on contact.custom_keyword: every
	// custom template reports the same event name, so the event alone cannot tell your
	// booking keyword from your opening-hours one. One template holds as many keywords
	// as you configured, so this is steadier to switch on than text.
	//
	// Populated on the compliance sub-types too, where it names the template that
	// replied. Sent as null when no template was involved — a network-reported opt-out
	// matches no keyword. The field is always present, so read it and check for null.
	TemplateID string `json:"template_id" api:"nullable" format:"uuid"`
	// The text the contact sent, for example STOP or UNSUBSCRIBE. Sent as null when
	// the signal did not arrive as text. The field is always present, so read it and
	// check for null rather than checking whether the key exists.
	Text string `json:"text" api:"nullable"`
	// The number of yours that received the signal, in E.164 format with the leading
	// +. Tells a multi-number account which of its senders the contact acted on, which
	// nothing else on this payload answers.
	//
	// This is your number, not the contact's. That is the opposite of what to means on
	// POST /v3/messages, where it is the list of recipients you are sending to. Reply
	// to From, not to this field, or the message goes back to yourself.
	//
	// Sent as null when the signal did not arrive at a number of yours — an RCS signal
	// terminates at an agent rather than a number, and a provider-reported opt-out may
	// name no receiving number at all. The field is always present, so read it and
	// check for null rather than checking whether the key exists.
	To string `json:"to" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OptOut      respjson.Field
		Source      respjson.Field
		AccountID   respjson.Field
		AgentID     respjson.Field
		Channel     respjson.Field
		ContactID   respjson.Field
		From        respjson.Field
		MessageID   respjson.Field
		TemplateID  respjson.Field
		Text        respjson.Field
		To          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactEventPayload) RawJSON() string { return r.JSON.raw }
func (r *ContactEventPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Error information
type ErrorDetail struct {
	// Machine-readable error code (e.g., "RESOURCE_001")
	Code string `json:"code"`
	// Additional validation error details (field-level errors)
	Details map[string][]string `json:"details" api:"nullable"`
	// URL to documentation about this error
	DocURL string `json:"doc_url" api:"nullable"`
	// Human-readable error message
	Message string `json:"message"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Details     respjson.Field
		DocURL      respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ErrorDetail) RawJSON() string { return r.JSON.raw }
func (r *ErrorDetail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One attachment on an inbound message.
type InboundMedia struct {
	// SHA-256 of the file as the carrier declared it, when it declares one. Verify
	// what you download against this — sent.dm never reads the bytes, so it is the
	// only integrity signal available.
	HashSha256 string `json:"hash_sha256" api:"nullable"`
	// Content type as the carrier reported it, for example image/jpeg.
	MimeType string `json:"mime_type" api:"nullable"`
	// Size in bytes as the carrier declared it. Absent when it declared none.
	SizeBytes int64 `json:"size_bytes" api:"nullable"`
	// Where the carrier hosts the attachment.
	//
	// This link expires and is not authenticated. sent.dm relays it rather than
	// copying the file, so how long it stays fetchable is the carrier's decision and
	// differs between them — assume days, not months. Anyone holding the URL can fetch
	// it until it lapses. Copy the file on receipt if you need it to outlive that
	// window; do not store this URL as a permanent reference.
	URL string `json:"url" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		HashSha256  respjson.Field
		MimeType    respjson.Field
		SizeBytes   respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InboundMedia) RawJSON() string { return r.JSON.raw }
func (r *InboundMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The envelope Sent POSTs to a subscribed webhook endpoint. Every event shares
// this shape and varies only in Payload.
type InboundMessageEvent struct {
	// The specific event within the family, for example message.delivered,
	// message.received or contact.opt_out. Absent on events that have no subtype, so
	// treat it as optional.
	Event string `json:"event" api:"nullable"`
	// The event family, for example message, templates or contact. Route on this
	// first, then on event for the specific change.
	Field string `json:"field"`
	// Body of a message.received event. Delivered when a contact messages one of your
	// numbers.
	Payload InboundMessageEventPayload `json:"payload" api:"nullable"`
	// Groups every delivery that came from one action, so a subscriber can batch
	// without the feed having to send an aggregate event that averages several states.
	// Omitted on families that do not set it.
	RequestID string `json:"request_id" api:"nullable"`
	// When Sent emitted the event, in UTC (yyyy-MM-ddTHH:mm:ssZ). This is the emission
	// time, not the time the underlying change happened. Use the timestamp inside the
	// payload for the latter.
	Timestamp string `json:"timestamp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		Field       respjson.Field
		Payload     respjson.Field
		RequestID   respjson.Field
		Timestamp   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InboundMessageEvent) RawJSON() string { return r.JSON.raw }
func (r *InboundMessageEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Body of a message.received event. Delivered when a contact messages one of your
// numbers.
type InboundMessageEventPayload struct {
	// The contact's number in E.164 format, meaning the number the message came from.
	InboundNumber string `json:"inbound_number" api:"required"`
	// When the message was received, in UTC (yyyy-MM-ddTHH:mm:ssZ).
	ReceivedAt string `json:"received_at" api:"required"`
	// The account the message belongs to.
	AccountID string `json:"account_id" format:"uuid"`
	// The channel the message arrived on, for example sms or mms.
	Channel string `json:"channel"`
	// The currency of price: always USD. Sent with price and omitted without it.
	Currency string `json:"currency" api:"nullable"`
	// The answers to a WhatsApp Flow and the message whose Flow was submitted.
	FlowResponse InboundMessageEventPayloadFlowResponse `json:"flow_response" api:"nullable"`
	// Attachments the contact sent, present only on channels that carry them (mms
	// today) and omitted otherwise. Some inbound MMS routes forward text only: their
	// attachments are unavailable both here and on the stored message.
	//
	// Each url points at the carrier's own copy of the file — sent.dm records where
	// the attachment is, not the attachment itself. The link is unauthenticated and
	// expires on the carrier's schedule, which differs between them: assume days, not
	// months. Download what you need on receipt; re-reading the message through GET
	// /v3/messages/{id} returns the same stored link, not a fresh one, so once it
	// lapses the entry remains with whatever the carrier declared about the file but
	// the file is no longer reachable.
	Media []InboundMedia `json:"media" api:"nullable"`
	// The inbound message.
	MessageID string `json:"message_id" format:"uuid"`
	// Your number in E.164 format, meaning the number the message was addressed to.
	OutboundNumber string `json:"outbound_number"`
	// What receiving this message was charged, in USD. Omitted when it cost nothing.
	Price float64 `json:"price" api:"nullable" format:"decimal"`
	// The ad the contact tapped to start the conversation, present only on whatsapp
	// messages sent from a Click to WhatsApp ad and omitted entirely otherwise.
	//
	// This is Meta's referral object passed through unchanged, with Meta's field names
	// and nesting: source_url, source_id, source_type, headline, body, media_type,
	// image_url (image ads), video_url and thumbnail_url (video ads), ctwa_clid and
	// welcome_message.text. Which fields appear is Meta's decision: ctwa_clid in
	// particular is not sent for ads shown in WhatsApp Status, so treat every field as
	// optional.
	Referral any `json:"referral" api:"nullable"`
	// The segments Price was charged for: always 1 for a received message. Omitted
	// with price.
	Segments int64 `json:"segments" api:"nullable"`
	// The Sent agent whose conversation this reply arrived in, when the contact is in
	// one, as on the messages it sent. Absent otherwise.
	SentAgentID string `json:"sent_agent_id" api:"nullable"`
	// The conversation (agent × contact) the reply belongs to, when it belongs to one.
	SentInstanceID string `json:"sent_instance_id" api:"nullable"`
	// The message body. Sent as null when the inbound message carried no text, for
	// example a media-only message. The field is always present, so read it and check
	// for null rather than checking whether the key exists.
	Text string `json:"text" api:"nullable"`
	// When the message was received, in UTC (yyyy-MM-ddTHH:mm:ssZ). Same value as
	// ReceivedAt, kept for envelope consistency with outbound events.
	UpdatedAt string `json:"updated_at"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InboundNumber  respjson.Field
		ReceivedAt     respjson.Field
		AccountID      respjson.Field
		Channel        respjson.Field
		Currency       respjson.Field
		FlowResponse   respjson.Field
		Media          respjson.Field
		MessageID      respjson.Field
		OutboundNumber respjson.Field
		Price          respjson.Field
		Referral       respjson.Field
		Segments       respjson.Field
		SentAgentID    respjson.Field
		SentInstanceID respjson.Field
		Text           respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InboundMessageEventPayload) RawJSON() string { return r.JSON.raw }
func (r *InboundMessageEventPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The answers to a WhatsApp Flow and the message whose Flow was submitted.
type InboundMessageEventPayloadFlowResponse struct {
	// The answers as WhatsApp returns them, keyed by the Flow's own field names.
	Answers any    `json:"answers"`
	FlowID  string `json:"flow_id" api:"nullable"`
	// The Sent message whose Flow was submitted; null when the reply names none this
	// account sent.
	InReplyTo  string `json:"in_reply_to" api:"nullable" format:"uuid"`
	TemplateID string `json:"template_id" api:"nullable" format:"uuid"`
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
func (r InboundMessageEventPayloadFlowResponse) RawJSON() string { return r.JSON.raw }
func (r *InboundMessageEventPayloadFlowResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The envelope Sent POSTs to a subscribed webhook endpoint. Every event shares
// this shape and varies only in Payload.
type LinkEvent struct {
	// The specific event within the family, for example message.delivered,
	// message.received or contact.opt_out. Absent on events that have no subtype, so
	// treat it as optional.
	Event string `json:"event" api:"nullable"`
	// The event family, for example message, templates or contact. Route on this
	// first, then on event for the specific change.
	Field string `json:"field"`
	// Body of a link event: something happened to a tracked link Sent published on the
	// customer's behalf. A link points either at a URL the customer supplied or at a
	// file Sent hosts for them; LinkKind says which. Delivered when an eligible
	// request is served, or when a published link reaches the end of its life.
	//
	// A click is a request, not a read receipt. link.clicked means the redirect was
	// served; link.downloaded means bytes went out. Neither proves a person saw
	// anything — messaging providers and link scanners fetch URLs on their own, which
	// is what TrafficClass exists to tell apart. Filter on it before reporting a
	// click-through rate; treat likely_human as a hint, never as delivery
	// confirmation.
	//
	// RecordId identifies the link; the X-Webhook-Event-ID header identifies the
	// delivery. One link is hit many times, so those are the two keys a subscriber
	// needs: group by the first, deduplicate on the second — exactly as on every other
	// family. The payload carries no event identifier of its own, for the same reason
	// none of the others do.
	//
	// Nothing here identifies the visitor. No IP address and no visitor token crosses
	// this boundary. Country, Device and Browser are coarse buckets derived at the
	// edge and are absent whenever the request did not supply enough to derive them.
	Payload LinkEventPayload `json:"payload" api:"nullable"`
	// Groups every delivery that came from one action, so a subscriber can batch
	// without the feed having to send an aggregate event that averages several states.
	// Omitted on families that do not set it.
	RequestID string `json:"request_id" api:"nullable"`
	// When Sent emitted the event, in UTC (yyyy-MM-ddTHH:mm:ssZ). This is the emission
	// time, not the time the underlying change happened. Use the timestamp inside the
	// payload for the latter.
	Timestamp string `json:"timestamp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		Field       respjson.Field
		Payload     respjson.Field
		RequestID   respjson.Field
		Timestamp   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkEvent) RawJSON() string { return r.JSON.raw }
func (r *LinkEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Body of a link event: something happened to a tracked link Sent published on the
// customer's behalf. A link points either at a URL the customer supplied or at a
// file Sent hosts for them; LinkKind says which. Delivered when an eligible
// request is served, or when a published link reaches the end of its life.
//
// A click is a request, not a read receipt. link.clicked means the redirect was
// served; link.downloaded means bytes went out. Neither proves a person saw
// anything — messaging providers and link scanners fetch URLs on their own, which
// is what TrafficClass exists to tell apart. Filter on it before reporting a
// click-through rate; treat likely_human as a hint, never as delivery
// confirmation.
//
// RecordId identifies the link; the X-Webhook-Event-ID header identifies the
// delivery. One link is hit many times, so those are the two keys a subscriber
// needs: group by the first, deduplicate on the second — exactly as on every other
// family. The payload carries no event identifier of its own, for the same reason
// none of the others do.
//
// Nothing here identifies the visitor. No IP address and no visitor token crosses
// this boundary. Country, Device and Browser are coarse buckets derived at the
// edge and are absent whenever the request did not supply enough to derive them.
type LinkEventPayload struct {
	// The link's public identifier — the eight-character code in the short URL, for
	// example A78B2BU0. Unique across both kinds, and never reused, so it is the
	// stable key to group one link's events by.
	RecordID string `json:"record_id" api:"required"`
	// Where the request appeared to come from, as an ISO 3166-1 alpha-2 code. Named
	// separately from the country on a channel event, which is a destination market
	// the customer registered for — this one is a property of a single visitor and is
	// absent when the edge could not resolve it.
	AccessCountry string `json:"access_country" api:"nullable"`
	// How the request was served, when the edge recorded it. Free text describing the
	// outcome — show it to a human rather than branching on it.
	AccessOutcome string `json:"access_outcome" api:"nullable"`
	// The requesting browser family, for example chrome or safari, or unknown. Derived
	// from the user agent.
	Browser string `json:"browser" api:"nullable"`
	// How many bytes were served, for a file access. A ranged request reports the
	// bytes in that range, not the size of the file, so several accesses of one file
	// can each report a part.
	BytesServed int64 `json:"bytes_served" api:"nullable"`
	// The channel the message carrying this link went out on: sms, whatsapp, or rcs.
	Channel string `json:"channel" api:"nullable"`
	// The organization the link belongs to. Always the parent account, never a sender
	// profile — read SenderProfileId for that.
	//
	// This family publishes the owner as an explicit pair rather than the single
	// account_id the other families use. The pair says which organization and which
	// profile without the subscriber deriving either, which is the trade: one more key
	// against not having to know that account_id silently becomes the profile when one
	// exists.
	CustomerID string `json:"customer_id" format:"uuid"`
	// The requesting device class: mobile, tablet, desktop or unknown. Derived from
	// the user agent.
	Device string `json:"device" api:"nullable"`
	// What the link points at: url for a destination the customer supplied, file for
	// media Sent hosts. Always present, and implied by the event — link.clicked is
	// always url and link.downloaded always file — but published as its own field so a
	// subscriber can branch on the kind without parsing the event name, the same
	// separation the channel family keeps between its event and its status.
	LinkKind string `json:"link_kind"`
	// The message the link was published in.
	//
	// The event can arrive before the message is readable through GET /v3/messages: a
	// provider may fetch a link within milliseconds of the send, and nothing here
	// waits for the message row. Retry the read rather than treating an unknown id as
	// an error.
	MessageID string `json:"message_id" api:"nullable" format:"uuid"`
	// When the access or lifecycle change actually happened, in UTC
	// (yyyy-MM-ddTHH:mm:ssZ). The envelope's timestamp is when Sent emitted the event;
	// this is when the thing occurred, and the two differ by the ingest delay.
	OccurredAt string `json:"occurred_at"`
	// The caller-supplied label tying this link back to a position in the message, for
	// example body:0 for the first link in the body. Present when the link was created
	// with one.
	ReferenceKey string `json:"reference_key" api:"nullable"`
	// The host of the page that linked here, when the request supplied one. The host
	// only — never a full referring URL.
	ReferrerHost string `json:"referrer_host" api:"nullable"`
	// The HTTP method of the request that was served, for an access event. Omitted on
	// link.expired and link.revoked, which describe no request.
	RequestMethod string `json:"request_method" api:"nullable"`
	// The sender profile that owns the link, or null when the organization owns it
	// directly. Always on the wire so a handler reads one shape rather than branching
	// on whether the key arrived.
	//
	// sender_profile_id, not profile_id: the API already publishes
	// messaging_profile_id and sending_phone_number_profile_id for provider-side
	// profiles, which are a different thing entirely. The unqualified name would read
	// as one of those.
	SenderProfileID string `json:"sender_profile_id" api:"nullable" format:"uuid"`
	// The HTTP status Sent answered the request with: 302 for a link, 200 or 206 for a
	// file. Omitted on lifecycle events.
	StatusCode int64 `json:"status_code" api:"nullable"`
	// A coarse guess at what made the request: likely_human, provider (a messaging
	// platform prefetching the link), bot, or unknown. Derived from the user agent, so
	// it is a hint for filtering noise rather than a fact to bill or report on.
	TrafficClass string `json:"traffic_class" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RecordID        respjson.Field
		AccessCountry   respjson.Field
		AccessOutcome   respjson.Field
		Browser         respjson.Field
		BytesServed     respjson.Field
		Channel         respjson.Field
		CustomerID      respjson.Field
		Device          respjson.Field
		LinkKind        respjson.Field
		MessageID       respjson.Field
		OccurredAt      respjson.Field
		ReferenceKey    respjson.Field
		ReferrerHost    respjson.Field
		RequestMethod   respjson.Field
		SenderProfileID respjson.Field
		StatusCode      respjson.Field
		TrafficClass    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkEventPayload) RawJSON() string { return r.JSON.raw }
func (r *LinkEventPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The envelope Sent POSTs to a subscribed webhook endpoint. Every event shares
// this shape and varies only in Payload.
type MessageEvent struct {
	// The specific event within the family, for example message.delivered,
	// message.received or contact.opt_out. Absent on events that have no subtype, so
	// treat it as optional.
	Event string `json:"event" api:"nullable"`
	// The event family, for example message, templates or contact. Route on this
	// first, then on event for the specific change.
	Field string `json:"field"`
	// Outbound lifecycle event or message charge. A positive inbound charge also
	// generates message.charged with status RECEIVED.
	Payload MessageEventPayload `json:"payload" api:"nullable"`
	// Groups every delivery that came from one action, so a subscriber can batch
	// without the feed having to send an aggregate event that averages several states.
	// Omitted on families that do not set it.
	RequestID string `json:"request_id" api:"nullable"`
	// When Sent emitted the event, in UTC (yyyy-MM-ddTHH:mm:ssZ). This is the emission
	// time, not the time the underlying change happened. Use the timestamp inside the
	// payload for the latter.
	Timestamp string `json:"timestamp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		Field       respjson.Field
		Payload     respjson.Field
		RequestID   respjson.Field
		Timestamp   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageEvent) RawJSON() string { return r.JSON.raw }
func (r *MessageEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outbound lifecycle event or message charge. A positive inbound charge also
// generates message.charged with status RECEIVED.
type MessageEventPayload struct {
	// The status the message just reached, for example SENT, DELIVERED, or FAILED.
	// Sent means dispatched and delivered means confirmed, so treat them as distinct
	// outcomes.
	MessageStatus string `json:"message_status" api:"required"`
	// The account the message belongs to.
	AccountID string `json:"account_id" format:"uuid"`
	// The agent attributed to the send, when the send was attributed to one.
	AgentID string `json:"agent_id" api:"nullable"`
	// The rendered message body, as plain text. Sent as null when we aren't asserting
	// a body for this event. The field is always present, so read it and check for
	// null rather than checking whether the key exists. Truncated to 3072 characters.
	Body string `json:"body" api:"nullable"`
	// The channel the message went out on, for example sms or whatsapp. A message that
	// falls back to another channel reports the channel actually used.
	Channel string `json:"channel"`
	// message.charged only: the charge this event reports, stable across a redelivery
	// of it. A message can be charged more than once (a carrier-reported failure, then
	// the delivery of the attempt it was rerouted to), and each charge is its own
	// event with its own charge_id. Omitted on every other sub-type.
	ChargeID string `json:"charge_id" api:"nullable" format:"uuid"`
	// The currency of price: always USD. Sent with price and omitted without it.
	Currency string `json:"currency" api:"nullable"`
	// The message this event describes. Stable across every event in the message's
	// lifecycle, so use it to correlate them.
	MessageID string `json:"message_id" format:"uuid"`
	// The recipient's number in E.164 format.
	OutboundNumber string `json:"outbound_number"`
	// When this message is another send of a message you sent earlier, the id of that
	// original message; omitted for every other message. The new send has its own
	// message_id, so this ties its events back to the message you sent. Always the
	// first message, however many sends lie between them.
	ParentMessageID string `json:"parent_message_id" api:"nullable" format:"uuid"`
	// message.charged only: what the message was charged, in USD, channel cost plus
	// markup, for every segment. Omitted on every other sub-type, message.delivered
	// and message.failed included.
	Price float64 `json:"price" api:"nullable" format:"decimal"`
	// A human-readable sentence for ReasonCode, for example "The recipient is not
	// registered on this channel". Omitted whenever reason_code is.
	Reason string `json:"reason" api:"nullable"`
	// Why the message reached this status, as a stable platform code such as
	// DELIVERY_007 or BUSINESS_003. Present on message.failed, message.filtered and
	// message.blocked; omitted on every status that needs no explanation. Switch on
	// this rather than on Reason: the code is stable, the wording may be improved. It
	// is the platform's classification of the outcome and never a carrier or vendor
	// code.
	ReasonCode string `json:"reason_code" api:"nullable"`
	// message.scheduled only: why the message is held, either because you scheduled it
	// or because the recipient is inside a protected quiet-hours window. Omitted on
	// every other event, including message.cancelled — that is a property of the hold,
	// not of the cancellation, and repeating it there would read as "why was this
	// cancelled", which it does not answer.
	ScheduleReason string `json:"schedule_reason" api:"nullable"`
	// message.scheduled and message.cancelled only, in UTC (yyyy-MM-ddTHH:mm:ssZ): on
	// message.scheduled it is when the held message will be released for delivery, on
	// message.cancelled the release instant that was called off — the same instant,
	// before and after. A consumer that recorded a future send from the first event
	// has what it needs to un-record it from the second. Omitted on every other event.
	ScheduledAt string `json:"scheduled_at" api:"nullable"`
	// The units Price was charged for: SMS segments, the units of every content type
	// of an outbound RCS message, 1 on every other channel. Sent with price and
	// omitted with it or when not known.
	Segments int64 `json:"segments" api:"nullable"`
	// The Sent agent (Sent Agents) that sent this message, when one did. Not the RCS
	// agent_id above: that names the RCS sender agent, this names the autonomous agent
	// running on the account.
	SentAgentID string `json:"sent_agent_id" api:"nullable"`
	// The conversation (agent × contact) the message belongs to, when a Sent agent
	// sent it.
	SentInstanceID string `json:"sent_instance_id" api:"nullable"`
	// The template the message was sent from, when it was sent from one.
	TemplateID string `json:"template_id" api:"nullable" format:"uuid"`
	// Name of the template the message was sent from. Omitted when the message wasn't
	// template-based.
	TemplateName string `json:"template_name" api:"nullable"`
	// When the message reached the status this event reports, in UTC
	// (yyyy-MM-ddTHH:mm:ssZ).
	UpdatedAt string `json:"updated_at"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MessageStatus   respjson.Field
		AccountID       respjson.Field
		AgentID         respjson.Field
		Body            respjson.Field
		Channel         respjson.Field
		ChargeID        respjson.Field
		Currency        respjson.Field
		MessageID       respjson.Field
		OutboundNumber  respjson.Field
		ParentMessageID respjson.Field
		Price           respjson.Field
		Reason          respjson.Field
		ReasonCode      respjson.Field
		ScheduleReason  respjson.Field
		ScheduledAt     respjson.Field
		Segments        respjson.Field
		SentAgentID     respjson.Field
		SentInstanceID  respjson.Field
		TemplateID      respjson.Field
		TemplateName    respjson.Field
		UpdatedAt       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageEventPayload) RawJSON() string { return r.JSON.raw }
func (r *MessageEventPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MutationRequestParam struct {
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox param.Opt[bool] `json:"sandbox,omitzero"`
	paramObj
}

func (r MutationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow MutationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MutationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination. Never populated — see Cursors.
//
// Deprecated: deprecated
type PaginationCursors struct {
	// Cursor to fetch the next page.
	After string `json:"after" api:"nullable"`
	// Cursor to fetch the previous page.
	Before string `json:"before" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		After       respjson.Field
		Before      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaginationCursors) RawJSON() string { return r.JSON.raw }
func (r *PaginationCursors) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Pagination metadata for list responses
type PaginationMeta struct {
	// Cursor-based pagination. Never populated — see Cursors.
	//
	// Deprecated: deprecated
	Cursors PaginationCursors `json:"cursors" api:"nullable"`
	// Whether there are more pages after this one
	HasMore bool `json:"has_more"`
	// Current page number (1-indexed)
	Page int64 `json:"page"`
	// Number of items per page
	PageSize int64 `json:"page_size"`
	// Total number of items across all pages
	TotalCount int64 `json:"total_count"`
	// Total number of pages
	TotalPages int64 `json:"total_pages"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cursors     respjson.Field
		HasMore     respjson.Field
		Page        respjson.Field
		PageSize    respjson.Field
		TotalCount  respjson.Field
		TotalPages  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaginationMeta) RawJSON() string { return r.JSON.raw }
func (r *PaginationMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The envelope Sent POSTs to a subscribed webhook endpoint. Every event shares
// this shape and varies only in Payload.
type TemplateEvent struct {
	// The specific event within the family, for example message.delivered,
	// message.received or contact.opt_out. Absent on events that have no subtype, so
	// treat it as optional.
	Event string `json:"event" api:"nullable"`
	// The event family, for example message, templates or contact. Route on this
	// first, then on event for the specific change.
	Field string `json:"field"`
	// Template review, category change, quality change or deletion.
	Payload TemplateEventPayload `json:"payload" api:"nullable"`
	// Groups every delivery that came from one action, so a subscriber can batch
	// without the feed having to send an aggregate event that averages several states.
	// Omitted on families that do not set it.
	RequestID string `json:"request_id" api:"nullable"`
	// When Sent emitted the event, in UTC (yyyy-MM-ddTHH:mm:ssZ). This is the emission
	// time, not the time the underlying change happened. Use the timestamp inside the
	// payload for the latter.
	Timestamp string `json:"timestamp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		Field       respjson.Field
		Payload     respjson.Field
		RequestID   respjson.Field
		Timestamp   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplateEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Template review, category change, quality change or deletion.
type TemplateEventPayload struct {
	// Review outcome such as APPROVED or REJECTED, or CATEGORY_UPDATED,
	// QUALITY_UPDATED or DELETED.
	Status string `json:"status" api:"required"`
	// The template's identifier with Meta, assigned when the template is submitted for
	// review.
	WhatsappTemplateID string `json:"whatsapp_template_id" api:"required"`
	// The account the template belongs to.
	AccountID string `json:"account_id" format:"uuid"`
	// Which consent keyword this template answers, when it is one of Sent's
	// auto-replies: OPT_IN, OPT_OUT, HELP, or OTHER for a customer-defined keyword.
	//
	// Omitted for an ordinary template, so its presence is the answer to "is this an
	// auto-reply". Sent creates the three compliance auto-replies at onboarding and
	// they go through review like any other template, so their events arrive mixed in
	// with the customer's own with nothing else to tell them apart.
	//
	// Named for the reader rather than after Template.OptAction, which it is mapped
	// from. The MCP tool result deliberately keeps OptAction, OptKeywords and IsOpt:
	// it mirrors the internal shape on purpose and publishes the keywords too, so
	// renaming one of the three there would leave a surface half in each vocabulary.
	// Two names for one concept, each consistent within its own surface, chosen over a
	// rename that breaks MCP clients silently.
	AutoReplyAction string `json:"auto_reply_action" api:"nullable"`
	// The template's category, for example UTILITY, MARKETING, or AUTHENTICATION.
	Category string `json:"category"`
	// The channel leg this decision is about, for example whatsapp, sms, or rcs. A
	// template is reviewed per channel and the legs come back independently, so each
	// one reports separately.
	//
	// Omitted when the decision applies to the template as a whole rather than to one
	// leg. That event is the broader news: a template-wide rejection blocks every
	// channel, whatever the individual legs say.
	Channel string `json:"channel" api:"nullable"`
	// The template's language code, for example en_US.
	Language string `json:"language"`
	// Explanation when available, including rejection reasons and category or quality
	// changes.
	Reason string `json:"reason" api:"nullable"`
	// The template in Sent.
	TemplateID string `json:"template_id" format:"uuid"`
	// The template's display name.
	TemplateName string `json:"template_name"`
	// The template version the event is about: the edit a review decided, while an
	// approved version keeps sending until each channel approves the edit. Omitted
	// when the event is not about a version.
	Version int64 `json:"version" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status             respjson.Field
		WhatsappTemplateID respjson.Field
		AccountID          respjson.Field
		AutoReplyAction    respjson.Field
		Category           respjson.Field
		Channel            respjson.Field
		Language           respjson.Field
		Reason             respjson.Field
		TemplateID         respjson.Field
		TemplateName       respjson.Field
		Version            respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateEventPayload) RawJSON() string { return r.JSON.raw }
func (r *TemplateEventPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookDelivery struct {
	ID               string    `json:"id" format:"uuid"`
	CreatedAt        time.Time `json:"created_at" format:"date-time"`
	DeliveryAttempts int64     `json:"delivery_attempts"`
	DeliveryStatus   string    `json:"delivery_status"`
	ErrorMessage     string    `json:"error_message" api:"nullable"`
	// The original event body, or null when the delivery provider no longer has it.
	// One of the eight webhook envelopes:
	//
	// message — an outbound message changed status. message with event:
	// message.received — someone replied to you. templates — a template was approved,
	// rejected, paused or similar. channel — one of your markets moved in provisioning
	// or compliance. contact — a consent signal: opt-in, opt-out or help. link — a
	// tracked short link was clicked or a hosted file downloaded, or one expired or
	// was revoked. call — a phone call changed state or a recording became available.
	// agent — a Sent agent changed status, performed an activity, or awaits a
	// decision.
	//
	// Read field and event to tell which, the same way your endpoint does. The two
	// message envelopes are the reason that is two fields and not one: they share a
	// field and differ by event.
	//
	// Treat the list as open. New families are added over time, and a handler that
	// rejects an envelope it does not recognise will break on the next addition rather
	// than ignore it.
	EventData             WebhookDeliveryEventDataUnion `json:"event_data" api:"nullable"`
	EventType             string                        `json:"event_type"`
	HTTPStatusCode        int64                         `json:"http_status_code" api:"nullable"`
	ProcessingCompletedAt time.Time                     `json:"processing_completed_at" api:"nullable" format:"date-time"`
	ProcessingStartedAt   time.Time                     `json:"processing_started_at" api:"nullable" format:"date-time"`
	ResponseBody          string                        `json:"response_body" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		CreatedAt             respjson.Field
		DeliveryAttempts      respjson.Field
		DeliveryStatus        respjson.Field
		ErrorMessage          respjson.Field
		EventData             respjson.Field
		EventType             respjson.Field
		HTTPStatusCode        respjson.Field
		ProcessingCompletedAt respjson.Field
		ProcessingStartedAt   respjson.Field
		ResponseBody          respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookDelivery) RawJSON() string { return r.JSON.raw }
func (r *WebhookDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WebhookDeliveryEventDataUnion contains all possible properties and values from
// [MessageEvent], [InboundMessageEvent], [TemplateEvent], [ChannelEvent],
// [ContactEvent], [LinkEvent], [CallEvent], [AgentEvent].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WebhookDeliveryEventDataUnion struct {
	Event string `json:"event"`
	Field string `json:"field"`
	// This field is a union of [MessageEventPayload], [InboundMessageEventPayload],
	// [TemplateEventPayload], [ChannelEventPayload], [ContactEventPayload],
	// [LinkEventPayload], [CallEventPayload], [AgentEventPayload]
	Payload   WebhookDeliveryEventDataUnionPayload `json:"payload"`
	RequestID string                               `json:"request_id"`
	Timestamp string                               `json:"timestamp"`
	JSON      struct {
		Event     respjson.Field
		Field     respjson.Field
		Payload   respjson.Field
		RequestID respjson.Field
		Timestamp respjson.Field
		raw       string
	} `json:"-"`
}

func (u WebhookDeliveryEventDataUnion) AsMessageEvent() (v MessageEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WebhookDeliveryEventDataUnion) AsInboundMessageEvent() (v InboundMessageEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WebhookDeliveryEventDataUnion) AsTemplateEvent() (v TemplateEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WebhookDeliveryEventDataUnion) AsChannelEvent() (v ChannelEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WebhookDeliveryEventDataUnion) AsContactEvent() (v ContactEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WebhookDeliveryEventDataUnion) AsLinkEvent() (v LinkEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WebhookDeliveryEventDataUnion) AsCallEvent() (v CallEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WebhookDeliveryEventDataUnion) AsAgentEvent() (v AgentEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WebhookDeliveryEventDataUnion) RawJSON() string { return u.JSON.raw }

func (r *WebhookDeliveryEventDataUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WebhookDeliveryEventDataUnionPayload is an implicit subunion of
// [WebhookDeliveryEventDataUnion]. WebhookDeliveryEventDataUnionPayload provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WebhookDeliveryEventDataUnion].
type WebhookDeliveryEventDataUnionPayload struct {
	// This field is from variant [MessageEventPayload].
	MessageStatus string `json:"message_status"`
	AccountID     string `json:"account_id"`
	AgentID       string `json:"agent_id"`
	// This field is from variant [MessageEventPayload].
	Body    string `json:"body"`
	Channel string `json:"channel"`
	// This field is from variant [MessageEventPayload].
	ChargeID       string `json:"charge_id"`
	Currency       string `json:"currency"`
	MessageID      string `json:"message_id"`
	OutboundNumber string `json:"outbound_number"`
	// This field is from variant [MessageEventPayload].
	ParentMessageID string  `json:"parent_message_id"`
	Price           float64 `json:"price"`
	Reason          string  `json:"reason"`
	ReasonCode      string  `json:"reason_code"`
	// This field is from variant [MessageEventPayload].
	ScheduleReason string `json:"schedule_reason"`
	// This field is from variant [MessageEventPayload].
	ScheduledAt    string `json:"scheduled_at"`
	Segments       int64  `json:"segments"`
	SentAgentID    string `json:"sent_agent_id"`
	SentInstanceID string `json:"sent_instance_id"`
	TemplateID     string `json:"template_id"`
	TemplateName   string `json:"template_name"`
	UpdatedAt      string `json:"updated_at"`
	// This field is from variant [InboundMessageEventPayload].
	InboundNumber string `json:"inbound_number"`
	// This field is from variant [InboundMessageEventPayload].
	ReceivedAt string `json:"received_at"`
	// This field is from variant [InboundMessageEventPayload].
	FlowResponse InboundMessageEventPayloadFlowResponse `json:"flow_response"`
	// This field is from variant [InboundMessageEventPayload].
	Media []InboundMedia `json:"media"`
	// This field is from variant [InboundMessageEventPayload].
	Referral any    `json:"referral"`
	Text     string `json:"text"`
	Status   string `json:"status"`
	// This field is from variant [TemplateEventPayload].
	WhatsappTemplateID string `json:"whatsapp_template_id"`
	// This field is from variant [TemplateEventPayload].
	AutoReplyAction string `json:"auto_reply_action"`
	// This field is from variant [TemplateEventPayload].
	Category string `json:"category"`
	// This field is from variant [TemplateEventPayload].
	Language string `json:"language"`
	// This field is from variant [TemplateEventPayload].
	Version int64 `json:"version"`
	// This field is from variant [ChannelEventPayload].
	Country string `json:"country"`
	// This field is from variant [ChannelEventPayload].
	Compliance SuppliedCompliance `json:"compliance"`
	// This field is from variant [ChannelEventPayload].
	NumberType string `json:"number_type"`
	// This field is from variant [ChannelEventPayload].
	SenderValue string `json:"sender_value"`
	// This field is from variant [ContactEventPayload].
	OptOut bool `json:"opt_out"`
	// This field is from variant [ContactEventPayload].
	Source    string `json:"source"`
	ContactID string `json:"contact_id"`
	// This field is from variant [ContactEventPayload].
	From string `json:"from"`
	// This field is from variant [ContactEventPayload].
	To string `json:"to"`
	// This field is from variant [LinkEventPayload].
	RecordID string `json:"record_id"`
	// This field is from variant [LinkEventPayload].
	AccessCountry string `json:"access_country"`
	// This field is from variant [LinkEventPayload].
	AccessOutcome string `json:"access_outcome"`
	// This field is from variant [LinkEventPayload].
	Browser string `json:"browser"`
	// This field is from variant [LinkEventPayload].
	BytesServed int64 `json:"bytes_served"`
	// This field is from variant [LinkEventPayload].
	CustomerID string `json:"customer_id"`
	// This field is from variant [LinkEventPayload].
	Device string `json:"device"`
	// This field is from variant [LinkEventPayload].
	LinkKind   string `json:"link_kind"`
	OccurredAt string `json:"occurred_at"`
	// This field is from variant [LinkEventPayload].
	ReferenceKey string `json:"reference_key"`
	// This field is from variant [LinkEventPayload].
	ReferrerHost string `json:"referrer_host"`
	// This field is from variant [LinkEventPayload].
	RequestMethod string `json:"request_method"`
	// This field is from variant [LinkEventPayload].
	SenderProfileID string `json:"sender_profile_id"`
	// This field is from variant [LinkEventPayload].
	StatusCode int64 `json:"status_code"`
	// This field is from variant [LinkEventPayload].
	TrafficClass string `json:"traffic_class"`
	// This field is from variant [CallEventPayload].
	CallID string `json:"call_id"`
	// This field is from variant [CallEventPayload].
	DurationSeconds int64 `json:"duration_seconds"`
	// This field is from variant [CallEventPayload].
	Mode string `json:"mode"`
	// This field is from variant [CallEventPayload].
	Number string `json:"number"`
	// This field is from variant [CallEventPayload].
	RecordingID string `json:"recording_id"`
	// This field is from variant [AgentEventPayload].
	EventID string `json:"event_id"`
	// This field is from variant [AgentEventPayload].
	Actor string `json:"actor"`
	// This field is from variant [AgentEventPayload].
	AgentName string `json:"agent_name"`
	// This field is from variant [AgentEventPayload].
	AgentVersion int64 `json:"agent_version"`
	// This field is from variant [AgentEventPayload].
	ContactPhoneNumber string `json:"contact_phone_number"`
	// This field is from variant [AgentEventPayload].
	Data any `json:"data"`
	// This field is from variant [AgentEventPayload].
	InstanceID string `json:"instance_id"`
	// This field is from variant [AgentEventPayload].
	Sequence int64 `json:"sequence"`
	JSON     struct {
		MessageStatus      respjson.Field
		AccountID          respjson.Field
		AgentID            respjson.Field
		Body               respjson.Field
		Channel            respjson.Field
		ChargeID           respjson.Field
		Currency           respjson.Field
		MessageID          respjson.Field
		OutboundNumber     respjson.Field
		ParentMessageID    respjson.Field
		Price              respjson.Field
		Reason             respjson.Field
		ReasonCode         respjson.Field
		ScheduleReason     respjson.Field
		ScheduledAt        respjson.Field
		Segments           respjson.Field
		SentAgentID        respjson.Field
		SentInstanceID     respjson.Field
		TemplateID         respjson.Field
		TemplateName       respjson.Field
		UpdatedAt          respjson.Field
		InboundNumber      respjson.Field
		ReceivedAt         respjson.Field
		FlowResponse       respjson.Field
		Media              respjson.Field
		Referral           respjson.Field
		Text               respjson.Field
		Status             respjson.Field
		WhatsappTemplateID respjson.Field
		AutoReplyAction    respjson.Field
		Category           respjson.Field
		Language           respjson.Field
		Version            respjson.Field
		Country            respjson.Field
		Compliance         respjson.Field
		NumberType         respjson.Field
		SenderValue        respjson.Field
		OptOut             respjson.Field
		Source             respjson.Field
		ContactID          respjson.Field
		From               respjson.Field
		To                 respjson.Field
		RecordID           respjson.Field
		AccessCountry      respjson.Field
		AccessOutcome      respjson.Field
		Browser            respjson.Field
		BytesServed        respjson.Field
		CustomerID         respjson.Field
		Device             respjson.Field
		LinkKind           respjson.Field
		OccurredAt         respjson.Field
		ReferenceKey       respjson.Field
		ReferrerHost       respjson.Field
		RequestMethod      respjson.Field
		SenderProfileID    respjson.Field
		StatusCode         respjson.Field
		TrafficClass       respjson.Field
		CallID             respjson.Field
		DurationSeconds    respjson.Field
		Mode               respjson.Field
		Number             respjson.Field
		RecordingID        respjson.Field
		EventID            respjson.Field
		Actor              respjson.Field
		AgentName          respjson.Field
		AgentVersion       respjson.Field
		ContactPhoneNumber respjson.Field
		Data               respjson.Field
		InstanceID         respjson.Field
		Sequence           respjson.Field
		raw                string
	} `json:"-"`
}

func (r *WebhookDeliveryEventDataUnionPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookEventType struct {
	Description string             `json:"description" api:"nullable"`
	DisplayName string             `json:"display_name"`
	EventType   string             `json:"event_type" api:"nullable"`
	IsActive    bool               `json:"is_active"`
	Name        string             `json:"name"`
	SubTypes    []WebhookEventType `json:"sub_types" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		DisplayName respjson.Field
		EventType   respjson.Field
		IsActive    respjson.Field
		Name        respjson.Field
		SubTypes    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookEventType) RawJSON() string { return r.JSON.raw }
func (r *WebhookEventType) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The webhook event types a customer can subscribe to.
type WebhookEventTypesList struct {
	// The event_types on this page.
	EventTypes []WebhookEventType `json:"event_types"`
	// Pagination metadata for list responses
	Pagination PaginationMeta `json:"pagination"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EventTypes  respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookEventTypesList) RawJSON() string { return r.JSON.raw }
func (r *WebhookEventTypesList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A paginated list of webhook delivery records.
type WebhookEventsList struct {
	// The events on this page.
	Events []WebhookDelivery `json:"events"`
	// Pagination metadata for list responses
	Pagination PaginationMeta `json:"pagination"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Events      respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookEventsList) RawJSON() string { return r.JSON.raw }
func (r *WebhookEventsList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookResponse struct {
	ID string `json:"id" format:"uuid"`
	// The Sent agent whose events alone this webhook receives; absent on a webhook of
	// the whole account.
	AgentID string `json:"agent_id" api:"nullable" format:"uuid"`
	// Always 0: a webhook's deliveries are in its events (GET
	// /v3/webhooks/{id}/events).
	ConsecutiveFailures int64     `json:"consecutive_failures"`
	CreatedAt           time.Time `json:"created_at" format:"date-time"`
	// The agent that created this webhook, or null when no agent did, which includes
	// every webhook from before this was recorded. Read-only, and only a label: it
	// does not limit the events the webhook receives.
	CreatedByAgentID string `json:"created_by_agent_id" api:"nullable" format:"uuid"`
	// Customer that owns the webhook. An inherited webhook belongs to the
	// organization, even when a sender profile reads it.
	CustomerID   string              `json:"customer_id" format:"uuid"`
	DisplayName  string              `json:"display_name"`
	EndpointURL  string              `json:"endpoint_url"`
	EventFilters map[string][]string `json:"event_filters" api:"nullable"`
	EventTypes   []string            `json:"event_types"`
	IsActive     bool                `json:"is_active"`
	// Whether the webhook also receives its organization's sender profiles' events,
	// and each profile sees it and reads the events about itself.
	IsInheritable bool `json:"is_inheritable"`
	// Always null: a webhook's deliveries are in its events (GET
	// /v3/webhooks/{id}/events).
	LastDeliveryAttemptAt time.Time `json:"last_delivery_attempt_at" api:"nullable" format:"date-time"`
	// Always null: a webhook's deliveries are in its events (GET
	// /v3/webhooks/{id}/events).
	LastSuccessfulDeliveryAt time.Time `json:"last_successful_delivery_at" api:"nullable" format:"date-time"`
	RetryCount               int64     `json:"retry_count"`
	// Deprecated: no longer returned. The events a version 1 webhook's sender profile
	// copies received.
	//
	// Deprecated: deprecated
	SenderProfile  WebhookSenderProfile `json:"sender_profile" api:"nullable"`
	SigningSecret  string               `json:"signing_secret" api:"nullable"`
	TimeoutSeconds int64                `json:"timeout_seconds"`
	UpdatedAt      time.Time            `json:"updated_at" api:"nullable" format:"date-time"`
	// Always 2.
	WebhookVersion int64 `json:"webhook_version"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                       respjson.Field
		AgentID                  respjson.Field
		ConsecutiveFailures      respjson.Field
		CreatedAt                respjson.Field
		CreatedByAgentID         respjson.Field
		CustomerID               respjson.Field
		DisplayName              respjson.Field
		EndpointURL              respjson.Field
		EventFilters             respjson.Field
		EventTypes               respjson.Field
		IsActive                 respjson.Field
		IsInheritable            respjson.Field
		LastDeliveryAttemptAt    respjson.Field
		LastSuccessfulDeliveryAt respjson.Field
		RetryCount               respjson.Field
		SenderProfile            respjson.Field
		SigningSecret            respjson.Field
		TimeoutSeconds           respjson.Field
		UpdatedAt                respjson.Field
		WebhookVersion           respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookResponse) RawJSON() string { return r.JSON.raw }
func (r *WebhookResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookSecret struct {
	SigningSecret string `json:"signing_secret"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SigningSecret respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookSecret) RawJSON() string { return r.JSON.raw }
func (r *WebhookSecret) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Deprecated: no longer returned. The events a version 1 webhook's sender profile
// copies received.
//
// Deprecated: deprecated
type WebhookSenderProfile struct {
	EventFilters map[string][]string `json:"event_filters" api:"nullable"`
	EventTypes   []string            `json:"event_types"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EventFilters respjson.Field
		EventTypes   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookSenderProfile) RawJSON() string { return r.JSON.raw }
func (r *WebhookSenderProfile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request-only, accepted and ignored: the selection sender profile copies of a
// webhook once received.
type WebhookSenderProfileConfigParam struct {
	// Keys must be recognized customer event parents. Values are subtype lists.
	EventFilters map[string][]string `json:"event_filters,omitzero"`
	EventTypes   []string            `json:"event_types,omitzero"`
	paramObj
}

func (r WebhookSenderProfileConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow WebhookSenderProfileConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookSenderProfileConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookTest struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookTest) RawJSON() string { return r.JSON.raw }
func (r *WebhookTest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A paginated list of webhooks.
type WebhooksList struct {
	// Pagination metadata for list responses
	Pagination PaginationMeta `json:"pagination"`
	// The webhooks on this page.
	Webhooks []WebhookResponse `json:"webhooks"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pagination  respjson.Field
		Webhooks    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhooksList) RawJSON() string { return r.JSON.raw }
func (r *WebhooksList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookNewParams struct {
	// One of your Sent agents: the webhook then receives only that agent's events, its
	// agent events and the messages it sent or received, and is never inheritable:
	// is_inheritable set with it is refused. Only the account the agent runs on can
	// set it, and only on a version 2 webhook.
	AgentID param.Opt[string] `json:"agent_id,omitzero" format:"uuid"`
	// Deprecated and ignored: every webhook is version 2.
	WebhookVersion param.Opt[int64]  `json:"webhook_version,omitzero"`
	DisplayName    param.Opt[string] `json:"display_name,omitzero"`
	// Supply an absolute HTTP or HTTPS URL.
	EndpointURL param.Opt[string] `json:"endpoint_url,omitzero"`
	// Also delivers every sender profile's events to this webhook, at the same URL and
	// with the same signing secret, and lets each profile see the webhook and read the
	// events about itself. Off by default: the organization's own events only. Only an
	// organization's version 2 webhook can set it.
	IsInheritable param.Opt[bool] `json:"is_inheritable,omitzero"`
	// Accepted and ignored: a webhook is retried on a fixed schedule.
	RetryCount param.Opt[int64] `json:"retry_count,omitzero"`
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox param.Opt[bool] `json:"sandbox,omitzero"`
	// Accepted and ignored: the delivery timeout is fixed.
	TimeoutSeconds param.Opt[int64]  `json:"timeout_seconds,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID     param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	// Keys must be recognized customer event parents. Values are subtype lists.
	EventFilters map[string][]string `json:"event_filters,omitzero"`
	EventTypes   []string            `json:"event_types,omitzero"`
	// Request-only, accepted and ignored: the selection sender profile copies of a
	// webhook once received.
	SenderProfile WebhookSenderProfileConfigParam `json:"sender_profile,omitzero"`
	paramObj
}

func (r WebhookNewParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookGetParams struct {
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

type WebhookUpdateParams struct {
	// Makes this webhook inheritable by the organization's sender profiles (see
	// create), or stops it being inheritable. Omit or pass null to keep it as it is.
	// Only a version 2 webhook can be inheritable, and never an agent's.
	IsInheritable param.Opt[bool]   `json:"is_inheritable,omitzero"`
	DisplayName   param.Opt[string] `json:"display_name,omitzero"`
	// Supply an absolute HTTP or HTTPS URL.
	EndpointURL param.Opt[string] `json:"endpoint_url,omitzero"`
	RetryCount  param.Opt[int64]  `json:"retry_count,omitzero"`
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox        param.Opt[bool]   `json:"sandbox,omitzero"`
	TimeoutSeconds param.Opt[int64]  `json:"timeout_seconds,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID     param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	// Keys must be recognized customer event parents. Values are subtype lists.
	EventFilters map[string][]string `json:"event_filters,omitzero"`
	EventTypes   []string            `json:"event_types,omitzero"`
	// Request-only, accepted and ignored: the selection sender profile copies of a
	// webhook once received.
	SenderProfile WebhookSenderProfileConfigParam `json:"sender_profile,omitzero"`
	paramObj
}

func (r WebhookUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookListParams struct {
	// Only the webhooks of this Sent agent.
	AgentID param.Opt[string] `query:"agent_id,omitzero" format:"uuid" json:"-"`
	// Only webhooks this agent created. Use `none` for webhooks no agent created.
	CreatedByAgentID param.Opt[string] `query:"created_by_agent_id,omitzero" json:"-"`
	IsActive         param.Opt[bool]   `query:"is_active,omitzero" json:"-"`
	Search           param.Opt[string] `query:"search,omitzero" json:"-"`
	Page             param.Opt[int64]  `query:"page,omitzero" json:"-"`
	PageSize         param.Opt[int64]  `query:"page_size,omitzero" json:"-"`
	XProfileID       param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [WebhookListParams]'s query parameters as `url.Values`.
func (r WebhookListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type WebhookDeleteParams struct {
	XProfileID      param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	MutationRequest MutationRequestParam
	paramObj
}

func (r WebhookDeleteParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.MutationRequest)
}
func (r *WebhookDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookListEventTypesParams struct {
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

type WebhookListEventsParams struct {
	Search     param.Opt[string] `query:"search,omitzero" json:"-"`
	Page       param.Opt[int64]  `query:"page,omitzero" json:"-"`
	PageSize   param.Opt[int64]  `query:"page_size,omitzero" json:"-"`
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [WebhookListEventsParams]'s query parameters as
// `url.Values`.
func (r WebhookListEventsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type WebhookRotateSecretParams struct {
	MutationRequest MutationRequestParam
	IdempotencyKey  param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID      param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

func (r WebhookRotateSecretParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.MutationRequest)
}
func (r *WebhookRotateSecretParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookTestParams struct {
	EventType param.Opt[string] `json:"event_type,omitzero"`
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox        param.Opt[bool]   `json:"sandbox,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID     param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

func (r WebhookTestParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookTestParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookTestParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookToggleStatusParams struct {
	IsActive param.Opt[bool] `json:"is_active,omitzero"`
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox        param.Opt[bool]   `json:"sandbox,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID     param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

func (r WebhookToggleStatusParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookToggleStatusParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookToggleStatusParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
