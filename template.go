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
	"github.com/sentdm/sent-dm-go/internal/requestconfig"
	"github.com/sentdm/sent-dm-go/option"
	"github.com/sentdm/sent-dm-go/packages/pagination"
	"github.com/sentdm/sent-dm-go/packages/param"
	"github.com/sentdm/sent-dm-go/packages/respjson"
)

// Reusable message bodies with named variables.
//
// A template is substituted at send time from the values you pass, so the copy
// lives here rather than in your application. WhatsApp templates additionally need
// Meta's approval before they can be sent, and a template's channel status reports
// where that stands — an approved SMS template and an unapproved WhatsApp one are
// the same template in two states.
//
// TemplateService contains methods and other services that help with interacting
// with the Sent API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewTemplateService] method instead.
type TemplateService struct {
	Options []option.RequestOption
}

// NewTemplateService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewTemplateService(opts ...option.RequestOption) (r TemplateService) {
	r = TemplateService{}
	r.Options = opts
	return
}

// Creates a new message template with header, body, footer, and buttons. The
// template can be submitted for review immediately or saved as draft for later
// submission. `name` is optional: when omitted or blank, a name is generated from
// the template's content. It can be changed afterwards with
// `PUT /v3/templates/{id}`.
func (r *TemplateService) New(ctx context.Context, params TemplateNewParams, opts ...option.RequestOption) (res *APIResponseTemplate, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "v3/templates"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Retrieves a specific template by its ID. Returns template details including
// name, category, language, status, and definition.
func (r *TemplateService) Get(ctx context.Context, id string, query TemplateGetParams, opts ...option.RequestOption) (res *APIResponseTemplate, err error) {
	if !param.IsOmitted(query.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", query.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/templates/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates an existing template's name, category, language, definition, or submits
// it for review. While the template is in review (status PENDING, or any channel
// awaiting a verdict) its definition, category and language are frozen and a
// resubmission is refused — those requests answer 409 CONFLICT_006. The display
// name stays editable throughout.
//
// `definition`, `category` and `language` are editable only from status DRAFT,
// REJECTED or APPROVED. An edit to any of them on a template in another state
// (PAUSED, DISABLED or REVOKED) is refused with 400 VALIDATION_001 and the detail
// "Template (except display name) cannot be updated unless it is in draft or
// rejected status"; `name` stays editable in every state. `submit_for_review` on a
// PAUSED, DISABLED or REVOKED template is accepted and answers 200, but opens no
// review and does not move the status — only the reviewer can reinstate it.
//
// Editing an APPROVED template is a live edit: the new content is stored
// immediately, and sending `submit_for_review: true` re-opens review, which
// returns the affected channels to PENDING so they stop sending until they are
// approved again. The previously approved content is never sent during re-review.
// Watch the per-channel `templates` webhook events rather than assuming the
// template-level status.
//
// Templates provisioned by Sent (light-onboarding templates, whose names carry the
// reserved `sent_` prefix) are read-only: every field is refused with 400
// VALIDATION*001 and the detail "This template is read-only. Only 'submit for
// review' is allowed.", and only `submit_for_review` is accepted. A `name`
// starting with `sent*` is refused for the same reason — the prefix is reserved.
func (r *TemplateService) Update(ctx context.Context, id string, params TemplateUpdateParams, opts ...option.RequestOption) (res *APIResponseTemplate, err error) {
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
	path := fmt.Sprintf("v3/templates/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Retrieves a paginated list of message templates for the authenticated customer.
// Supports filtering by status, category, and search term.
func (r *TemplateService) List(ctx context.Context, params TemplateListParams, opts ...option.RequestOption) (res *pagination.TemplatesPage[Template], err error) {
	var raw *http.Response
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v3/templates"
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

// Retrieves a paginated list of message templates for the authenticated customer.
// Supports filtering by status, category, and search term.
func (r *TemplateService) ListAutoPaging(ctx context.Context, params TemplateListParams, opts ...option.RequestOption) *pagination.TemplatesPageAutoPager[Template] {
	return pagination.NewTemplatesPageAutoPager(r.List(ctx, params, opts...))
}

// Deletes a template by ID. Optionally, you can also delete the template from
// WhatsApp/Meta by setting delete_from_meta=true.
func (r *TemplateService) Delete(ctx context.Context, id string, params TemplateDeleteParams, opts ...option.RequestOption) (err error) {
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("v3/templates/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, params, nil, opts...)
	return err
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfTemplatesList struct {
	// A paginated list of templates.
	Data TemplatesList `json:"data" api:"nullable"`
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
func (r APIResponseOfTemplatesList) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfTemplatesList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseTemplate struct {
	// Template response for v3 API
	Data Template `json:"data" api:"nullable"`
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
func (r APIResponseTemplate) RawJSON() string { return r.JSON.raw }
func (r *APIResponseTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for AUTHENTICATION category templates
type AuthenticationConfig struct {
	// Whether to add the security recommendation text: "For your security, do not
	// share this code."
	AddSecurityRecommendation bool `json:"addSecurityRecommendation"`
	// Code expiration time in minutes (1-90). If set, adds footer: "This code expires
	// in X minutes."
	CodeExpirationMinutes int64 `json:"codeExpirationMinutes" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AddSecurityRecommendation respjson.Field
		CodeExpirationMinutes     respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AuthenticationConfig) RawJSON() string { return r.JSON.raw }
func (r *AuthenticationConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AuthenticationConfig to a AuthenticationConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AuthenticationConfigParam.Overrides()
func (r AuthenticationConfig) ToParam() AuthenticationConfigParam {
	return param.Override[AuthenticationConfigParam](json.RawMessage(r.RawJSON()))
}

// Configuration for AUTHENTICATION category templates
type AuthenticationConfigParam struct {
	// Code expiration time in minutes (1-90). If set, adds footer: "This code expires
	// in X minutes."
	CodeExpirationMinutes param.Opt[int64] `json:"codeExpirationMinutes,omitzero"`
	// Whether to add the security recommendation text: "For your security, do not
	// share this code."
	AddSecurityRecommendation param.Opt[bool] `json:"addSecurityRecommendation,omitzero"`
	paramObj
}

func (r AuthenticationConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow AuthenticationConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AuthenticationConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Template response for v3 API
type Template struct {
	// Which customer owns this — the key's own, or the profile named in x-profile-id.
	// Says whose resource this is, which the resource's own id does not.
	CustomerID string `json:"customer_id" api:"required" format:"uuid"`
	// Unique template identifier
	ID string `json:"id" format:"uuid"`
	// Which consent keyword this template answers, when it is one of Sent's
	// auto-replies: OPT_IN, OPT_OUT, HELP, or OTHER for a customer-defined keyword.
	// Null for an ordinary template, and omitted from the response, so its presence is
	// the answer to "is this an auto-reply".
	//
	// Deliberately not required, unlike CustomerId, even though the same "no single
	// mapper" argument applies: NJsonSchema publishes a C# required member in the
	// schema's required array, so the contract would have advertised a field this
	// response omits for every ordinary template, and a generated client could refuse
	// the common case. A compile-time guard is not worth a wrong published contract.
	// Every mapping site sets it explicitly, and TemplateResponseSchemaTests pins the
	// field as optional so it cannot be reintroduced.
	AutoReplyAction string `json:"auto_reply_action" api:"nullable"`
	// Where the auto-reply applies, with auto_reply_number_type and auto_reply_sender:
	// the channel (sms, whatsapp, rcs), on sms narrowed to one number type or one of
	// the account's own numbers. All absent: the whole account. Read-only here; set in
	// the dashboard.
	AutoReplyChannel    string `json:"auto_reply_channel" api:"nullable"`
	AutoReplyNumberType string `json:"auto_reply_number_type" api:"nullable"`
	AutoReplySender     string `json:"auto_reply_sender" api:"nullable"`
	// Template category: MARKETING, UTILITY, AUTHENTICATION
	Category string `json:"category"`
	// The channels this template's definition can render on, in canonical order: sms,
	// whatsapp, rcs, mms.
	//
	// Derived from the definition's body, mirroring each channel's send-time fallback
	// chain, so a channel is listed only when a real body would be produced for it:
	// SMS reads sms ?? multiChannel, WhatsApp reads whatsapp ?? multiChannel, and RCS
	// and MMS read rcs ?? multiChannel ?? sms and mms ?? multiChannel ?? sms. A
	// multiChannel body therefore reports all four, and the extra SMS fallback is why
	// an sms/whatsapp pair reports RCS and MMS too.
	//
	// This says what the content can render on, not what may be sent: sending also
	// needs the template approved for that channel, and MMS needs an attachment, from
	// media_urls or the template's mms body.
	Channels []string `json:"channels" api:"nullable"`
	// When the template was created
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// Complete definition of a message template including header, body, footer, and
	// buttons
	Definition TemplateDefinition `json:"definition" api:"nullable"`
	// Whether the template is published and active
	IsPublished bool `json:"is_published"`
	// Template language code (e.g., en_US)
	Language string `json:"language"`
	// Template display name
	Name string `json:"name"`
	// The template's slug: a stable, URL-safe name a send can use in place of the id
	// (template.slug on POST /v3/messages). Given at creation from the name and never
	// changed.
	Slug string `json:"slug" api:"nullable"`
	// Template status: DRAFT, PENDING, APPROVED, REJECTED. A template created with
	// submit_for_review: false starts as DRAFT and stays there until it is submitted.
	Status string `json:"status"`
	// When the template was last updated
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Template variables for personalization
	Variables []string `json:"variables" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CustomerID          respjson.Field
		ID                  respjson.Field
		AutoReplyAction     respjson.Field
		AutoReplyChannel    respjson.Field
		AutoReplyNumberType respjson.Field
		AutoReplySender     respjson.Field
		Category            respjson.Field
		Channels            respjson.Field
		CreatedAt           respjson.Field
		Definition          respjson.Field
		IsPublished         respjson.Field
		Language            respjson.Field
		Name                respjson.Field
		Slug                respjson.Field
		Status              respjson.Field
		UpdatedAt           respjson.Field
		Variables           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Template) RawJSON() string { return r.JSON.raw }
func (r *Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Body section of a message template.
//
// A body picks one of two authoring strategies, and mixing them is refused
// (TemplateDefinitionValidator.HaveValidChannelConfiguration): a shared
// multiChannel body on its own, or an explicit sms + whatsapp pair, both present.
//
// multiChannel together with sms or whatsapp is rejected, and so is sms or
// whatsapp on its own — every template is expected to be deliverable on every
// channel. rcs is the one true override: it may accompany either strategy to vary
// the copy, but cannot stand alone.
type TemplateBody struct {
	// MMS-specific content — subject, text and attachments.
	//
	// Like Rcs, an override that cannot stand on its own: a template still needs a
	// MultiChannel body or the Sms + Whatsapp pair to be deliverable at all. Without
	// this slot MMS renders the shared or SMS body, so it is only needed for
	// MMS-specific copy, a subject or attachments. When present it replaces that body
	// on MMS rather than adding to it.
	Mms TemplateMmsBodyContent `json:"mms" api:"nullable"`
	// The shared body, used for every channel. One half of the choice described above.
	MultiChannel TemplateBodyContent `json:"multiChannel" api:"nullable"`
	// RCS-specific copy that overrides the chosen strategy for RCS only. The one true
	// override: optional on top of either strategy, but it cannot be the only body
	// present. Its length cap is the higher one described on Template.
	Rcs TemplateBodyContent `json:"rcs" api:"nullable"`
	// The SMS body. It does not override multiChannel, it replaces it.
	SMS TemplateBodyContent `json:"sms" api:"nullable"`
	// The WhatsApp body. It does not override multiChannel, it replaces it.
	Whatsapp TemplateBodyContent `json:"whatsapp" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mms          respjson.Field
		MultiChannel respjson.Field
		Rcs          respjson.Field
		SMS          respjson.Field
		Whatsapp     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateBody) RawJSON() string { return r.JSON.raw }
func (r *TemplateBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateBody to a TemplateBodyParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateBodyParam.Overrides()
func (r TemplateBody) ToParam() TemplateBodyParam {
	return param.Override[TemplateBodyParam](json.RawMessage(r.RawJSON()))
}

// Body section of a message template.
//
// A body picks one of two authoring strategies, and mixing them is refused
// (TemplateDefinitionValidator.HaveValidChannelConfiguration): a shared
// multiChannel body on its own, or an explicit sms + whatsapp pair, both present.
//
// multiChannel together with sms or whatsapp is rejected, and so is sms or
// whatsapp on its own — every template is expected to be deliverable on every
// channel. rcs is the one true override: it may accompany either strategy to vary
// the copy, but cannot stand alone.
type TemplateBodyParam struct {
	// MMS-specific content — subject, text and attachments.
	//
	// Like Rcs, an override that cannot stand on its own: a template still needs a
	// MultiChannel body or the Sms + Whatsapp pair to be deliverable at all. Without
	// this slot MMS renders the shared or SMS body, so it is only needed for
	// MMS-specific copy, a subject or attachments. When present it replaces that body
	// on MMS rather than adding to it.
	Mms TemplateMmsBodyContentParam `json:"mms,omitzero"`
	// The shared body, used for every channel. One half of the choice described above.
	MultiChannel TemplateBodyContentParam `json:"multiChannel,omitzero"`
	// RCS-specific copy that overrides the chosen strategy for RCS only. The one true
	// override: optional on top of either strategy, but it cannot be the only body
	// present. Its length cap is the higher one described on Template.
	Rcs TemplateBodyContentParam `json:"rcs,omitzero"`
	// The SMS body. It does not override multiChannel, it replaces it.
	SMS TemplateBodyContentParam `json:"sms,omitzero"`
	// The WhatsApp body. It does not override multiChannel, it replaces it.
	Whatsapp TemplateBodyContentParam `json:"whatsapp,omitzero"`
	paramObj
}

func (r TemplateBodyParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateBodyParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateBodyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateBodyContent struct {
	// The body copy, with variables written as {{index:variable}}.
	//
	// Length cap depends on which channel this body belongs to:
	// TemplateContentLimits.MaxBodyLength (1024) for multiChannel, sms and whatsapp —
	// Meta's BODY limit, which a multiChannel body may be delivered under — and
	// TemplateContentLimits.MaxRcsBodyLength (3072) for an rcs body, which never
	// reaches Meta. The maxLength advertised on this schema is the 1024 one, because
	// all four channel bodies share this single schema — an rcs body between the two
	// is accepted.
	//
	// Meta requires every variable to carry surrounding context, so a body is refused
	// unless it also satisfies all of the following (enforced by
	// TemplateDefinitionValidator): At least one letter before the first variable and
	// after the last — trailing punctuation such as "... {{1:variable}}." does not
	// count. At least (2 × variable count) + 1 words once the placeholders are
	// removed. No two variables adjacent with only whitespace between them. No leading
	// or trailing newline, no more than two consecutive line breaks, and no more than
	// four consecutive spaces.
	//
	// Example: "Hello {{0:variable}}! Welcome to {{1:variable}}. We are glad to have
	// you on board." — two variables, so at least five words are required, and the
	// copy after the final variable contains letters.
	Template string `json:"template" api:"required"`
	// The type of body content. Defaults to "text" when omitted, which also fills it
	// in when reading stored bodies saved without it; the template editor refuses to
	// load a body with no type.
	Type string `json:"type" api:"nullable"`
	// The variables referenced by the body copy, one entry per {{index:variable}}
	// placeholder.
	Variables []TemplateVariable `json:"variables" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Template    respjson.Field
		Type        respjson.Field
		Variables   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateBodyContent) RawJSON() string { return r.JSON.raw }
func (r *TemplateBodyContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateBodyContent to a TemplateBodyContentParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateBodyContentParam.Overrides()
func (r TemplateBodyContent) ToParam() TemplateBodyContentParam {
	return param.Override[TemplateBodyContentParam](json.RawMessage(r.RawJSON()))
}

// The property Template is required.
type TemplateBodyContentParam struct {
	// The body copy, with variables written as {{index:variable}}.
	//
	// Length cap depends on which channel this body belongs to:
	// TemplateContentLimits.MaxBodyLength (1024) for multiChannel, sms and whatsapp —
	// Meta's BODY limit, which a multiChannel body may be delivered under — and
	// TemplateContentLimits.MaxRcsBodyLength (3072) for an rcs body, which never
	// reaches Meta. The maxLength advertised on this schema is the 1024 one, because
	// all four channel bodies share this single schema — an rcs body between the two
	// is accepted.
	//
	// Meta requires every variable to carry surrounding context, so a body is refused
	// unless it also satisfies all of the following (enforced by
	// TemplateDefinitionValidator): At least one letter before the first variable and
	// after the last — trailing punctuation such as "... {{1:variable}}." does not
	// count. At least (2 × variable count) + 1 words once the placeholders are
	// removed. No two variables adjacent with only whitespace between them. No leading
	// or trailing newline, no more than two consecutive line breaks, and no more than
	// four consecutive spaces.
	//
	// Example: "Hello {{0:variable}}! Welcome to {{1:variable}}. We are glad to have
	// you on board." — two variables, so at least five words are required, and the
	// copy after the final variable contains letters.
	Template string `json:"template" api:"required"`
	// The type of body content. Defaults to "text" when omitted, which also fills it
	// in when reading stored bodies saved without it; the template editor refuses to
	// load a body with no type.
	Type param.Opt[string] `json:"type,omitzero"`
	// The variables referenced by the body copy, one entry per {{index:variable}}
	// placeholder.
	Variables []TemplateVariableParam `json:"variables,omitzero"`
	paramObj
}

func (r TemplateBodyContentParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateBodyContentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateBodyContentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Interactive button in a message template
type TemplateButton struct {
	// Properties specific to the button type
	Props TemplateButtonProps `json:"props" api:"required"`
	// The type of button (e.g., QUICK_REPLY, URL, PHONE_NUMBER, VOICE_CALL, COPY_CODE)
	Type string `json:"type" api:"required"`
	// The button's identifier (1-based index), unique within the template.
	//
	// Omitting it is only safe for a template holding a single button. The field is a
	// non-nullable int, so every button that leaves it out defaults to 0, and two such
	// buttons are refused by the unique-id rule ("Button IDs must be unique"). Number
	// them from 1 in the order they should appear — order matters on RCS, where only
	// the first four buttons render.
	ID int64 `json:"id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Props       respjson.Field
		Type        respjson.Field
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateButton to a TemplateButtonParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateButtonParam.Overrides()
func (r TemplateButton) ToParam() TemplateButtonParam {
	return param.Override[TemplateButtonParam](json.RawMessage(r.RawJSON()))
}

// Interactive button in a message template
//
// The properties Props, Type are required.
type TemplateButtonParam struct {
	// Properties specific to the button type
	Props TemplateButtonPropsParam `json:"props,omitzero" api:"required"`
	// The type of button (e.g., QUICK_REPLY, URL, PHONE_NUMBER, VOICE_CALL, COPY_CODE)
	Type string `json:"type" api:"required"`
	// The button's identifier (1-based index), unique within the template.
	//
	// Omitting it is only safe for a template holding a single button. The field is a
	// non-nullable int, so every button that leaves it out defaults to 0, and two such
	// buttons are refused by the unique-id rule ("Button IDs must be unique"). Number
	// them from 1 in the order they should appear — order matters on RCS, where only
	// the first four buttons render.
	ID param.Opt[int64] `json:"id,omitzero"`
	paramObj
}

func (r TemplateButtonParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateButtonParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateButtonParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateButtonProps struct {
	ActiveFor      int64  `json:"activeFor" api:"required"`
	CountryCode    string `json:"countryCode" api:"required"`
	OfferCode      string `json:"offerCode" api:"required"`
	PhoneNumber    string `json:"phoneNumber" api:"required"`
	QuickReplyType string `json:"quickReplyType" api:"required"`
	// The button's label. Required for every button type, and capped at
	// TemplateContentLimits.MaxButtonTextLength (25) characters.
	//
	// Meta accepts only static text here, so a label is refused when it contains a
	// {{...}} variable placeholder, a newline, an emoji, or WhatsApp formatting markup
	// (\*, \_, ~) — enforced by ApplyButtonLabelContentRules in
	// TemplateButtonValidator. Meta reports all four as one error: "Buttons can't have
	// any variables, newlines, emojis, or formatting characters."
	//
	// AUTHENTICATION OTP buttons are the exception: Meta auto-localizes their label
	// from the template language, and the converter drops whatever text was sent.
	Text    string `json:"text" api:"required"`
	URL     string `json:"url" api:"required"`
	URLType string `json:"urlType" api:"required"`
	// Variables embedded in a dynamic URL button (only when UrlType = dynamic). Count
	// is capped by TemplateContentLimits.MaxUrlButtonVariables; the placeholder must
	// appear at the end of Url (validated in TemplateDefinitionValidator).
	Variables     []TemplateVariable `json:"variables" api:"required"`
	AutofillText  string             `json:"autofillText" api:"nullable"`
	OtpType       string             `json:"otpType" api:"nullable"`
	PackageName   string             `json:"packageName" api:"nullable"`
	SignatureHash string             `json:"signatureHash" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ActiveFor      respjson.Field
		CountryCode    respjson.Field
		OfferCode      respjson.Field
		PhoneNumber    respjson.Field
		QuickReplyType respjson.Field
		Text           respjson.Field
		URL            respjson.Field
		URLType        respjson.Field
		Variables      respjson.Field
		AutofillText   respjson.Field
		OtpType        respjson.Field
		PackageName    respjson.Field
		SignatureHash  respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateButtonProps) RawJSON() string { return r.JSON.raw }
func (r *TemplateButtonProps) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateButtonProps to a TemplateButtonPropsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateButtonPropsParam.Overrides()
func (r TemplateButtonProps) ToParam() TemplateButtonPropsParam {
	return param.Override[TemplateButtonPropsParam](json.RawMessage(r.RawJSON()))
}

// The properties ActiveFor, CountryCode, OfferCode, PhoneNumber, QuickReplyType,
// Text, URL, URLType, Variables are required.
type TemplateButtonPropsParam struct {
	ActiveFor      int64  `json:"activeFor" api:"required"`
	CountryCode    string `json:"countryCode" api:"required"`
	OfferCode      string `json:"offerCode" api:"required"`
	PhoneNumber    string `json:"phoneNumber" api:"required"`
	QuickReplyType string `json:"quickReplyType" api:"required"`
	// The button's label. Required for every button type, and capped at
	// TemplateContentLimits.MaxButtonTextLength (25) characters.
	//
	// Meta accepts only static text here, so a label is refused when it contains a
	// {{...}} variable placeholder, a newline, an emoji, or WhatsApp formatting markup
	// (\*, \_, ~) — enforced by ApplyButtonLabelContentRules in
	// TemplateButtonValidator. Meta reports all four as one error: "Buttons can't have
	// any variables, newlines, emojis, or formatting characters."
	//
	// AUTHENTICATION OTP buttons are the exception: Meta auto-localizes their label
	// from the template language, and the converter drops whatever text was sent.
	Text    string `json:"text" api:"required"`
	URL     string `json:"url" api:"required"`
	URLType string `json:"urlType" api:"required"`
	// Variables embedded in a dynamic URL button (only when UrlType = dynamic). Count
	// is capped by TemplateContentLimits.MaxUrlButtonVariables; the placeholder must
	// appear at the end of Url (validated in TemplateDefinitionValidator).
	Variables     []TemplateVariableParam `json:"variables,omitzero" api:"required"`
	AutofillText  param.Opt[string]       `json:"autofillText,omitzero"`
	OtpType       param.Opt[string]       `json:"otpType,omitzero"`
	PackageName   param.Opt[string]       `json:"packageName,omitzero"`
	SignatureHash param.Opt[string]       `json:"signatureHash,omitzero"`
	paramObj
}

func (r TemplateButtonPropsParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateButtonPropsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateButtonPropsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Complete definition of a message template including header, body, footer, and
// buttons
type TemplateDefinition struct {
	// Body section of a message template.
	//
	// A body picks one of two authoring strategies, and mixing them is refused
	// (TemplateDefinitionValidator.HaveValidChannelConfiguration): a shared
	// multiChannel body on its own, or an explicit sms + whatsapp pair, both present.
	//
	// multiChannel together with sms or whatsapp is rejected, and so is sms or
	// whatsapp on its own — every template is expected to be deliverable on every
	// channel. rcs is the one true override: it may accompany either strategy to vary
	// the copy, but cannot stand alone.
	Body TemplateBody `json:"body" api:"required"`
	// Configuration for AUTHENTICATION category templates
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig" api:"nullable"`
	// Optional list of interactive buttons (e.g., quick replies, URLs, phone numbers)
	Buttons []TemplateButton `json:"buttons" api:"nullable"`
	// The version of the template definition format
	DefinitionVersion string `json:"definitionVersion" api:"nullable"`
	// Footer section of a message template
	Footer TemplateFooter `json:"footer" api:"nullable"`
	// Header section of a message template
	Header TemplateHeader `json:"header" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body                 respjson.Field
		AuthenticationConfig respjson.Field
		Buttons              respjson.Field
		DefinitionVersion    respjson.Field
		Footer               respjson.Field
		Header               respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinition) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateDefinition to a TemplateDefinitionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateDefinitionParam.Overrides()
func (r TemplateDefinition) ToParam() TemplateDefinitionParam {
	return param.Override[TemplateDefinitionParam](json.RawMessage(r.RawJSON()))
}

// Complete definition of a message template including header, body, footer, and
// buttons
//
// The property Body is required.
type TemplateDefinitionParam struct {
	// Body section of a message template.
	//
	// A body picks one of two authoring strategies, and mixing them is refused
	// (TemplateDefinitionValidator.HaveValidChannelConfiguration): a shared
	// multiChannel body on its own, or an explicit sms + whatsapp pair, both present.
	//
	// multiChannel together with sms or whatsapp is rejected, and so is sms or
	// whatsapp on its own — every template is expected to be deliverable on every
	// channel. rcs is the one true override: it may accompany either strategy to vary
	// the copy, but cannot stand alone.
	Body TemplateBodyParam `json:"body,omitzero" api:"required"`
	// The version of the template definition format
	DefinitionVersion param.Opt[string] `json:"definitionVersion,omitzero"`
	// Optional list of interactive buttons (e.g., quick replies, URLs, phone numbers)
	Buttons []TemplateButtonParam `json:"buttons,omitzero"`
	// Configuration for AUTHENTICATION category templates
	AuthenticationConfig AuthenticationConfigParam `json:"authenticationConfig,omitzero"`
	// Footer section of a message template
	Footer TemplateFooterParam `json:"footer,omitzero"`
	// Header section of a message template
	Header TemplateHeaderParam `json:"header,omitzero"`
	paramObj
}

func (r TemplateDefinitionParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateDefinitionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateDefinitionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Footer section of a message template
type TemplateFooter struct {
	// The footer template text with optional variable placeholders
	Template string `json:"template" api:"required"`
	// The type of footer (typically "text")
	Type string `json:"type" api:"nullable"`
	// List of variables used in the footer template
	Variables []TemplateVariable `json:"variables" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Template    respjson.Field
		Type        respjson.Field
		Variables   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateFooter) RawJSON() string { return r.JSON.raw }
func (r *TemplateFooter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateFooter to a TemplateFooterParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateFooterParam.Overrides()
func (r TemplateFooter) ToParam() TemplateFooterParam {
	return param.Override[TemplateFooterParam](json.RawMessage(r.RawJSON()))
}

// Footer section of a message template
//
// The property Template is required.
type TemplateFooterParam struct {
	// The footer template text with optional variable placeholders
	Template string `json:"template" api:"required"`
	// The type of footer (typically "text")
	Type param.Opt[string] `json:"type,omitzero"`
	// List of variables used in the footer template
	Variables []TemplateVariableParam `json:"variables,omitzero"`
	paramObj
}

func (r TemplateFooterParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateFooterParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateFooterParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Header section of a message template
type TemplateHeader struct {
	// The header template text with optional variable placeholders (e.g., "Welcome to
	// {{0:variable}}")
	Template string `json:"template" api:"required"`
	// Request-only. The s.dm URL of the asset Meta's reviewers see —
	// https://s.dm/s/{ID}, eight uppercase characters, uploaded to s.dm out of band.
	// NormalizeRichHeader folds it into the synthesized media variable's Props.Sample
	// and clears it, so it never persists and a stored definition is indistinguishable
	// from an imported one.
	//
	// Stricter than the send path on purpose:
	// TemplateUtils.ValidateMediaVariableValues accepts any absolute https URL for the
	// per-send asset, because that one is the customer's and may live behind a signed
	// CDN link. This one is the review sample, has to outlive every resubmission, and
	// so must be ours. Do not "fix" one to match the other.
	ExampleURL string `json:"example_url" api:"nullable"`
	// The map pin a location header drops. Meta wants none of this at creation — the
	// component is just {"type":"header","format":"location"} — so these values exist
	// for Sent: a preview, and the default a StaticResource header falls back to at
	// send.
	Location TemplateHeaderLocation `json:"location" api:"nullable"`
	// Whether the asset registered at creation is reused when a caller omits the
	// header's variable at send time. Default false — the caller must supply it per
	// message, which is the behaviour every existing template has. Written only when
	// true, so a default-valued header serializes byte-identically to one imported
	// from Meta.
	//
	// Stored and validated but not yet honoured at send: that lands with the Resumable
	// Upload work, alongside the code that lets such a template be approved in the
	// first place.
	StaticResource bool `json:"static_resource"`
	// The kind of header. One of:
	//
	// text — up to 60 characters, at most one variable. image — png, jpg or jpeg.
	// Needs ExampleUrl. video — mp4. Needs ExampleUrl. gif — mp4, max 3.5MB. WhatsApp
	// renders larger files as an ordinary video. Needs ExampleUrl. document — pdf or
	// docx; only the first page is shown as a thumbnail, so pdf is the practical
	// choice. Needs ExampleUrl. location — a map pin, supplied through Location.
	//
	// Kept lowercase because MetaToTemplateConverter writes Meta's format through
	// ToLowerInvariant() into this field on import, and the two are compared directly.
	Type string `json:"type" api:"nullable"`
	// List of variables used in the header template
	Variables []TemplateVariable `json:"variables" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Template       respjson.Field
		ExampleURL     respjson.Field
		Location       respjson.Field
		StaticResource respjson.Field
		Type           respjson.Field
		Variables      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateHeader) RawJSON() string { return r.JSON.raw }
func (r *TemplateHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateHeader to a TemplateHeaderParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateHeaderParam.Overrides()
func (r TemplateHeader) ToParam() TemplateHeaderParam {
	return param.Override[TemplateHeaderParam](json.RawMessage(r.RawJSON()))
}

// Header section of a message template
//
// The property Template is required.
type TemplateHeaderParam struct {
	// The header template text with optional variable placeholders (e.g., "Welcome to
	// {{0:variable}}")
	Template string `json:"template" api:"required"`
	// Request-only. The s.dm URL of the asset Meta's reviewers see —
	// https://s.dm/s/{ID}, eight uppercase characters, uploaded to s.dm out of band.
	// NormalizeRichHeader folds it into the synthesized media variable's Props.Sample
	// and clears it, so it never persists and a stored definition is indistinguishable
	// from an imported one.
	//
	// Stricter than the send path on purpose:
	// TemplateUtils.ValidateMediaVariableValues accepts any absolute https URL for the
	// per-send asset, because that one is the customer's and may live behind a signed
	// CDN link. This one is the review sample, has to outlive every resubmission, and
	// so must be ours. Do not "fix" one to match the other.
	ExampleURL param.Opt[string] `json:"example_url,omitzero"`
	// The kind of header. One of:
	//
	// text — up to 60 characters, at most one variable. image — png, jpg or jpeg.
	// Needs ExampleUrl. video — mp4. Needs ExampleUrl. gif — mp4, max 3.5MB. WhatsApp
	// renders larger files as an ordinary video. Needs ExampleUrl. document — pdf or
	// docx; only the first page is shown as a thumbnail, so pdf is the practical
	// choice. Needs ExampleUrl. location — a map pin, supplied through Location.
	//
	// Kept lowercase because MetaToTemplateConverter writes Meta's format through
	// ToLowerInvariant() into this field on import, and the two are compared directly.
	Type param.Opt[string] `json:"type,omitzero"`
	// Whether the asset registered at creation is reused when a caller omits the
	// header's variable at send time. Default false — the caller must supply it per
	// message, which is the behaviour every existing template has. Written only when
	// true, so a default-valued header serializes byte-identically to one imported
	// from Meta.
	//
	// Stored and validated but not yet honoured at send: that lands with the Resumable
	// Upload work, alongside the code that lets such a template be approved in the
	// first place.
	StaticResource param.Opt[bool] `json:"static_resource,omitzero"`
	// List of variables used in the header template
	Variables []TemplateVariableParam `json:"variables,omitzero"`
	// The map pin a location header drops. Meta wants none of this at creation — the
	// component is just {"type":"header","format":"location"} — so these values exist
	// for Sent: a preview, and the default a StaticResource header falls back to at
	// send.
	Location TemplateHeaderLocationParam `json:"location,omitzero"`
	paramObj
}

func (r TemplateHeaderParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateHeaderParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateHeaderParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The map pin a location header drops. Meta wants none of this at creation — the
// component is just {"type":"header","format":"location"} — so these values exist
// for Sent: a preview, and the default a StaticResource header falls back to at
// send.
type TemplateHeaderLocation struct {
	Address   string `json:"address" api:"required"`
	Latitude  string `json:"latitude" api:"required"`
	Longitude string `json:"longitude" api:"required"`
	Name      string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Latitude    respjson.Field
		Longitude   respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateHeaderLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateHeaderLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateHeaderLocation to a TemplateHeaderLocationParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateHeaderLocationParam.Overrides()
func (r TemplateHeaderLocation) ToParam() TemplateHeaderLocationParam {
	return param.Override[TemplateHeaderLocationParam](json.RawMessage(r.RawJSON()))
}

// The map pin a location header drops. Meta wants none of this at creation — the
// component is just {"type":"header","format":"location"} — so these values exist
// for Sent: a preview, and the default a StaticResource header falls back to at
// send.
//
// The properties Address, Latitude, Longitude, Name are required.
type TemplateHeaderLocationParam struct {
	Address   string `json:"address" api:"required"`
	Latitude  string `json:"latitude" api:"required"`
	Longitude string `json:"longitude" api:"required"`
	Name      string `json:"name" api:"required"`
	paramObj
}

func (r TemplateHeaderLocationParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateHeaderLocationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateHeaderLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One attachment on an MMS template body.
type TemplateMediaItem struct {
	// One of MmsMediaTypes. Advisory: the carrier reads the Content-Type off the
	// fetched object, not this field. It exists so an authoring UI can render the
	// right preview and so a reviewer can see what was intended.
	MediaType string `json:"mediaType" api:"nullable"`
	// Publicly fetchable https URL. The carrier's MMSC fetches this at send time, so
	// it has to stay reachable and unauthenticated for the life of the send —
	// including retries and a DLQ replay — which is why a presigned URL is not a valid
	// value here.
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MediaType   respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateMediaItem) RawJSON() string { return r.JSON.raw }
func (r *TemplateMediaItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateMediaItem to a TemplateMediaItemParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateMediaItemParam.Overrides()
func (r TemplateMediaItem) ToParam() TemplateMediaItemParam {
	return param.Override[TemplateMediaItemParam](json.RawMessage(r.RawJSON()))
}

// One attachment on an MMS template body.
type TemplateMediaItemParam struct {
	// One of MmsMediaTypes. Advisory: the carrier reads the Content-Type off the
	// fetched object, not this field. It exists so an authoring UI can render the
	// right preview and so a reviewer can see what was intended.
	MediaType param.Opt[string] `json:"mediaType,omitzero"`
	// Publicly fetchable https URL. The carrier's MMSC fetches this at send time, so
	// it has to stay reachable and unauthenticated for the life of the send —
	// including retries and a DLQ replay — which is why a presigned URL is not a valid
	// value here.
	URL param.Opt[string] `json:"url,omitzero"`
	paramObj
}

func (r TemplateMediaItemParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateMediaItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateMediaItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MMS-specific body content.
//
// Why MMS needs its own type when the other channels share one: it is the only
// channel with a subject line and the only one with attachments. Every other
// channel's body is text and variables, which is exactly what TemplateBodyContent
// already is. Putting Subject and Media on the shared type instead would give sms,
// whatsapp and rcs two members none of them can ever use.
//
// Derives from TemplateBodyContent so that every existing consumer of a body slot
// — MessageUtils.ConvertVariableToReadable,
// TemplateDefinition.GetRequiredVariables,
// TemplateDefinitionValidator.ApplyBodyContentRules — reads it with no change. The
// two extra members are what the MMS strategy and the provider request need on
// top.
type TemplateMmsBodyContent struct {
	// Attachments carried by every send on this template, in order. A per-send
	// media_urls on the request replaces this list rather than adding to it, so a
	// template can hold a default creative and a caller can still send something
	// recipient-specific.
	Media []TemplateMediaItem `json:"media" api:"nullable"`
	// MMS subject line. Optional — most handsets render it above the body, some ignore
	// it entirely. Deliberately its own field rather than riding TemplateHeader: the
	// header is authored once and shared across every channel, and carries Meta's
	// 60-character cap plus its no-newline, no-emoji text rules, none of which
	// describe an MMS subject.
	Subject string `json:"subject" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Media       respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	TemplateBodyContent
}

// Returns the unmodified JSON received from the API
func (r TemplateMmsBodyContent) RawJSON() string { return r.JSON.raw }
func (r *TemplateMmsBodyContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateMmsBodyContent to a TemplateMmsBodyContentParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateMmsBodyContentParam.Overrides()
func (r TemplateMmsBodyContent) ToParam() TemplateMmsBodyContentParam {
	return param.Override[TemplateMmsBodyContentParam](json.RawMessage(r.RawJSON()))
}

// MMS-specific body content.
//
// Why MMS needs its own type when the other channels share one: it is the only
// channel with a subject line and the only one with attachments. Every other
// channel's body is text and variables, which is exactly what TemplateBodyContent
// already is. Putting Subject and Media on the shared type instead would give sms,
// whatsapp and rcs two members none of them can ever use.
//
// Derives from TemplateBodyContent so that every existing consumer of a body slot
// — MessageUtils.ConvertVariableToReadable,
// TemplateDefinition.GetRequiredVariables,
// TemplateDefinitionValidator.ApplyBodyContentRules — reads it with no change. The
// two extra members are what the MMS strategy and the provider request need on
// top.
type TemplateMmsBodyContentParam struct {
	// Attachments carried by every send on this template, in order. A per-send
	// media_urls on the request replaces this list rather than adding to it, so a
	// template can hold a default creative and a caller can still send something
	// recipient-specific.
	Media []TemplateMediaItemParam `json:"media,omitzero"`
	// MMS subject line. Optional — most handsets render it above the body, some ignore
	// it entirely. Deliberately its own field rather than riding TemplateHeader: the
	// header is authored once and shared across every channel, and carries Meta's
	// 60-character cap plus its no-newline, no-emoji text rules, none of which
	// describe an MMS subject.
	Subject param.Opt[string] `json:"subject,omitzero"`
	TemplateBodyContentParam
}

func (r TemplateMmsBodyContentParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*TemplateMmsBodyContentParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

func TemplateRefParamOfTemplateRefObject(id string) TemplateRefUnionParam {
	var variant TemplateRefObjectParam
	variant.ID = id
	return TemplateRefUnionParam{OfTemplateRefObject: &variant}
}

func TemplateRefParamOfTemplateRefObject2(slug string) TemplateRefUnionParam {
	var variant TemplateRefObject2Param
	variant.Slug = slug
	return TemplateRefUnionParam{OfTemplateRefObject2: &variant}
}

func TemplateRefParamOfTemplateRefObject3(name string) TemplateRefUnionParam {
	var variant TemplateRefObject3Param
	variant.Name = name
	return TemplateRefUnionParam{OfTemplateRefObject3: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateRefUnionParam struct {
	OfTemplateRefObject  *TemplateRefObjectParam  `json:",omitzero,inline"`
	OfTemplateRefObject2 *TemplateRefObject2Param `json:",omitzero,inline"`
	OfTemplateRefObject3 *TemplateRefObject3Param `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateRefUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTemplateRefObject, u.OfTemplateRefObject2, u.OfTemplateRefObject3)
}
func (u *TemplateRefUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The property ID is required.
type TemplateRefObjectParam struct {
	ID string `json:"id" api:"required"`
	// Template name (mutually exclusive with id and slug)
	Name param.Opt[string] `json:"name,omitzero"`
	// Template slug (mutually exclusive with id and name): the stable name every
	// template on this account carries (GET /v3/templates lists them). Compared
	// case-insensitively.
	Slug param.Opt[string] `json:"slug,omitzero"`
	// Template variable parameters for personalization, keyed by variable name.
	//
	// Every variable the template declares is required; GET /v3/templates/{id} lists
	// them. Supplying a key the template does not declare is ignored.
	//
	// Media headers. A template whose header is an image (designed in WhatsApp Manager
	// and imported into Sent) declares a reserved header_image key. Its value is a
	// publicly reachable https URL that Meta fetches at send time — Sent does not host
	// the asset, and the sample approved with the template is not reused. The key is
	// derived from the header's media type, so header_video and header_document follow
	// the same shape when those formats ship.
	//
	// "parameters": { "header_image": "https://cdn.example.com/banner.jpg", "name":
	// "John Doe" }
	Parameters map[string]string `json:"parameters,omitzero"`
	paramObj
}

func (r TemplateRefObjectParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateRefObjectParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateRefObjectParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Slug is required.
type TemplateRefObject2Param struct {
	Slug string `json:"slug" api:"required"`
	// Template ID (mutually exclusive with slug and name)
	ID param.Opt[string] `json:"id,omitzero" format:"uuid"`
	// Template name (mutually exclusive with id and slug)
	Name param.Opt[string] `json:"name,omitzero"`
	// Template variable parameters for personalization, keyed by variable name.
	//
	// Every variable the template declares is required; GET /v3/templates/{id} lists
	// them. Supplying a key the template does not declare is ignored.
	//
	// Media headers. A template whose header is an image (designed in WhatsApp Manager
	// and imported into Sent) declares a reserved header_image key. Its value is a
	// publicly reachable https URL that Meta fetches at send time — Sent does not host
	// the asset, and the sample approved with the template is not reused. The key is
	// derived from the header's media type, so header_video and header_document follow
	// the same shape when those formats ship.
	//
	// "parameters": { "header_image": "https://cdn.example.com/banner.jpg", "name":
	// "John Doe" }
	Parameters map[string]string `json:"parameters,omitzero"`
	paramObj
}

func (r TemplateRefObject2Param) MarshalJSON() (data []byte, err error) {
	type shadow TemplateRefObject2Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateRefObject2Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Name is required.
type TemplateRefObject3Param struct {
	Name string `json:"name" api:"required"`
	// Template ID (mutually exclusive with slug and name)
	ID param.Opt[string] `json:"id,omitzero" format:"uuid"`
	// Template slug (mutually exclusive with id and name): the stable name every
	// template on this account carries (GET /v3/templates lists them). Compared
	// case-insensitively.
	Slug param.Opt[string] `json:"slug,omitzero"`
	// Template variable parameters for personalization, keyed by variable name.
	//
	// Every variable the template declares is required; GET /v3/templates/{id} lists
	// them. Supplying a key the template does not declare is ignored.
	//
	// Media headers. A template whose header is an image (designed in WhatsApp Manager
	// and imported into Sent) declares a reserved header_image key. Its value is a
	// publicly reachable https URL that Meta fetches at send time — Sent does not host
	// the asset, and the sample approved with the template is not reused. The key is
	// derived from the header's media type, so header_video and header_document follow
	// the same shape when those formats ship.
	//
	// "parameters": { "header_image": "https://cdn.example.com/banner.jpg", "name":
	// "John Doe" }
	Parameters map[string]string `json:"parameters,omitzero"`
	paramObj
}

func (r TemplateRefObject3Param) MarshalJSON() (data []byte, err error) {
	type shadow TemplateRefObject3Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateRefObject3Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVariable struct {
	// The variable's name, and the key callers use for it in a send request's
	// parameters object. Must start with a letter and hold only letters, digits and
	// underscores.
	Name  string                `json:"name" api:"required"`
	Props TemplateVariableProps `json:"props" api:"required"`
	// One of variable, link or media. Decides which Props fields are required.
	Type string `json:"type" api:"required"`
	// The variable's index, and the number its {{index:variable}} placeholder refers
	// to.
	//
	// Omitting it is only safe for a section holding a single variable. The field is a
	// non-nullable int, so every variable that leaves it out defaults to 0, and a
	// section with two such variables is refused by the unique-id rule ("variables
	// must have unique IDs"). Number them from 0 in the order they appear.
	ID int64 `json:"id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Props       respjson.Field
		Type        respjson.Field
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateVariable) RawJSON() string { return r.JSON.raw }
func (r *TemplateVariable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateVariable to a TemplateVariableParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateVariableParam.Overrides()
func (r TemplateVariable) ToParam() TemplateVariableParam {
	return param.Override[TemplateVariableParam](json.RawMessage(r.RawJSON()))
}

// The properties Name, Props, Type are required.
type TemplateVariableParam struct {
	// The variable's name, and the key callers use for it in a send request's
	// parameters object. Must start with a letter and hold only letters, digits and
	// underscores.
	Name  string                     `json:"name" api:"required"`
	Props TemplateVariablePropsParam `json:"props,omitzero" api:"required"`
	// One of variable, link or media. Decides which Props fields are required.
	Type string `json:"type" api:"required"`
	// The variable's index, and the number its {{index:variable}} placeholder refers
	// to.
	//
	// Omitting it is only safe for a section holding a single variable. The field is a
	// non-nullable int, so every variable that leaves it out defaults to 0, and a
	// section with two such variables is refused by the unique-id rule ("variables
	// must have unique IDs"). Number them from 0 in the order they appear.
	ID param.Opt[int64] `json:"id,omitzero"`
	paramObj
}

func (r TemplateVariableParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateVariableParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateVariableParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVariableProps struct {
	MediaType string `json:"mediaType" api:"required"`
	// Example value substituted into the template when previewing it and when
	// submitting it to Meta for review. Free text by nature, so the converter accepts
	// a JSON number or boolean here and normalizes it — see
	// JsonScalarToStringConverter for why — and guarantees it is always serialized
	// back out as a JSON string.
	Sample       string `json:"sample" api:"required"`
	URL          string `json:"url" api:"required"`
	VariableType string `json:"variableType" api:"required"`
	Alt          string `json:"alt" api:"nullable"`
	Regex        string `json:"regex" api:"nullable"`
	ShortURL     string `json:"shortUrl" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MediaType    respjson.Field
		Sample       respjson.Field
		URL          respjson.Field
		VariableType respjson.Field
		Alt          respjson.Field
		Regex        respjson.Field
		ShortURL     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateVariableProps) RawJSON() string { return r.JSON.raw }
func (r *TemplateVariableProps) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TemplateVariableProps to a TemplateVariablePropsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TemplateVariablePropsParam.Overrides()
func (r TemplateVariableProps) ToParam() TemplateVariablePropsParam {
	return param.Override[TemplateVariablePropsParam](json.RawMessage(r.RawJSON()))
}

// The properties MediaType, Sample, URL, VariableType are required.
type TemplateVariablePropsParam struct {
	MediaType string `json:"mediaType" api:"required"`
	// Example value substituted into the template when previewing it and when
	// submitting it to Meta for review. Free text by nature, so the converter accepts
	// a JSON number or boolean here and normalizes it — see
	// JsonScalarToStringConverter for why — and guarantees it is always serialized
	// back out as a JSON string.
	Sample       string            `json:"sample" api:"required"`
	URL          string            `json:"url" api:"required"`
	VariableType string            `json:"variableType" api:"required"`
	Alt          param.Opt[string] `json:"alt,omitzero"`
	Regex        param.Opt[string] `json:"regex,omitzero"`
	ShortURL     param.Opt[string] `json:"shortUrl,omitzero"`
	paramObj
}

func (r TemplateVariablePropsParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateVariablePropsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateVariablePropsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A paginated list of templates.
type TemplatesList struct {
	// Pagination metadata for list responses
	Pagination PaginationMeta `json:"pagination"`
	// The templates on this page.
	Templates []Template `json:"templates"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pagination  respjson.Field
		Templates   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatesList) RawJSON() string { return r.JSON.raw }
func (r *TemplatesList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateNewParams struct {
	// Template category: MARKETING, UTILITY, AUTHENTICATION (optional, auto-detected
	// if not provided)
	Category param.Opt[string] `json:"category,omitzero"`
	// Source of template creation (default: from-api)
	CreationSource param.Opt[string] `json:"creation_source,omitzero"`
	// Template language code (e.g., en_US) (optional, auto-detected if not provided)
	Language param.Opt[string] `json:"language,omitzero"`
	// Template display name (optional). When omitted or blank, a name is generated
	// from the template's content. It can be changed afterwards with PUT
	// /v3/templates/{id}.
	Name param.Opt[string] `json:"name,omitzero"`
	// Create this template automatically on every sender profile of the organization,
	// now and in future (default: false). Accepted only from an organization that has
	// been enabled for it, and only at creation — it cannot be changed afterwards.
	AutoCreateForSp param.Opt[bool] `json:"auto_create_for_sp,omitzero"`
	// Sandbox flag - when true, the operation is simulated without side effects Useful
	// for testing integrations without actual execution
	Sandbox param.Opt[bool] `json:"sandbox,omitzero"`
	// Whether to submit the template for review after creation (default: false)
	SubmitForReview param.Opt[bool]   `json:"submit_for_review,omitzero"`
	IdempotencyKey  param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID      param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	// Complete definition of a message template including header, body, footer, and
	// buttons
	Definition TemplateDefinitionParam `json:"definition,omitzero"`
	paramObj
}

func (r TemplateNewParams) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateGetParams struct {
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

type TemplateUpdateParams struct {
	// Template category: MARKETING, UTILITY, AUTHENTICATION
	Category param.Opt[string] `json:"category,omitzero"`
	// Template language code (e.g., en_US)
	Language param.Opt[string] `json:"language,omitzero"`
	// Template display name
	Name param.Opt[string] `json:"name,omitzero"`
	// Sandbox flag - when true, the operation is simulated without side effects Useful
	// for testing integrations without actual execution
	Sandbox param.Opt[bool] `json:"sandbox,omitzero"`
	// Whether to submit the template for review after updating (default: false)
	SubmitForReview param.Opt[bool]   `json:"submit_for_review,omitzero"`
	IdempotencyKey  param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID      param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	// Complete definition of a message template including header, body, footer, and
	// buttons
	Definition TemplateDefinitionParam `json:"definition,omitzero"`
	paramObj
}

func (r TemplateUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateListParams struct {
	// Optional category filter: MARKETING, UTILITY, AUTHENTICATION
	Category param.Opt[string] `query:"category,omitzero" json:"-"`
	// Accepted and ignored. It used to filter on the welcome-playground marker inside
	// a template's LOB details; that filter is gone and nothing reads this value, so
	// sending it neither narrows nor widens the result. Retained only so a client
	// still passing is_welcome_playground keeps binding instead of the request shape
	// changing under it.
	IsWelcomePlayground param.Opt[bool] `query:"is_welcome_playground,omitzero" json:"-"`
	// Optional search term for filtering templates
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// Optional status filter: APPROVED, PENDING, REJECTED
	Status param.Opt[string] `query:"status,omitzero" json:"-"`
	// Page number (1-indexed)
	Page param.Opt[int64] `query:"page,omitzero" json:"-"`
	// Number of items per page
	PageSize   param.Opt[int64]  `query:"page_size,omitzero" json:"-"`
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [TemplateListParams]'s query parameters as `url.Values`.
func (r TemplateListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type TemplateDeleteParams struct {
	// Whether to also delete the template from WhatsApp/Meta (optional, defaults to
	// false)
	DeleteFromMeta param.Opt[bool] `json:"delete_from_meta,omitzero"`
	// Sandbox flag - when true, the operation is simulated without side effects Useful
	// for testing integrations without actual execution
	Sandbox    param.Opt[bool]   `json:"sandbox,omitzero"`
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

func (r TemplateDeleteParams) MarshalJSON() (data []byte, err error) {
	type shadow TemplateDeleteParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
