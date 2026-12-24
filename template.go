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
// `PUT /v3/templates/{id}`. `definition` is either a legacy definition or an STL
// document (an object with `stlVersion`, see stl.schema.json). An STL template
// needs `name` and `language`; its optional `channel_definitions` gives channels
// STL documents of their own (for example `sms`), and `submit_for_review` submits
// it. It answers `content_format: content` with the STL under `pending` until a
// version is approved. An STL document that is not valid answers 400
// VALIDATION_001 with `details` keyed by the path inside it (for example
// `definition.buttons.0.url`, or `channel_definitions.sms.body` for a channel's
// own).
//
// Legacy definitions are deprecated and stop being accepted on 1 March 2027; write
// templates as STL (an object with `stlVersion`). A request whose `definition` is
// a legacy one is answered with the headers `Deprecation: true` and
// `Link: <https://sent.dm/stl/1.0/stl.schema.json>; rel="successor-version"`.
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
// name, category, language, status, and definition. For a template written as
// content (STL, `content_format: content`), `definition` is the STL document the
// template sends (null until a version is approved), `channel_definitions` holds
// the documents of channels with content of their own, and an edit not sent yet is
// under `pending`, with its own `definition` and `channel_definitions`. The
// `version` query parameter returns that version's `definition` and
// `channel_definitions` (404 when the template has no such version, 400 for a
// legacy template or a number below 1); `status`, `channels` and `pending` still
// describe what the template sends, and `version` in the response is the number
// `definition` shows. Example:
// `"definition": { "stlVersion": "1.0", "body": "Your order shipped" }`.
func (r *TemplateService) Get(ctx context.Context, id string, params TemplateGetParams, opts ...option.RequestOption) (res *APIResponseTemplate, err error) {
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/templates/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Updates an existing template's name, category, language, definition, or submits
// it for review. While a legacy template is in review (status PENDING, or any
// channel awaiting a verdict) its definition, category and language are frozen and
// a resubmission is refused — those requests answer 409 CONFLICT_006. The display
// name stays editable throughout.
//
// A legacy template's `definition`, `category` and `language` are editable only
// from status DRAFT, REJECTED or APPROVED. An edit to any of them on a legacy
// template in another state (PAUSED, DISABLED or REVOKED) is refused with 400
// VALIDATION_001 and the detail "Template (except display name) cannot be updated
// unless it is in draft or rejected status"; `name` stays editable in every state.
// `submit_for_review` on a PAUSED, DISABLED or REVOKED template is accepted and
// answers 200, but opens no review and does not move the status — only the
// reviewer can reinstate it.
//
// For legacy templates, save edits first and request review separately.
// `submit_for_review: true` submits the stored version and can return 200 without
// applying other edits. Changes to approved content take effect immediately.
// Channels in re-review stop sending until approved again. A requested
// AUTHENTICATION category becomes UTILITY when the new or retained definition has
// a header.
//
// Protected onboarding templates can return 400 BUSINESS*030. Legacy display names
// reserve the `sent*` prefix.
//
// None of those status rules applies to an STL template: its draft is editable in
// any state, also while a version is in review, and what it sends changes only
// once a submitted version is approved.
//
// An STL template (`content_format: content`) takes `definition` as an STL
// document (an object with `stlVersion`, see stl.schema.json), and
// `channel_definitions` for channels with a document of their own (for example
// `rcs`; a null value takes it away). Either replaces the draft;
// `submit_for_review` then submits it as the next version, or answers the version
// already submitted when nothing changed. An STL document that is not valid
// answers 400 VALIDATION_001 with `details` keyed by the path inside it (for
// example `definition.buttons.0.url`, or `channel_definitions.rcs.body`). A
// document that fails that schema check writes nothing; a submit refused for
// readiness keeps the draft just saved (and `name` and `category`; a new
// `language` is put back and nothing is submitted in it). An STL `definition` or
// `channel_definitions` on a legacy template answers 400 VALIDATION_001, and a
// legacy `definition` on an STL template answers 409 CONFLICT_026.
//
// Legacy definitions are deprecated and stop being accepted on 1 March 2027; write
// templates as STL (an object with `stlVersion`). A request whose `definition` is
// a legacy one is answered with the headers `Deprecation: true` and
// `Link: <https://sent.dm/stl/1.0/stl.schema.json>; rel="successor-version"`.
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

// Soft-deletes a template and can remove its automatic profile copies. Protected
// onboarding and required auto-reply templates return 400 BUSINESS_030.
// `delete_from_meta: true` requests best-effort Meta cleanup, skipped for
// non-imported drafts and previously deleted templates. An STL template's Meta
// templates (one for each version registered with Meta) are deleted only with
// `delete_from_meta: true`; one another template still sends with (an account
// sharing the WhatsApp Business Account), or one Meta fails to delete, is left at
// Meta. A 204 confirms local deletion only.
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
	// For a template written as content (STL): the content each channel sends in place
	// of definition, by channel (sms, mms, whatsapp, rcs). A channel not listed sends
	// definition. Omitted for every other template.
	ChannelDefinitions map[string]TemplateChannelDefinitionUnion `json:"channel_definitions" api:"nullable"`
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
	// legacy for a template with a definition, or content for one written as content
	// (STL)
	ContentFormat string `json:"content_format"`
	// When the template was created
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The template's content per channel, in the shape a create or an update takes, so
	// a caller can read what the template says before it sends it.
	Definition TemplateDefinitionUnion `json:"definition" api:"nullable"`
	// Whether the template is published and active
	IsPublished bool `json:"is_published"`
	// Template language code (e.g., en_US)
	Language string `json:"language"`
	// Template display name
	Name string `json:"name"`
	// An edit of a template that is not what the template sends yet.
	Pending TemplatePending `json:"pending" api:"nullable"`
	// The template's slug: a stable, URL-safe name a send can use in place of the id
	// (template.slug on POST /v3/messages). Given at creation from the name and never
	// changed.
	Slug string `json:"slug" api:"nullable"`
	// Template status: DRAFT, PENDING, APPROVED, REJECTED, PAUSED, DISABLED or
	// REVOKED. A template created with submit_for_review: false starts as DRAFT and
	// stays there until it is submitted.
	//
	// Describes what the template sends, as do channels and variables: while an edit
	// of an approved template is in review, or after it was rejected, the template
	// stays APPROVED and keeps sending its approved content, and the edit is described
	// by pending.
	Status string `json:"status"`
	// When the template was last updated
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Template variables for personalization
	Variables []string `json:"variables" api:"nullable"`
	// For a template written as content (STL): the number of the version definition
	// shows, the one the template sends or the one asked for with ?version=. Absent
	// for a legacy template, and while no version is sent.
	Version int64 `json:"version" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CustomerID          respjson.Field
		ID                  respjson.Field
		AutoReplyAction     respjson.Field
		AutoReplyChannel    respjson.Field
		AutoReplyNumberType respjson.Field
		AutoReplySender     respjson.Field
		Category            respjson.Field
		ChannelDefinitions  respjson.Field
		Channels            respjson.Field
		ContentFormat       respjson.Field
		CreatedAt           respjson.Field
		Definition          respjson.Field
		IsPublished         respjson.Field
		Language            respjson.Field
		Name                respjson.Field
		Pending             respjson.Field
		Slug                respjson.Field
		Status              respjson.Field
		UpdatedAt           respjson.Field
		Variables           respjson.Field
		Version             respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Template) RawJSON() string { return r.JSON.raw }
func (r *Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionUnion contains all possible properties and values from
// [TemplateDefinition], [TemplateChannelDefinitionStlMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplateChannelDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplateChannelDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton],
	// [[]TemplateChannelDefinitionStlMessageButton]
	Buttons TemplateChannelDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplateChannelDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplateChannelDefinitionUnionHeader `json:"header"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	StlVersion string `json:"stlVersion"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Auth TemplateChannelDefinitionStlMessageAuth `json:"auth"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Card TemplateChannelDefinitionStlMessageCard `json:"card"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Carousel TemplateChannelDefinitionStlMessageCarousel `json:"carousel"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Contact TemplateChannelDefinitionStlMessageContact `json:"contact"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Format string `json:"format"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Link TemplateChannelDefinitionStlMessageLink `json:"link"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	List TemplateChannelDefinitionStlMessageList `json:"list"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Location TemplateChannelDefinitionStlMessageLocation `json:"location"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Media []TemplateChannelDefinitionStlMessageMedia `json:"media"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Offer TemplateChannelDefinitionStlMessageOffer `json:"offer"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Subject string `json:"subject"`
	// This field is from variant [TemplateChannelDefinitionStlMessage].
	Template TemplateChannelDefinitionStlMessageTemplate `json:"template"`
	JSON     struct {
		Body                 respjson.Field
		AuthenticationConfig respjson.Field
		Buttons              respjson.Field
		DefinitionVersion    respjson.Field
		Footer               respjson.Field
		Header               respjson.Field
		StlVersion           respjson.Field
		Auth                 respjson.Field
		Card                 respjson.Field
		Carousel             respjson.Field
		Contact              respjson.Field
		Format               respjson.Field
		Link                 respjson.Field
		List                 respjson.Field
		Location             respjson.Field
		Media                respjson.Field
		Offer                respjson.Field
		Subject              respjson.Field
		Template             respjson.Field
		raw                  string
	} `json:"-"`
}

func (u TemplateChannelDefinitionUnion) AsTemplateDefinition() (v TemplateDefinition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateChannelDefinitionUnion) AsStlMessage() (v TemplateChannelDefinitionStlMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateChannelDefinitionUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateChannelDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionUnionBody is an implicit subunion of
// [TemplateChannelDefinitionUnion]. TemplateChannelDefinitionUnionBody provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateChannelDefinitionUnionBody struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateBody].
	Mms TemplateMmsBodyContent `json:"mms"`
	// This field is from variant [TemplateBody].
	MultiChannel TemplateBodyContent `json:"multiChannel"`
	// This field is from variant [TemplateBody].
	Rcs TemplateBodyContent `json:"rcs"`
	// This field is from variant [TemplateBody].
	SMS TemplateBodyContent `json:"sms"`
	// This field is from variant [TemplateBody].
	Whatsapp TemplateBodyContent `json:"whatsapp"`
	JSON     struct {
		OfString     respjson.Field
		Mms          respjson.Field
		MultiChannel respjson.Field
		Rcs          respjson.Field
		SMS          respjson.Field
		Whatsapp     respjson.Field
		raw          string
	} `json:"-"`
}

func (r *TemplateChannelDefinitionUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionUnionButtons is an implicit subunion of
// [TemplateChannelDefinitionUnion]. TemplateChannelDefinitionUnionButtons provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfTemplateButtonArray
// OfTemplateChannelDefinitionStlMessageButtons]
type TemplateChannelDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a
	// [[]TemplateChannelDefinitionStlMessageButton] instead of an object.
	OfTemplateChannelDefinitionStlMessageButtons []TemplateChannelDefinitionStlMessageButton `json:",inline"`
	JSON                                         struct {
		OfTemplateButtonArray                        respjson.Field
		OfTemplateChannelDefinitionStlMessageButtons respjson.Field
		raw                                          string
	} `json:"-"`
}

func (r *TemplateChannelDefinitionUnionButtons) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionUnionFooter is an implicit subunion of
// [TemplateChannelDefinitionUnion]. TemplateChannelDefinitionUnionFooter provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateChannelDefinitionUnionFooter struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateFooter].
	Template string `json:"template"`
	// This field is from variant [TemplateFooter].
	Type string `json:"type"`
	// This field is from variant [TemplateFooter].
	Variables []TemplateVariable `json:"variables"`
	JSON      struct {
		OfString  respjson.Field
		Template  respjson.Field
		Type      respjson.Field
		Variables respjson.Field
		raw       string
	} `json:"-"`
}

func (r *TemplateChannelDefinitionUnionFooter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionUnionHeader is an implicit subunion of
// [TemplateChannelDefinitionUnion]. TemplateChannelDefinitionUnionHeader provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateChannelDefinitionUnionHeader struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateHeader].
	Template string `json:"template"`
	// This field is from variant [TemplateHeader].
	ExampleURL string `json:"example_url"`
	// This field is from variant [TemplateHeader].
	Location TemplateHeaderLocation `json:"location"`
	// This field is from variant [TemplateHeader].
	StaticResource bool `json:"static_resource"`
	// This field is from variant [TemplateHeader].
	Type string `json:"type"`
	// This field is from variant [TemplateHeader].
	Variables []TemplateVariable `json:"variables"`
	JSON      struct {
		OfString       respjson.Field
		Template       respjson.Field
		ExampleURL     respjson.Field
		Location       respjson.Field
		StaticResource respjson.Field
		Type           respjson.Field
		Variables      respjson.Field
		raw            string
	} `json:"-"`
}

func (r *TemplateChannelDefinitionUnionHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
type TemplateChannelDefinitionStlMessage struct {
	// Aliases: Body, SMS body, Text, Caption, Content, Description, Prompt, Paragraph.
	// Group: Text and length limits. Usage: Map it to the channel's main text field
	// (body, text, caption, card description or list prompt). Show the main message
	// text; every channel supports it, so never remove it.
	Body string `json:"body" api:"required"`
	// Aliases: none. Group: none (document). Usage: Read it first to choose the
	// parsing rules for the rest of the message. Never remove it.
	//
	// Any of "1.0".
	StlVersion string `json:"stlVersion" api:"required"`
	// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
	// it to the WhatsApp authentication template or an RCS one-time code read by the
	// SMS Retriever API. Give the recipient a one-time code; where a channel has no
	// code feature, a good candidate to fall back to a code in the body.
	Auth TemplateChannelDefinitionStlMessageAuth `json:"auth"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []TemplateChannelDefinitionStlMessageButton `json:"buttons"`
	Card    TemplateChannelDefinitionStlMessageCard     `json:"card"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel TemplateChannelDefinitionStlMessageCarousel `json:"carousel"`
	Contact  TemplateChannelDefinitionStlMessageContact  `json:"contact"`
	// Aliases: Footer. Group: Footer. Usage: Map it to the WhatsApp footer. Show a
	// short static note under the body; a good candidate for removal, or for folding
	// into the body, elsewhere.
	Footer string `json:"footer"`
	// Aliases: Formatting; Markdown (markdown). Group: Text formatting. Usage: Read it
	// to turn STL marks in the text into the channel's markup. Where a channel has no
	// formatting, strip the marks and keep the words; a good candidate to simplify to
	// plain.
	//
	// Any of "plain", "markdown".
	Format string `json:"format"`
	// Aliases: Header, Bubble title. Group: Header. Usage: Map it to the WhatsApp text
	// header, the RCS card title, or the Apple bubble title (on a text message, its
	// bold subject). Show a short title above the body; a good candidate to fold into
	// the first line of the body where a channel has no header.
	Header string `json:"header"`
	// Aliases: Link preview, Rich link, URL message. Group: Other message types.
	// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
	// Show a web page as a tappable preview; elsewhere a good candidate to simplify
	// into the URL in the body.
	Link TemplateChannelDefinitionStlMessageLink `json:"link"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     TemplateChannelDefinitionStlMessageList     `json:"list"`
	Location TemplateChannelDefinitionStlMessageLocation `json:"location"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []TemplateChannelDefinitionStlMessageMedia `json:"media"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer TemplateChannelDefinitionStlMessageOffer `json:"offer"`
	// Aliases: Subject, MMS subject. Group: Header. Usage: Map it to the MMS subject
	// line. Show a short line above the message where the channel has a subject;
	// channels without one ignore it, so never fold it into the body.
	Subject string `json:"subject"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template TemplateChannelDefinitionStlMessageTemplate `json:"template"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		StlVersion  respjson.Field
		Auth        respjson.Field
		Buttons     respjson.Field
		Card        respjson.Field
		Carousel    respjson.Field
		Contact     respjson.Field
		Footer      respjson.Field
		Format      respjson.Field
		Header      respjson.Field
		Link        respjson.Field
		List        respjson.Field
		Location    respjson.Field
		Media       respjson.Field
		Offer       respjson.Field
		Subject     respjson.Field
		Template    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessage) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
type TemplateChannelDefinitionStlMessageAuth struct {
	// Aliases: OTP code. Group: Payments and authentication. Usage: Map it to the
	// one-time code (on WhatsApp, the only variable). Give the recipient the code;
	// never remove it.
	Code string `json:"code" api:"required"`
	// Aliases: OTP (otp). Group: Payments and authentication. Usage: Read it to choose
	// the kind of authentication; STL 1.0 has one-time codes only. Never remove it.
	//
	// Any of "otp".
	Method string `json:"method" api:"required"`
	// Aliases: Supported apps, Autofill apps. Group: Payments and authentication.
	// Usage: Map it to WhatsApp's supported apps for a one-tap button. Needed for
	// one-tap; other channels ignore it today.
	Apps []TemplateChannelDefinitionStlMessageAuthApp `json:"apps"`
	// Aliases: OTP button; Copy code (copyCode); One-tap (oneTap). Group: Payments and
	// authentication. Usage: Map it to the WhatsApp authentication button type. Let
	// the recipient copy or autofill the code in one tap; drop it on channels without
	// code buttons.
	//
	// Any of "copyCode", "oneTap".
	Delivery string `json:"delivery"`
	// Aliases: Code expiration, Expiry note. Group: Payments and authentication.
	// Usage: Map it to the expiry footer WhatsApp adds ("This code expires in 10
	// minutes."). Say how long the code lasts; other channels ignore it, since their
	// text is the body.
	ExpiryMinutes int64 `json:"expiryMinutes"`
	// Aliases: Button label. Group: Payments and authentication. Usage: Map it to the
	// label of the code button. Name the action; channels that set their own label
	// ignore it.
	Label string `json:"label"`
	// Aliases: Security recommendation. Group: Payments and authentication. Usage: Map
	// it to the security line WhatsApp adds after the code ("For your security, do not
	// share this code."). Warn the recipient not to share the code; other channels
	// ignore it, since their text is the body.
	SecurityNote bool `json:"securityNote"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code          respjson.Field
		Method        respjson.Field
		Apps          respjson.Field
		Delivery      respjson.Field
		ExpiryMinutes respjson.Field
		Label         respjson.Field
		SecurityNote  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageAuth) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageAuthApp struct {
	// Aliases: Package name. Group: Payments and authentication. Usage: Map it to the
	// Android package name of the app that fills in the code. Name the app; never
	// remove it.
	PackageName string `json:"packageName" api:"required"`
	// Aliases: App signature hash. Group: Payments and authentication. Usage: Map it
	// to the app's 11-character signing-key hash, the one Android's SMS Retriever
	// uses. Prove the app is the one named; never remove it.
	SignatureHash string `json:"signatureHash" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PackageName   respjson.Field
		SignatureHash respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageAuthApp) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageAuthApp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplateChannelDefinitionStlMessageButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                            `json:"flowId"`
	Location TemplateChannelDefinitionStlMessageButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateChannelDefinitionStlMessageButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateChannelDefinitionStlMessageButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateChannelDefinitionStlMessageButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionStlMessageButtonLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateChannelDefinitionStlMessageButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateChannelDefinitionStlMessageButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateChannelDefinitionStlMessageButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateChannelDefinitionStlMessageButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateChannelDefinitionStlMessageButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionStlMessageButtonLocationLongitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateChannelDefinitionStlMessageButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateChannelDefinitionStlMessageButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateChannelDefinitionStlMessageButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateChannelDefinitionStlMessageButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateChannelDefinitionStlMessageButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateChannelDefinitionStlMessageCardButton `json:"buttons"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout TemplateChannelDefinitionStlMessageCardLayout `json:"layout"`
	Media  TemplateChannelDefinitionStlMessageCardMedia  `json:"media"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Buttons     respjson.Field
		Layout      respjson.Field
		Media       respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCard) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplateChannelDefinitionStlMessageCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                `json:"flowId"`
	Location TemplateChannelDefinitionStlMessageCardButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateChannelDefinitionStlMessageCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCardButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateChannelDefinitionStlMessageCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateChannelDefinitionStlMessageCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCardButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionStlMessageCardButtonLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateChannelDefinitionStlMessageCardButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionStlMessageCardButtonLocationLongitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateChannelDefinitionStlMessageCardButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type TemplateChannelDefinitionStlMessageCardLayout struct {
	// Aliases: Media height. Group: Rich card. Usage: Map it to the RCS media height
	// (short 112, medium 168, tall 264 DP). Size the card's media; drop it elsewhere.
	//
	// Any of "short", "medium", "tall".
	MediaHeight string `json:"mediaHeight"`
	// Aliases: Card orientation. Group: Rich card. Usage: Map it to the RCS card
	// orientation. Put the media above or beside the text; drop it elsewhere.
	//
	// Any of "vertical", "horizontal".
	Orientation string `json:"orientation"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MediaHeight respjson.Field
		Orientation respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCardLayout) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageCardLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
// carousel or a Telegram media group or slideshow. Show several cards to swipe
// through; where a channel has no carousel, a good candidate to cut to its first
// card or to turn into a list.
type TemplateChannelDefinitionStlMessageCarousel struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []TemplateChannelDefinitionStlMessageCarouselCard `json:"cards" api:"required"`
	// Aliases: Card width. Group: Carousel. Usage: Map it to the RCS carousel card
	// width (small 180 DP, medium 296 DP). Size the cards; drop it on every other
	// channel.
	//
	// Any of "small", "medium".
	Width string `json:"width"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cards       respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCarousel) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageCarousel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageCarouselCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateChannelDefinitionStlMessageCarouselCardButton `json:"buttons"`
	Media   TemplateChannelDefinitionStlMessageCarouselCardMedia    `json:"media"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Buttons     respjson.Field
		Media       respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCarouselCard) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageCarouselCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplateChannelDefinitionStlMessageCarouselCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                        `json:"flowId"`
	Location TemplateChannelDefinitionStlMessageCarouselCardButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCarouselCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageCarouselCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateChannelDefinitionStlMessageCarouselCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCarouselCardButtonEvent) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateChannelDefinitionStlMessageCarouselCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageCarouselCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCarouselCardButtonLocation) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateChannelDefinitionStlMessageCarouselCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageCarouselCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageCarouselCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageCarouselCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageContact struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// name. Name the contact; never remove it.
	Name string `json:"name" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// phone number. Let the recipient save or call the number; keep it where the
	// channel's card takes one.
	Phone string `json:"phone"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Phone       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageContact) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
type TemplateChannelDefinitionStlMessageLink struct {
	// Aliases: none. Group: Other message types. Usage: Map it to the previewed page's
	// address. Open the page; never remove it.
	URL string `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageLink) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
type TemplateChannelDefinitionStlMessageList struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []TemplateChannelDefinitionStlMessageListSection `json:"sections" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sections    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageList) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageListSection struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []TemplateChannelDefinitionStlMessageListSectionItem `json:"items" api:"required"`
	// Aliases: Multi-select. Group: Lists and pickers. Usage: Map it to the Apple
	// per-section multi-select flag. Let the recipient pick more than one option;
	// where a channel allows one pick only, a good candidate to remove.
	Multiple bool `json:"multiple"`
	// Aliases: Section title. Group: Lists and pickers. Usage: Map it to the Apple
	// list picker section title. Name a group of options; drop it where a channel has
	// no sections.
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Multiple    respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageListSection) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageListSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageListSectionItem struct {
	// Aliases: none. Group: Lists and pickers. Usage: Send it back as the answer when
	// the option is picked. Keep it on every channel that has lists.
	ID string `json:"id" api:"required"`
	// Aliases: Item title. Group: Lists and pickers. Usage: Map it to the option's
	// text. Name the option; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Item image. Group: Lists and pickers. Usage: Map it to the Apple list
	// picker item image (60×60 pt, 180 px @3x). Show a picture beside the option; drop
	// it on Viber.
	Image string `json:"image" format:"uri"`
	// Aliases: Item subtitle. Group: Lists and pickers. Usage: Map it to the WhatsApp
	// list row description (72 characters) or the Apple list picker item subtitle. Add
	// a second line to the option; drop it on Viber.
	Subtitle string `json:"subtitle"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Title       respjson.Field
		Image       respjson.Field
		Subtitle    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageListSectionItem) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageListSectionItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateChannelDefinitionStlMessageLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateChannelDefinitionStlMessageLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionStlMessageLocationLatitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateChannelDefinitionStlMessageLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateChannelDefinitionStlMessageLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateChannelDefinitionStlMessageLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateChannelDefinitionStlMessageLocationLatitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateChannelDefinitionStlMessageLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateChannelDefinitionStlMessageLocationLongitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateChannelDefinitionStlMessageLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateChannelDefinitionStlMessageLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateChannelDefinitionStlMessageLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateChannelDefinitionStlMessageLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateChannelDefinitionStlMessageLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type TemplateChannelDefinitionStlMessageOffer struct {
	// Aliases: Countdown timer. Group: Commerce and offers. Usage: Map it to the
	// offer's countdown timer (WhatsApp's has_expiration). Show the time left; false
	// shows no expiry, and an offer without a countdown may leave out expiry.
	Countdown bool `json:"countdown"`
	// Aliases: Expiry date. Group: Commerce and offers. Usage: Map it to the offer's
	// expiry date. Say when the offer ends. May be a variable ({{name}}) filled with
	// an ISO 8601 date-time per send. Required unless countdown is false.
	Expiry any `json:"expiry"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Countdown   respjson.Field
		Expiry      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageOffer) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type TemplateChannelDefinitionStlMessageTemplate struct {
	// Aliases: Template category. Group: Approved templates and free-form messages.
	// Usage: Map it to the template category for review, and check category-only
	// features against it (a carousel is marketing only; a location header is utility
	// and marketing only). Drop it on free-form channels.
	//
	// Any of "marketing", "utility", "authentication".
	Category string `json:"category"`
	// Aliases: Template name. Group: Approved templates and free-form messages. Usage:
	// Map it to the template name when submitting for approval. Not used on free-form
	// channels; drop it there.
	Name string `json:"name"`
	// Aliases: Variables. Group: Approved templates and free-form messages. Usage:
	// Read it to find each {{name}} in the text and its example value; send the
	// examples for template review and fill the real values at send time. Keep it on
	// every channel that sends personalized text.
	Variables map[string]TemplateChannelDefinitionStlMessageTemplateVariable `json:"variables"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Category    respjson.Field
		Name        respjson.Field
		Variables   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageTemplate) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateChannelDefinitionStlMessageTemplateVariable struct {
	// Aliases: Sample value. Group: Approved templates and free-form messages. Usage:
	// Send it as the variable's sample for template review, and show it in previews.
	// Not needed on free-form channels.
	Example string `json:"example" api:"required"`
	// Aliases: Fallback value, Saved value. Group: Approved templates and free-form
	// messages. Usage: Fill the variable with it when a send gives no value, so the
	// variable is optional; a send that gives one overrides it. Leave it out to make
	// every send give a value.
	Default string `json:"default"`
	// Aliases: Format, Validation, Regex. Group: Approved templates and free-form
	// messages. Usage: Refuse a send whose value for the variable does not match this
	// regular expression, which is not anchored: write ^ and $ to match the whole
	// value. The example and the default must match it. Only for a variable standing
	// for text; a file's address, a coordinate or a date-time has its own format.
	Pattern string `json:"pattern"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Example     respjson.Field
		Default     respjson.Field
		Pattern     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateChannelDefinitionStlMessageTemplateVariable) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelDefinitionStlMessageTemplateVariable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionUnion contains all possible properties and values from
// [TemplateDefinition], [TemplateDefinitionStlMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplateDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplateDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton],
	// [[]TemplateDefinitionStlMessageButton]
	Buttons TemplateDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplateDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplateDefinitionUnionHeader `json:"header"`
	// This field is from variant [TemplateDefinitionStlMessage].
	StlVersion string `json:"stlVersion"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Auth TemplateDefinitionStlMessageAuth `json:"auth"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Card TemplateDefinitionStlMessageCard `json:"card"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Carousel TemplateDefinitionStlMessageCarousel `json:"carousel"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Contact TemplateDefinitionStlMessageContact `json:"contact"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Format string `json:"format"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Link TemplateDefinitionStlMessageLink `json:"link"`
	// This field is from variant [TemplateDefinitionStlMessage].
	List TemplateDefinitionStlMessageList `json:"list"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Location TemplateDefinitionStlMessageLocation `json:"location"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Media []TemplateDefinitionStlMessageMedia `json:"media"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Offer TemplateDefinitionStlMessageOffer `json:"offer"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Subject string `json:"subject"`
	// This field is from variant [TemplateDefinitionStlMessage].
	Template TemplateDefinitionStlMessageTemplate `json:"template"`
	JSON     struct {
		Body                 respjson.Field
		AuthenticationConfig respjson.Field
		Buttons              respjson.Field
		DefinitionVersion    respjson.Field
		Footer               respjson.Field
		Header               respjson.Field
		StlVersion           respjson.Field
		Auth                 respjson.Field
		Card                 respjson.Field
		Carousel             respjson.Field
		Contact              respjson.Field
		Format               respjson.Field
		Link                 respjson.Field
		List                 respjson.Field
		Location             respjson.Field
		Media                respjson.Field
		Offer                respjson.Field
		Subject              respjson.Field
		Template             respjson.Field
		raw                  string
	} `json:"-"`
}

func (u TemplateDefinitionUnion) AsTemplateDefinition() (v TemplateDefinition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateDefinitionUnion) AsStlMessage() (v TemplateDefinitionStlMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateDefinitionUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionUnionBody is an implicit subunion of
// [TemplateDefinitionUnion]. TemplateDefinitionUnionBody provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateDefinitionUnionBody struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateBody].
	Mms TemplateMmsBodyContent `json:"mms"`
	// This field is from variant [TemplateBody].
	MultiChannel TemplateBodyContent `json:"multiChannel"`
	// This field is from variant [TemplateBody].
	Rcs TemplateBodyContent `json:"rcs"`
	// This field is from variant [TemplateBody].
	SMS TemplateBodyContent `json:"sms"`
	// This field is from variant [TemplateBody].
	Whatsapp TemplateBodyContent `json:"whatsapp"`
	JSON     struct {
		OfString     respjson.Field
		Mms          respjson.Field
		MultiChannel respjson.Field
		Rcs          respjson.Field
		SMS          respjson.Field
		Whatsapp     respjson.Field
		raw          string
	} `json:"-"`
}

func (r *TemplateDefinitionUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionUnionButtons is an implicit subunion of
// [TemplateDefinitionUnion]. TemplateDefinitionUnionButtons provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfTemplateButtonArray OfTemplateDefinitionStlMessageButtons]
type TemplateDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a
	// [[]TemplateDefinitionStlMessageButton] instead of an object.
	OfTemplateDefinitionStlMessageButtons []TemplateDefinitionStlMessageButton `json:",inline"`
	JSON                                  struct {
		OfTemplateButtonArray                 respjson.Field
		OfTemplateDefinitionStlMessageButtons respjson.Field
		raw                                   string
	} `json:"-"`
}

func (r *TemplateDefinitionUnionButtons) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionUnionFooter is an implicit subunion of
// [TemplateDefinitionUnion]. TemplateDefinitionUnionFooter provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateDefinitionUnionFooter struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateFooter].
	Template string `json:"template"`
	// This field is from variant [TemplateFooter].
	Type string `json:"type"`
	// This field is from variant [TemplateFooter].
	Variables []TemplateVariable `json:"variables"`
	JSON      struct {
		OfString  respjson.Field
		Template  respjson.Field
		Type      respjson.Field
		Variables respjson.Field
		raw       string
	} `json:"-"`
}

func (r *TemplateDefinitionUnionFooter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionUnionHeader is an implicit subunion of
// [TemplateDefinitionUnion]. TemplateDefinitionUnionHeader provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateDefinitionUnionHeader struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateHeader].
	Template string `json:"template"`
	// This field is from variant [TemplateHeader].
	ExampleURL string `json:"example_url"`
	// This field is from variant [TemplateHeader].
	Location TemplateHeaderLocation `json:"location"`
	// This field is from variant [TemplateHeader].
	StaticResource bool `json:"static_resource"`
	// This field is from variant [TemplateHeader].
	Type string `json:"type"`
	// This field is from variant [TemplateHeader].
	Variables []TemplateVariable `json:"variables"`
	JSON      struct {
		OfString       respjson.Field
		Template       respjson.Field
		ExampleURL     respjson.Field
		Location       respjson.Field
		StaticResource respjson.Field
		Type           respjson.Field
		Variables      respjson.Field
		raw            string
	} `json:"-"`
}

func (r *TemplateDefinitionUnionHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
type TemplateDefinitionStlMessage struct {
	// Aliases: Body, SMS body, Text, Caption, Content, Description, Prompt, Paragraph.
	// Group: Text and length limits. Usage: Map it to the channel's main text field
	// (body, text, caption, card description or list prompt). Show the main message
	// text; every channel supports it, so never remove it.
	Body string `json:"body" api:"required"`
	// Aliases: none. Group: none (document). Usage: Read it first to choose the
	// parsing rules for the rest of the message. Never remove it.
	//
	// Any of "1.0".
	StlVersion string `json:"stlVersion" api:"required"`
	// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
	// it to the WhatsApp authentication template or an RCS one-time code read by the
	// SMS Retriever API. Give the recipient a one-time code; where a channel has no
	// code feature, a good candidate to fall back to a code in the body.
	Auth TemplateDefinitionStlMessageAuth `json:"auth"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []TemplateDefinitionStlMessageButton `json:"buttons"`
	Card    TemplateDefinitionStlMessageCard     `json:"card"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel TemplateDefinitionStlMessageCarousel `json:"carousel"`
	Contact  TemplateDefinitionStlMessageContact  `json:"contact"`
	// Aliases: Footer. Group: Footer. Usage: Map it to the WhatsApp footer. Show a
	// short static note under the body; a good candidate for removal, or for folding
	// into the body, elsewhere.
	Footer string `json:"footer"`
	// Aliases: Formatting; Markdown (markdown). Group: Text formatting. Usage: Read it
	// to turn STL marks in the text into the channel's markup. Where a channel has no
	// formatting, strip the marks and keep the words; a good candidate to simplify to
	// plain.
	//
	// Any of "plain", "markdown".
	Format string `json:"format"`
	// Aliases: Header, Bubble title. Group: Header. Usage: Map it to the WhatsApp text
	// header, the RCS card title, or the Apple bubble title (on a text message, its
	// bold subject). Show a short title above the body; a good candidate to fold into
	// the first line of the body where a channel has no header.
	Header string `json:"header"`
	// Aliases: Link preview, Rich link, URL message. Group: Other message types.
	// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
	// Show a web page as a tappable preview; elsewhere a good candidate to simplify
	// into the URL in the body.
	Link TemplateDefinitionStlMessageLink `json:"link"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     TemplateDefinitionStlMessageList     `json:"list"`
	Location TemplateDefinitionStlMessageLocation `json:"location"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []TemplateDefinitionStlMessageMedia `json:"media"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer TemplateDefinitionStlMessageOffer `json:"offer"`
	// Aliases: Subject, MMS subject. Group: Header. Usage: Map it to the MMS subject
	// line. Show a short line above the message where the channel has a subject;
	// channels without one ignore it, so never fold it into the body.
	Subject string `json:"subject"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template TemplateDefinitionStlMessageTemplate `json:"template"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		StlVersion  respjson.Field
		Auth        respjson.Field
		Buttons     respjson.Field
		Card        respjson.Field
		Carousel    respjson.Field
		Contact     respjson.Field
		Footer      respjson.Field
		Format      respjson.Field
		Header      respjson.Field
		Link        respjson.Field
		List        respjson.Field
		Location    respjson.Field
		Media       respjson.Field
		Offer       respjson.Field
		Subject     respjson.Field
		Template    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessage) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
type TemplateDefinitionStlMessageAuth struct {
	// Aliases: OTP code. Group: Payments and authentication. Usage: Map it to the
	// one-time code (on WhatsApp, the only variable). Give the recipient the code;
	// never remove it.
	Code string `json:"code" api:"required"`
	// Aliases: OTP (otp). Group: Payments and authentication. Usage: Read it to choose
	// the kind of authentication; STL 1.0 has one-time codes only. Never remove it.
	//
	// Any of "otp".
	Method string `json:"method" api:"required"`
	// Aliases: Supported apps, Autofill apps. Group: Payments and authentication.
	// Usage: Map it to WhatsApp's supported apps for a one-tap button. Needed for
	// one-tap; other channels ignore it today.
	Apps []TemplateDefinitionStlMessageAuthApp `json:"apps"`
	// Aliases: OTP button; Copy code (copyCode); One-tap (oneTap). Group: Payments and
	// authentication. Usage: Map it to the WhatsApp authentication button type. Let
	// the recipient copy or autofill the code in one tap; drop it on channels without
	// code buttons.
	//
	// Any of "copyCode", "oneTap".
	Delivery string `json:"delivery"`
	// Aliases: Code expiration, Expiry note. Group: Payments and authentication.
	// Usage: Map it to the expiry footer WhatsApp adds ("This code expires in 10
	// minutes."). Say how long the code lasts; other channels ignore it, since their
	// text is the body.
	ExpiryMinutes int64 `json:"expiryMinutes"`
	// Aliases: Button label. Group: Payments and authentication. Usage: Map it to the
	// label of the code button. Name the action; channels that set their own label
	// ignore it.
	Label string `json:"label"`
	// Aliases: Security recommendation. Group: Payments and authentication. Usage: Map
	// it to the security line WhatsApp adds after the code ("For your security, do not
	// share this code."). Warn the recipient not to share the code; other channels
	// ignore it, since their text is the body.
	SecurityNote bool `json:"securityNote"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code          respjson.Field
		Method        respjson.Field
		Apps          respjson.Field
		Delivery      respjson.Field
		ExpiryMinutes respjson.Field
		Label         respjson.Field
		SecurityNote  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageAuth) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageAuthApp struct {
	// Aliases: Package name. Group: Payments and authentication. Usage: Map it to the
	// Android package name of the app that fills in the code. Name the app; never
	// remove it.
	PackageName string `json:"packageName" api:"required"`
	// Aliases: App signature hash. Group: Payments and authentication. Usage: Map it
	// to the app's 11-character signing-key hash, the one Android's SMS Retriever
	// uses. Prove the app is the one named; never remove it.
	SignatureHash string `json:"signatureHash" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PackageName   respjson.Field
		SignatureHash respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageAuthApp) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageAuthApp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplateDefinitionStlMessageButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                     `json:"flowId"`
	Location TemplateDefinitionStlMessageButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateDefinitionStlMessageButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateDefinitionStlMessageButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateDefinitionStlMessageButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionStlMessageButtonLocationLatitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateDefinitionStlMessageButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateDefinitionStlMessageButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateDefinitionStlMessageButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateDefinitionStlMessageButtonLocationLatitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateDefinitionStlMessageButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionStlMessageButtonLocationLongitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateDefinitionStlMessageButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateDefinitionStlMessageButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateDefinitionStlMessageButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateDefinitionStlMessageButtonLocationLongitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateDefinitionStlMessageButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateDefinitionStlMessageCardButton `json:"buttons"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout TemplateDefinitionStlMessageCardLayout `json:"layout"`
	Media  TemplateDefinitionStlMessageCardMedia  `json:"media"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Buttons     respjson.Field
		Layout      respjson.Field
		Media       respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCard) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplateDefinitionStlMessageCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                         `json:"flowId"`
	Location TemplateDefinitionStlMessageCardButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateDefinitionStlMessageCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCardButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateDefinitionStlMessageCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateDefinitionStlMessageCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCardButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionStlMessageCardButtonLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateDefinitionStlMessageCardButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateDefinitionStlMessageCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateDefinitionStlMessageCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateDefinitionStlMessageCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateDefinitionStlMessageCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionStlMessageCardButtonLocationLongitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateDefinitionStlMessageCardButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateDefinitionStlMessageCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateDefinitionStlMessageCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateDefinitionStlMessageCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateDefinitionStlMessageCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type TemplateDefinitionStlMessageCardLayout struct {
	// Aliases: Media height. Group: Rich card. Usage: Map it to the RCS media height
	// (short 112, medium 168, tall 264 DP). Size the card's media; drop it elsewhere.
	//
	// Any of "short", "medium", "tall".
	MediaHeight string `json:"mediaHeight"`
	// Aliases: Card orientation. Group: Rich card. Usage: Map it to the RCS card
	// orientation. Put the media above or beside the text; drop it elsewhere.
	//
	// Any of "vertical", "horizontal".
	Orientation string `json:"orientation"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MediaHeight respjson.Field
		Orientation respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCardLayout) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCardLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
// carousel or a Telegram media group or slideshow. Show several cards to swipe
// through; where a channel has no carousel, a good candidate to cut to its first
// card or to turn into a list.
type TemplateDefinitionStlMessageCarousel struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []TemplateDefinitionStlMessageCarouselCard `json:"cards" api:"required"`
	// Aliases: Card width. Group: Carousel. Usage: Map it to the RCS carousel card
	// width (small 180 DP, medium 296 DP). Size the cards; drop it on every other
	// channel.
	//
	// Any of "small", "medium".
	Width string `json:"width"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cards       respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCarousel) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCarousel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageCarouselCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateDefinitionStlMessageCarouselCardButton `json:"buttons"`
	Media   TemplateDefinitionStlMessageCarouselCardMedia    `json:"media"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Buttons     respjson.Field
		Media       respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCarouselCard) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageCarouselCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplateDefinitionStlMessageCarouselCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                 `json:"flowId"`
	Location TemplateDefinitionStlMessageCarouselCardButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCarouselCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCarouselCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateDefinitionStlMessageCarouselCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCarouselCardButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCarouselCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageCarouselCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCarouselCardButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCarouselCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion contains
// all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageCarouselCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageCarouselCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageCarouselCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageContact struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// name. Name the contact; never remove it.
	Name string `json:"name" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// phone number. Let the recipient save or call the number; keep it where the
	// channel's card takes one.
	Phone string `json:"phone"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Phone       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageContact) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
type TemplateDefinitionStlMessageLink struct {
	// Aliases: none. Group: Other message types. Usage: Map it to the previewed page's
	// address. Open the page; never remove it.
	URL string `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageLink) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
type TemplateDefinitionStlMessageList struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []TemplateDefinitionStlMessageListSection `json:"sections" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sections    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageList) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageListSection struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []TemplateDefinitionStlMessageListSectionItem `json:"items" api:"required"`
	// Aliases: Multi-select. Group: Lists and pickers. Usage: Map it to the Apple
	// per-section multi-select flag. Let the recipient pick more than one option;
	// where a channel allows one pick only, a good candidate to remove.
	Multiple bool `json:"multiple"`
	// Aliases: Section title. Group: Lists and pickers. Usage: Map it to the Apple
	// list picker section title. Name a group of options; drop it where a channel has
	// no sections.
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Multiple    respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageListSection) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageListSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageListSectionItem struct {
	// Aliases: none. Group: Lists and pickers. Usage: Send it back as the answer when
	// the option is picked. Keep it on every channel that has lists.
	ID string `json:"id" api:"required"`
	// Aliases: Item title. Group: Lists and pickers. Usage: Map it to the option's
	// text. Name the option; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Item image. Group: Lists and pickers. Usage: Map it to the Apple list
	// picker item image (60×60 pt, 180 px @3x). Show a picture beside the option; drop
	// it on Viber.
	Image string `json:"image" format:"uri"`
	// Aliases: Item subtitle. Group: Lists and pickers. Usage: Map it to the WhatsApp
	// list row description (72 characters) or the Apple list picker item subtitle. Add
	// a second line to the option; drop it on Viber.
	Subtitle string `json:"subtitle"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Title       respjson.Field
		Image       respjson.Field
		Subtitle    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageListSectionItem) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageListSectionItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateDefinitionStlMessageLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateDefinitionStlMessageLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionStlMessageLocationLatitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateDefinitionStlMessageLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateDefinitionStlMessageLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateDefinitionStlMessageLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateDefinitionStlMessageLocationLatitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateDefinitionStlMessageLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateDefinitionStlMessageLocationLongitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateDefinitionStlMessageLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplateDefinitionStlMessageLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateDefinitionStlMessageLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateDefinitionStlMessageLocationLongitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateDefinitionStlMessageLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type TemplateDefinitionStlMessageOffer struct {
	// Aliases: Countdown timer. Group: Commerce and offers. Usage: Map it to the
	// offer's countdown timer (WhatsApp's has_expiration). Show the time left; false
	// shows no expiry, and an offer without a countdown may leave out expiry.
	Countdown bool `json:"countdown"`
	// Aliases: Expiry date. Group: Commerce and offers. Usage: Map it to the offer's
	// expiry date. Say when the offer ends. May be a variable ({{name}}) filled with
	// an ISO 8601 date-time per send. Required unless countdown is false.
	Expiry any `json:"expiry"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Countdown   respjson.Field
		Expiry      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageOffer) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type TemplateDefinitionStlMessageTemplate struct {
	// Aliases: Template category. Group: Approved templates and free-form messages.
	// Usage: Map it to the template category for review, and check category-only
	// features against it (a carousel is marketing only; a location header is utility
	// and marketing only). Drop it on free-form channels.
	//
	// Any of "marketing", "utility", "authentication".
	Category string `json:"category"`
	// Aliases: Template name. Group: Approved templates and free-form messages. Usage:
	// Map it to the template name when submitting for approval. Not used on free-form
	// channels; drop it there.
	Name string `json:"name"`
	// Aliases: Variables. Group: Approved templates and free-form messages. Usage:
	// Read it to find each {{name}} in the text and its example value; send the
	// examples for template review and fill the real values at send time. Keep it on
	// every channel that sends personalized text.
	Variables map[string]TemplateDefinitionStlMessageTemplateVariable `json:"variables"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Category    respjson.Field
		Name        respjson.Field
		Variables   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageTemplate) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateDefinitionStlMessageTemplateVariable struct {
	// Aliases: Sample value. Group: Approved templates and free-form messages. Usage:
	// Send it as the variable's sample for template review, and show it in previews.
	// Not needed on free-form channels.
	Example string `json:"example" api:"required"`
	// Aliases: Fallback value, Saved value. Group: Approved templates and free-form
	// messages. Usage: Fill the variable with it when a send gives no value, so the
	// variable is optional; a send that gives one overrides it. Leave it out to make
	// every send give a value.
	Default string `json:"default"`
	// Aliases: Format, Validation, Regex. Group: Approved templates and free-form
	// messages. Usage: Refuse a send whose value for the variable does not match this
	// regular expression, which is not anchored: write ^ and $ to match the whole
	// value. The example and the default must match it. Only for a variable standing
	// for text; a file's address, a coordinate or a date-time has its own format.
	Pattern string `json:"pattern"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Example     respjson.Field
		Default     respjson.Field
		Pattern     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateDefinitionStlMessageTemplateVariable) RawJSON() string { return r.JSON.raw }
func (r *TemplateDefinitionStlMessageTemplateVariable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An edit of a template that is not what the template sends yet.
type TemplatePending struct {
	// For a template written as content (STL): the draft's content for the channels
	// that have content of their own
	ChannelDefinitions map[string]TemplatePendingChannelDefinitionUnion `json:"channel_definitions" api:"nullable"`
	// For a template written as content (STL): the draft's content, when it differs
	// from what the template sends
	Definition TemplatePendingDefinitionUnion `json:"definition" api:"nullable"`
	// Why it was rejected
	Reason string `json:"reason" api:"nullable"`
	// PENDING while it is in review, REJECTED once it was rejected, DRAFT for an edit
	// not submitted yet
	Status string `json:"status"`
	// The edit's version number
	Version int64 `json:"version"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChannelDefinitions respjson.Field
		Definition         respjson.Field
		Reason             respjson.Field
		Status             respjson.Field
		Version            respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePending) RawJSON() string { return r.JSON.raw }
func (r *TemplatePending) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionUnion contains all possible properties and
// values from [TemplateDefinition], [TemplatePendingChannelDefinitionStlMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplatePendingChannelDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplatePendingChannelDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton],
	// [[]TemplatePendingChannelDefinitionStlMessageButton]
	Buttons TemplatePendingChannelDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplatePendingChannelDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplatePendingChannelDefinitionUnionHeader `json:"header"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	StlVersion string `json:"stlVersion"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Auth TemplatePendingChannelDefinitionStlMessageAuth `json:"auth"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Card TemplatePendingChannelDefinitionStlMessageCard `json:"card"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Carousel TemplatePendingChannelDefinitionStlMessageCarousel `json:"carousel"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Contact TemplatePendingChannelDefinitionStlMessageContact `json:"contact"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Format string `json:"format"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Link TemplatePendingChannelDefinitionStlMessageLink `json:"link"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	List TemplatePendingChannelDefinitionStlMessageList `json:"list"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Location TemplatePendingChannelDefinitionStlMessageLocation `json:"location"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Media []TemplatePendingChannelDefinitionStlMessageMedia `json:"media"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Offer TemplatePendingChannelDefinitionStlMessageOffer `json:"offer"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Subject string `json:"subject"`
	// This field is from variant [TemplatePendingChannelDefinitionStlMessage].
	Template TemplatePendingChannelDefinitionStlMessageTemplate `json:"template"`
	JSON     struct {
		Body                 respjson.Field
		AuthenticationConfig respjson.Field
		Buttons              respjson.Field
		DefinitionVersion    respjson.Field
		Footer               respjson.Field
		Header               respjson.Field
		StlVersion           respjson.Field
		Auth                 respjson.Field
		Card                 respjson.Field
		Carousel             respjson.Field
		Contact              respjson.Field
		Format               respjson.Field
		Link                 respjson.Field
		List                 respjson.Field
		Location             respjson.Field
		Media                respjson.Field
		Offer                respjson.Field
		Subject              respjson.Field
		Template             respjson.Field
		raw                  string
	} `json:"-"`
}

func (u TemplatePendingChannelDefinitionUnion) AsTemplateDefinition() (v TemplateDefinition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingChannelDefinitionUnion) AsStlMessage() (v TemplatePendingChannelDefinitionStlMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingChannelDefinitionUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplatePendingChannelDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionUnionBody is an implicit subunion of
// [TemplatePendingChannelDefinitionUnion].
// TemplatePendingChannelDefinitionUnionBody provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatePendingChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplatePendingChannelDefinitionUnionBody struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateBody].
	Mms TemplateMmsBodyContent `json:"mms"`
	// This field is from variant [TemplateBody].
	MultiChannel TemplateBodyContent `json:"multiChannel"`
	// This field is from variant [TemplateBody].
	Rcs TemplateBodyContent `json:"rcs"`
	// This field is from variant [TemplateBody].
	SMS TemplateBodyContent `json:"sms"`
	// This field is from variant [TemplateBody].
	Whatsapp TemplateBodyContent `json:"whatsapp"`
	JSON     struct {
		OfString     respjson.Field
		Mms          respjson.Field
		MultiChannel respjson.Field
		Rcs          respjson.Field
		SMS          respjson.Field
		Whatsapp     respjson.Field
		raw          string
	} `json:"-"`
}

func (r *TemplatePendingChannelDefinitionUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionUnionButtons is an implicit subunion of
// [TemplatePendingChannelDefinitionUnion].
// TemplatePendingChannelDefinitionUnionButtons provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatePendingChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfTemplateButtonArray
// OfTemplatePendingChannelDefinitionStlMessageButtons]
type TemplatePendingChannelDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a
	// [[]TemplatePendingChannelDefinitionStlMessageButton] instead of an object.
	OfTemplatePendingChannelDefinitionStlMessageButtons []TemplatePendingChannelDefinitionStlMessageButton `json:",inline"`
	JSON                                                struct {
		OfTemplateButtonArray                               respjson.Field
		OfTemplatePendingChannelDefinitionStlMessageButtons respjson.Field
		raw                                                 string
	} `json:"-"`
}

func (r *TemplatePendingChannelDefinitionUnionButtons) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionUnionFooter is an implicit subunion of
// [TemplatePendingChannelDefinitionUnion].
// TemplatePendingChannelDefinitionUnionFooter provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatePendingChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplatePendingChannelDefinitionUnionFooter struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateFooter].
	Template string `json:"template"`
	// This field is from variant [TemplateFooter].
	Type string `json:"type"`
	// This field is from variant [TemplateFooter].
	Variables []TemplateVariable `json:"variables"`
	JSON      struct {
		OfString  respjson.Field
		Template  respjson.Field
		Type      respjson.Field
		Variables respjson.Field
		raw       string
	} `json:"-"`
}

func (r *TemplatePendingChannelDefinitionUnionFooter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionUnionHeader is an implicit subunion of
// [TemplatePendingChannelDefinitionUnion].
// TemplatePendingChannelDefinitionUnionHeader provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatePendingChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplatePendingChannelDefinitionUnionHeader struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateHeader].
	Template string `json:"template"`
	// This field is from variant [TemplateHeader].
	ExampleURL string `json:"example_url"`
	// This field is from variant [TemplateHeader].
	Location TemplateHeaderLocation `json:"location"`
	// This field is from variant [TemplateHeader].
	StaticResource bool `json:"static_resource"`
	// This field is from variant [TemplateHeader].
	Type string `json:"type"`
	// This field is from variant [TemplateHeader].
	Variables []TemplateVariable `json:"variables"`
	JSON      struct {
		OfString       respjson.Field
		Template       respjson.Field
		ExampleURL     respjson.Field
		Location       respjson.Field
		StaticResource respjson.Field
		Type           respjson.Field
		Variables      respjson.Field
		raw            string
	} `json:"-"`
}

func (r *TemplatePendingChannelDefinitionUnionHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
type TemplatePendingChannelDefinitionStlMessage struct {
	// Aliases: Body, SMS body, Text, Caption, Content, Description, Prompt, Paragraph.
	// Group: Text and length limits. Usage: Map it to the channel's main text field
	// (body, text, caption, card description or list prompt). Show the main message
	// text; every channel supports it, so never remove it.
	Body string `json:"body" api:"required"`
	// Aliases: none. Group: none (document). Usage: Read it first to choose the
	// parsing rules for the rest of the message. Never remove it.
	//
	// Any of "1.0".
	StlVersion string `json:"stlVersion" api:"required"`
	// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
	// it to the WhatsApp authentication template or an RCS one-time code read by the
	// SMS Retriever API. Give the recipient a one-time code; where a channel has no
	// code feature, a good candidate to fall back to a code in the body.
	Auth TemplatePendingChannelDefinitionStlMessageAuth `json:"auth"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []TemplatePendingChannelDefinitionStlMessageButton `json:"buttons"`
	Card    TemplatePendingChannelDefinitionStlMessageCard     `json:"card"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel TemplatePendingChannelDefinitionStlMessageCarousel `json:"carousel"`
	Contact  TemplatePendingChannelDefinitionStlMessageContact  `json:"contact"`
	// Aliases: Footer. Group: Footer. Usage: Map it to the WhatsApp footer. Show a
	// short static note under the body; a good candidate for removal, or for folding
	// into the body, elsewhere.
	Footer string `json:"footer"`
	// Aliases: Formatting; Markdown (markdown). Group: Text formatting. Usage: Read it
	// to turn STL marks in the text into the channel's markup. Where a channel has no
	// formatting, strip the marks and keep the words; a good candidate to simplify to
	// plain.
	//
	// Any of "plain", "markdown".
	Format string `json:"format"`
	// Aliases: Header, Bubble title. Group: Header. Usage: Map it to the WhatsApp text
	// header, the RCS card title, or the Apple bubble title (on a text message, its
	// bold subject). Show a short title above the body; a good candidate to fold into
	// the first line of the body where a channel has no header.
	Header string `json:"header"`
	// Aliases: Link preview, Rich link, URL message. Group: Other message types.
	// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
	// Show a web page as a tappable preview; elsewhere a good candidate to simplify
	// into the URL in the body.
	Link TemplatePendingChannelDefinitionStlMessageLink `json:"link"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     TemplatePendingChannelDefinitionStlMessageList     `json:"list"`
	Location TemplatePendingChannelDefinitionStlMessageLocation `json:"location"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []TemplatePendingChannelDefinitionStlMessageMedia `json:"media"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer TemplatePendingChannelDefinitionStlMessageOffer `json:"offer"`
	// Aliases: Subject, MMS subject. Group: Header. Usage: Map it to the MMS subject
	// line. Show a short line above the message where the channel has a subject;
	// channels without one ignore it, so never fold it into the body.
	Subject string `json:"subject"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template TemplatePendingChannelDefinitionStlMessageTemplate `json:"template"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		StlVersion  respjson.Field
		Auth        respjson.Field
		Buttons     respjson.Field
		Card        respjson.Field
		Carousel    respjson.Field
		Contact     respjson.Field
		Footer      respjson.Field
		Format      respjson.Field
		Header      respjson.Field
		Link        respjson.Field
		List        respjson.Field
		Location    respjson.Field
		Media       respjson.Field
		Offer       respjson.Field
		Subject     respjson.Field
		Template    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessage) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
type TemplatePendingChannelDefinitionStlMessageAuth struct {
	// Aliases: OTP code. Group: Payments and authentication. Usage: Map it to the
	// one-time code (on WhatsApp, the only variable). Give the recipient the code;
	// never remove it.
	Code string `json:"code" api:"required"`
	// Aliases: OTP (otp). Group: Payments and authentication. Usage: Read it to choose
	// the kind of authentication; STL 1.0 has one-time codes only. Never remove it.
	//
	// Any of "otp".
	Method string `json:"method" api:"required"`
	// Aliases: Supported apps, Autofill apps. Group: Payments and authentication.
	// Usage: Map it to WhatsApp's supported apps for a one-tap button. Needed for
	// one-tap; other channels ignore it today.
	Apps []TemplatePendingChannelDefinitionStlMessageAuthApp `json:"apps"`
	// Aliases: OTP button; Copy code (copyCode); One-tap (oneTap). Group: Payments and
	// authentication. Usage: Map it to the WhatsApp authentication button type. Let
	// the recipient copy or autofill the code in one tap; drop it on channels without
	// code buttons.
	//
	// Any of "copyCode", "oneTap".
	Delivery string `json:"delivery"`
	// Aliases: Code expiration, Expiry note. Group: Payments and authentication.
	// Usage: Map it to the expiry footer WhatsApp adds ("This code expires in 10
	// minutes."). Say how long the code lasts; other channels ignore it, since their
	// text is the body.
	ExpiryMinutes int64 `json:"expiryMinutes"`
	// Aliases: Button label. Group: Payments and authentication. Usage: Map it to the
	// label of the code button. Name the action; channels that set their own label
	// ignore it.
	Label string `json:"label"`
	// Aliases: Security recommendation. Group: Payments and authentication. Usage: Map
	// it to the security line WhatsApp adds after the code ("For your security, do not
	// share this code."). Warn the recipient not to share the code; other channels
	// ignore it, since their text is the body.
	SecurityNote bool `json:"securityNote"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code          respjson.Field
		Method        respjson.Field
		Apps          respjson.Field
		Delivery      respjson.Field
		ExpiryMinutes respjson.Field
		Label         respjson.Field
		SecurityNote  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageAuth) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageAuthApp struct {
	// Aliases: Package name. Group: Payments and authentication. Usage: Map it to the
	// Android package name of the app that fills in the code. Name the app; never
	// remove it.
	PackageName string `json:"packageName" api:"required"`
	// Aliases: App signature hash. Group: Payments and authentication. Usage: Map it
	// to the app's 11-character signing-key hash, the one Android's SMS Retriever
	// uses. Prove the app is the one named; never remove it.
	SignatureHash string `json:"signatureHash" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PackageName   respjson.Field
		SignatureHash respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageAuthApp) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageAuthApp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplatePendingChannelDefinitionStlMessageButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                   `json:"flowId"`
	Location TemplatePendingChannelDefinitionStlMessageButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageButton) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplatePendingChannelDefinitionStlMessageButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatePendingChannelDefinitionStlMessageButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatePendingChannelDefinitionStlMessageButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionStlMessageButtonLocationLatitudeUnion contains
// all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingChannelDefinitionStlMessageButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingChannelDefinitionStlMessageButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingChannelDefinitionStlMessageButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingChannelDefinitionStlMessageButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingChannelDefinitionStlMessageButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionStlMessageButtonLocationLongitudeUnion contains
// all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingChannelDefinitionStlMessageButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingChannelDefinitionStlMessageButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingChannelDefinitionStlMessageButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingChannelDefinitionStlMessageButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingChannelDefinitionStlMessageButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplatePendingChannelDefinitionStlMessageCardButton `json:"buttons"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout TemplatePendingChannelDefinitionStlMessageCardLayout `json:"layout"`
	Media  TemplatePendingChannelDefinitionStlMessageCardMedia  `json:"media"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Buttons     respjson.Field
		Layout      respjson.Field
		Media       respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCard) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplatePendingChannelDefinitionStlMessageCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                       `json:"flowId"`
	Location TemplatePendingChannelDefinitionStlMessageCardButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplatePendingChannelDefinitionStlMessageCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCardButtonEvent) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatePendingChannelDefinitionStlMessageCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatePendingChannelDefinitionStlMessageCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatePendingChannelDefinitionStlMessageCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCardButtonLocation) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatePendingChannelDefinitionStlMessageCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionStlMessageCardButtonLocationLatitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingChannelDefinitionStlMessageCardButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionStlMessageCardButtonLocationLongitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingChannelDefinitionStlMessageCardButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type TemplatePendingChannelDefinitionStlMessageCardLayout struct {
	// Aliases: Media height. Group: Rich card. Usage: Map it to the RCS media height
	// (short 112, medium 168, tall 264 DP). Size the card's media; drop it elsewhere.
	//
	// Any of "short", "medium", "tall".
	MediaHeight string `json:"mediaHeight"`
	// Aliases: Card orientation. Group: Rich card. Usage: Map it to the RCS card
	// orientation. Put the media above or beside the text; drop it elsewhere.
	//
	// Any of "vertical", "horizontal".
	Orientation string `json:"orientation"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MediaHeight respjson.Field
		Orientation respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCardLayout) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageCardLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
// carousel or a Telegram media group or slideshow. Show several cards to swipe
// through; where a channel has no carousel, a good candidate to cut to its first
// card or to turn into a list.
type TemplatePendingChannelDefinitionStlMessageCarousel struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []TemplatePendingChannelDefinitionStlMessageCarouselCard `json:"cards" api:"required"`
	// Aliases: Card width. Group: Carousel. Usage: Map it to the RCS carousel card
	// width (small 180 DP, medium 296 DP). Size the cards; drop it on every other
	// channel.
	//
	// Any of "small", "medium".
	Width string `json:"width"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cards       respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCarousel) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageCarousel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageCarouselCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplatePendingChannelDefinitionStlMessageCarouselCardButton `json:"buttons"`
	Media   TemplatePendingChannelDefinitionStlMessageCarouselCardMedia    `json:"media"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Buttons     respjson.Field
		Media       respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCarouselCard) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageCarouselCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplatePendingChannelDefinitionStlMessageCarouselCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                               `json:"flowId"`
	Location TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCarouselCardButton) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatePendingChannelDefinitionStlMessageCarouselCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplatePendingChannelDefinitionStlMessageCarouselCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCarouselCardButtonEvent) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatePendingChannelDefinitionStlMessageCarouselCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocation) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageCarouselCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageCarouselCardMedia) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatePendingChannelDefinitionStlMessageCarouselCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageContact struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// name. Name the contact; never remove it.
	Name string `json:"name" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// phone number. Let the recipient save or call the number; keep it where the
	// channel's card takes one.
	Phone string `json:"phone"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Phone       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageContact) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
type TemplatePendingChannelDefinitionStlMessageLink struct {
	// Aliases: none. Group: Other message types. Usage: Map it to the previewed page's
	// address. Open the page; never remove it.
	URL string `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageLink) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
type TemplatePendingChannelDefinitionStlMessageList struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []TemplatePendingChannelDefinitionStlMessageListSection `json:"sections" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sections    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageList) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageListSection struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []TemplatePendingChannelDefinitionStlMessageListSectionItem `json:"items" api:"required"`
	// Aliases: Multi-select. Group: Lists and pickers. Usage: Map it to the Apple
	// per-section multi-select flag. Let the recipient pick more than one option;
	// where a channel allows one pick only, a good candidate to remove.
	Multiple bool `json:"multiple"`
	// Aliases: Section title. Group: Lists and pickers. Usage: Map it to the Apple
	// list picker section title. Name a group of options; drop it where a channel has
	// no sections.
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Multiple    respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageListSection) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageListSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageListSectionItem struct {
	// Aliases: none. Group: Lists and pickers. Usage: Send it back as the answer when
	// the option is picked. Keep it on every channel that has lists.
	ID string `json:"id" api:"required"`
	// Aliases: Item title. Group: Lists and pickers. Usage: Map it to the option's
	// text. Name the option; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Item image. Group: Lists and pickers. Usage: Map it to the Apple list
	// picker item image (60×60 pt, 180 px @3x). Show a picture beside the option; drop
	// it on Viber.
	Image string `json:"image" format:"uri"`
	// Aliases: Item subtitle. Group: Lists and pickers. Usage: Map it to the WhatsApp
	// list row description (72 characters) or the Apple list picker item subtitle. Add
	// a second line to the option; drop it on Viber.
	Subtitle string `json:"subtitle"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Title       respjson.Field
		Image       respjson.Field
		Subtitle    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageListSectionItem) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatePendingChannelDefinitionStlMessageListSectionItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatePendingChannelDefinitionStlMessageLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatePendingChannelDefinitionStlMessageLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionStlMessageLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingChannelDefinitionStlMessageLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingChannelDefinitionStlMessageLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingChannelDefinitionStlMessageLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingChannelDefinitionStlMessageLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingChannelDefinitionStlMessageLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingChannelDefinitionStlMessageLocationLongitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingChannelDefinitionStlMessageLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingChannelDefinitionStlMessageLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingChannelDefinitionStlMessageLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingChannelDefinitionStlMessageLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingChannelDefinitionStlMessageLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type TemplatePendingChannelDefinitionStlMessageOffer struct {
	// Aliases: Countdown timer. Group: Commerce and offers. Usage: Map it to the
	// offer's countdown timer (WhatsApp's has_expiration). Show the time left; false
	// shows no expiry, and an offer without a countdown may leave out expiry.
	Countdown bool `json:"countdown"`
	// Aliases: Expiry date. Group: Commerce and offers. Usage: Map it to the offer's
	// expiry date. Say when the offer ends. May be a variable ({{name}}) filled with
	// an ISO 8601 date-time per send. Required unless countdown is false.
	Expiry any `json:"expiry"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Countdown   respjson.Field
		Expiry      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageOffer) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type TemplatePendingChannelDefinitionStlMessageTemplate struct {
	// Aliases: Template category. Group: Approved templates and free-form messages.
	// Usage: Map it to the template category for review, and check category-only
	// features against it (a carousel is marketing only; a location header is utility
	// and marketing only). Drop it on free-form channels.
	//
	// Any of "marketing", "utility", "authentication".
	Category string `json:"category"`
	// Aliases: Template name. Group: Approved templates and free-form messages. Usage:
	// Map it to the template name when submitting for approval. Not used on free-form
	// channels; drop it there.
	Name string `json:"name"`
	// Aliases: Variables. Group: Approved templates and free-form messages. Usage:
	// Read it to find each {{name}} in the text and its example value; send the
	// examples for template review and fill the real values at send time. Keep it on
	// every channel that sends personalized text.
	Variables map[string]TemplatePendingChannelDefinitionStlMessageTemplateVariable `json:"variables"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Category    respjson.Field
		Name        respjson.Field
		Variables   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageTemplate) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingChannelDefinitionStlMessageTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingChannelDefinitionStlMessageTemplateVariable struct {
	// Aliases: Sample value. Group: Approved templates and free-form messages. Usage:
	// Send it as the variable's sample for template review, and show it in previews.
	// Not needed on free-form channels.
	Example string `json:"example" api:"required"`
	// Aliases: Fallback value, Saved value. Group: Approved templates and free-form
	// messages. Usage: Fill the variable with it when a send gives no value, so the
	// variable is optional; a send that gives one overrides it. Leave it out to make
	// every send give a value.
	Default string `json:"default"`
	// Aliases: Format, Validation, Regex. Group: Approved templates and free-form
	// messages. Usage: Refuse a send whose value for the variable does not match this
	// regular expression, which is not anchored: write ^ and $ to match the whole
	// value. The example and the default must match it. Only for a variable standing
	// for text; a file's address, a coordinate or a date-time has its own format.
	Pattern string `json:"pattern"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Example     respjson.Field
		Default     respjson.Field
		Pattern     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingChannelDefinitionStlMessageTemplateVariable) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatePendingChannelDefinitionStlMessageTemplateVariable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionUnion contains all possible properties and values from
// [TemplateDefinition], [TemplatePendingDefinitionStlMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplatePendingDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplatePendingDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton],
	// [[]TemplatePendingDefinitionStlMessageButton]
	Buttons TemplatePendingDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplatePendingDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplatePendingDefinitionUnionHeader `json:"header"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	StlVersion string `json:"stlVersion"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Auth TemplatePendingDefinitionStlMessageAuth `json:"auth"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Card TemplatePendingDefinitionStlMessageCard `json:"card"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Carousel TemplatePendingDefinitionStlMessageCarousel `json:"carousel"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Contact TemplatePendingDefinitionStlMessageContact `json:"contact"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Format string `json:"format"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Link TemplatePendingDefinitionStlMessageLink `json:"link"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	List TemplatePendingDefinitionStlMessageList `json:"list"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Location TemplatePendingDefinitionStlMessageLocation `json:"location"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Media []TemplatePendingDefinitionStlMessageMedia `json:"media"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Offer TemplatePendingDefinitionStlMessageOffer `json:"offer"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Subject string `json:"subject"`
	// This field is from variant [TemplatePendingDefinitionStlMessage].
	Template TemplatePendingDefinitionStlMessageTemplate `json:"template"`
	JSON     struct {
		Body                 respjson.Field
		AuthenticationConfig respjson.Field
		Buttons              respjson.Field
		DefinitionVersion    respjson.Field
		Footer               respjson.Field
		Header               respjson.Field
		StlVersion           respjson.Field
		Auth                 respjson.Field
		Card                 respjson.Field
		Carousel             respjson.Field
		Contact              respjson.Field
		Format               respjson.Field
		Link                 respjson.Field
		List                 respjson.Field
		Location             respjson.Field
		Media                respjson.Field
		Offer                respjson.Field
		Subject              respjson.Field
		Template             respjson.Field
		raw                  string
	} `json:"-"`
}

func (u TemplatePendingDefinitionUnion) AsTemplateDefinition() (v TemplateDefinition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingDefinitionUnion) AsStlMessage() (v TemplatePendingDefinitionStlMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingDefinitionUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplatePendingDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionUnionBody is an implicit subunion of
// [TemplatePendingDefinitionUnion]. TemplatePendingDefinitionUnionBody provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatePendingDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplatePendingDefinitionUnionBody struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateBody].
	Mms TemplateMmsBodyContent `json:"mms"`
	// This field is from variant [TemplateBody].
	MultiChannel TemplateBodyContent `json:"multiChannel"`
	// This field is from variant [TemplateBody].
	Rcs TemplateBodyContent `json:"rcs"`
	// This field is from variant [TemplateBody].
	SMS TemplateBodyContent `json:"sms"`
	// This field is from variant [TemplateBody].
	Whatsapp TemplateBodyContent `json:"whatsapp"`
	JSON     struct {
		OfString     respjson.Field
		Mms          respjson.Field
		MultiChannel respjson.Field
		Rcs          respjson.Field
		SMS          respjson.Field
		Whatsapp     respjson.Field
		raw          string
	} `json:"-"`
}

func (r *TemplatePendingDefinitionUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionUnionButtons is an implicit subunion of
// [TemplatePendingDefinitionUnion]. TemplatePendingDefinitionUnionButtons provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatePendingDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfTemplateButtonArray
// OfTemplatePendingDefinitionStlMessageButtons]
type TemplatePendingDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a
	// [[]TemplatePendingDefinitionStlMessageButton] instead of an object.
	OfTemplatePendingDefinitionStlMessageButtons []TemplatePendingDefinitionStlMessageButton `json:",inline"`
	JSON                                         struct {
		OfTemplateButtonArray                        respjson.Field
		OfTemplatePendingDefinitionStlMessageButtons respjson.Field
		raw                                          string
	} `json:"-"`
}

func (r *TemplatePendingDefinitionUnionButtons) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionUnionFooter is an implicit subunion of
// [TemplatePendingDefinitionUnion]. TemplatePendingDefinitionUnionFooter provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatePendingDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplatePendingDefinitionUnionFooter struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateFooter].
	Template string `json:"template"`
	// This field is from variant [TemplateFooter].
	Type string `json:"type"`
	// This field is from variant [TemplateFooter].
	Variables []TemplateVariable `json:"variables"`
	JSON      struct {
		OfString  respjson.Field
		Template  respjson.Field
		Type      respjson.Field
		Variables respjson.Field
		raw       string
	} `json:"-"`
}

func (r *TemplatePendingDefinitionUnionFooter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionUnionHeader is an implicit subunion of
// [TemplatePendingDefinitionUnion]. TemplatePendingDefinitionUnionHeader provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatePendingDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplatePendingDefinitionUnionHeader struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [TemplateHeader].
	Template string `json:"template"`
	// This field is from variant [TemplateHeader].
	ExampleURL string `json:"example_url"`
	// This field is from variant [TemplateHeader].
	Location TemplateHeaderLocation `json:"location"`
	// This field is from variant [TemplateHeader].
	StaticResource bool `json:"static_resource"`
	// This field is from variant [TemplateHeader].
	Type string `json:"type"`
	// This field is from variant [TemplateHeader].
	Variables []TemplateVariable `json:"variables"`
	JSON      struct {
		OfString       respjson.Field
		Template       respjson.Field
		ExampleURL     respjson.Field
		Location       respjson.Field
		StaticResource respjson.Field
		Type           respjson.Field
		Variables      respjson.Field
		raw            string
	} `json:"-"`
}

func (r *TemplatePendingDefinitionUnionHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
type TemplatePendingDefinitionStlMessage struct {
	// Aliases: Body, SMS body, Text, Caption, Content, Description, Prompt, Paragraph.
	// Group: Text and length limits. Usage: Map it to the channel's main text field
	// (body, text, caption, card description or list prompt). Show the main message
	// text; every channel supports it, so never remove it.
	Body string `json:"body" api:"required"`
	// Aliases: none. Group: none (document). Usage: Read it first to choose the
	// parsing rules for the rest of the message. Never remove it.
	//
	// Any of "1.0".
	StlVersion string `json:"stlVersion" api:"required"`
	// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
	// it to the WhatsApp authentication template or an RCS one-time code read by the
	// SMS Retriever API. Give the recipient a one-time code; where a channel has no
	// code feature, a good candidate to fall back to a code in the body.
	Auth TemplatePendingDefinitionStlMessageAuth `json:"auth"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []TemplatePendingDefinitionStlMessageButton `json:"buttons"`
	Card    TemplatePendingDefinitionStlMessageCard     `json:"card"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel TemplatePendingDefinitionStlMessageCarousel `json:"carousel"`
	Contact  TemplatePendingDefinitionStlMessageContact  `json:"contact"`
	// Aliases: Footer. Group: Footer. Usage: Map it to the WhatsApp footer. Show a
	// short static note under the body; a good candidate for removal, or for folding
	// into the body, elsewhere.
	Footer string `json:"footer"`
	// Aliases: Formatting; Markdown (markdown). Group: Text formatting. Usage: Read it
	// to turn STL marks in the text into the channel's markup. Where a channel has no
	// formatting, strip the marks and keep the words; a good candidate to simplify to
	// plain.
	//
	// Any of "plain", "markdown".
	Format string `json:"format"`
	// Aliases: Header, Bubble title. Group: Header. Usage: Map it to the WhatsApp text
	// header, the RCS card title, or the Apple bubble title (on a text message, its
	// bold subject). Show a short title above the body; a good candidate to fold into
	// the first line of the body where a channel has no header.
	Header string `json:"header"`
	// Aliases: Link preview, Rich link, URL message. Group: Other message types.
	// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
	// Show a web page as a tappable preview; elsewhere a good candidate to simplify
	// into the URL in the body.
	Link TemplatePendingDefinitionStlMessageLink `json:"link"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     TemplatePendingDefinitionStlMessageList     `json:"list"`
	Location TemplatePendingDefinitionStlMessageLocation `json:"location"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []TemplatePendingDefinitionStlMessageMedia `json:"media"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer TemplatePendingDefinitionStlMessageOffer `json:"offer"`
	// Aliases: Subject, MMS subject. Group: Header. Usage: Map it to the MMS subject
	// line. Show a short line above the message where the channel has a subject;
	// channels without one ignore it, so never fold it into the body.
	Subject string `json:"subject"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template TemplatePendingDefinitionStlMessageTemplate `json:"template"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		StlVersion  respjson.Field
		Auth        respjson.Field
		Buttons     respjson.Field
		Card        respjson.Field
		Carousel    respjson.Field
		Contact     respjson.Field
		Footer      respjson.Field
		Format      respjson.Field
		Header      respjson.Field
		Link        respjson.Field
		List        respjson.Field
		Location    respjson.Field
		Media       respjson.Field
		Offer       respjson.Field
		Subject     respjson.Field
		Template    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessage) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
type TemplatePendingDefinitionStlMessageAuth struct {
	// Aliases: OTP code. Group: Payments and authentication. Usage: Map it to the
	// one-time code (on WhatsApp, the only variable). Give the recipient the code;
	// never remove it.
	Code string `json:"code" api:"required"`
	// Aliases: OTP (otp). Group: Payments and authentication. Usage: Read it to choose
	// the kind of authentication; STL 1.0 has one-time codes only. Never remove it.
	//
	// Any of "otp".
	Method string `json:"method" api:"required"`
	// Aliases: Supported apps, Autofill apps. Group: Payments and authentication.
	// Usage: Map it to WhatsApp's supported apps for a one-tap button. Needed for
	// one-tap; other channels ignore it today.
	Apps []TemplatePendingDefinitionStlMessageAuthApp `json:"apps"`
	// Aliases: OTP button; Copy code (copyCode); One-tap (oneTap). Group: Payments and
	// authentication. Usage: Map it to the WhatsApp authentication button type. Let
	// the recipient copy or autofill the code in one tap; drop it on channels without
	// code buttons.
	//
	// Any of "copyCode", "oneTap".
	Delivery string `json:"delivery"`
	// Aliases: Code expiration, Expiry note. Group: Payments and authentication.
	// Usage: Map it to the expiry footer WhatsApp adds ("This code expires in 10
	// minutes."). Say how long the code lasts; other channels ignore it, since their
	// text is the body.
	ExpiryMinutes int64 `json:"expiryMinutes"`
	// Aliases: Button label. Group: Payments and authentication. Usage: Map it to the
	// label of the code button. Name the action; channels that set their own label
	// ignore it.
	Label string `json:"label"`
	// Aliases: Security recommendation. Group: Payments and authentication. Usage: Map
	// it to the security line WhatsApp adds after the code ("For your security, do not
	// share this code."). Warn the recipient not to share the code; other channels
	// ignore it, since their text is the body.
	SecurityNote bool `json:"securityNote"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code          respjson.Field
		Method        respjson.Field
		Apps          respjson.Field
		Delivery      respjson.Field
		ExpiryMinutes respjson.Field
		Label         respjson.Field
		SecurityNote  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageAuth) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageAuthApp struct {
	// Aliases: Package name. Group: Payments and authentication. Usage: Map it to the
	// Android package name of the app that fills in the code. Name the app; never
	// remove it.
	PackageName string `json:"packageName" api:"required"`
	// Aliases: App signature hash. Group: Payments and authentication. Usage: Map it
	// to the app's 11-character signing-key hash, the one Android's SMS Retriever
	// uses. Prove the app is the one named; never remove it.
	SignatureHash string `json:"signatureHash" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PackageName   respjson.Field
		SignatureHash respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageAuthApp) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageAuthApp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplatePendingDefinitionStlMessageButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                            `json:"flowId"`
	Location TemplatePendingDefinitionStlMessageButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageButton) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplatePendingDefinitionStlMessageButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatePendingDefinitionStlMessageButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatePendingDefinitionStlMessageButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionStlMessageButtonLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingDefinitionStlMessageButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingDefinitionStlMessageButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingDefinitionStlMessageButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingDefinitionStlMessageButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingDefinitionStlMessageButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionStlMessageButtonLocationLongitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingDefinitionStlMessageButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingDefinitionStlMessageButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingDefinitionStlMessageButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingDefinitionStlMessageButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingDefinitionStlMessageButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplatePendingDefinitionStlMessageCardButton `json:"buttons"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout TemplatePendingDefinitionStlMessageCardLayout `json:"layout"`
	Media  TemplatePendingDefinitionStlMessageCardMedia  `json:"media"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Buttons     respjson.Field
		Layout      respjson.Field
		Media       respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCard) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplatePendingDefinitionStlMessageCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                `json:"flowId"`
	Location TemplatePendingDefinitionStlMessageCardButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplatePendingDefinitionStlMessageCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCardButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatePendingDefinitionStlMessageCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatePendingDefinitionStlMessageCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCardButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionStlMessageCardButtonLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingDefinitionStlMessageCardButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingDefinitionStlMessageCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingDefinitionStlMessageCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingDefinitionStlMessageCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingDefinitionStlMessageCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionStlMessageCardButtonLocationLongitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingDefinitionStlMessageCardButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingDefinitionStlMessageCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingDefinitionStlMessageCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingDefinitionStlMessageCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingDefinitionStlMessageCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type TemplatePendingDefinitionStlMessageCardLayout struct {
	// Aliases: Media height. Group: Rich card. Usage: Map it to the RCS media height
	// (short 112, medium 168, tall 264 DP). Size the card's media; drop it elsewhere.
	//
	// Any of "short", "medium", "tall".
	MediaHeight string `json:"mediaHeight"`
	// Aliases: Card orientation. Group: Rich card. Usage: Map it to the RCS card
	// orientation. Put the media above or beside the text; drop it elsewhere.
	//
	// Any of "vertical", "horizontal".
	Orientation string `json:"orientation"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MediaHeight respjson.Field
		Orientation respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCardLayout) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageCardLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
// carousel or a Telegram media group or slideshow. Show several cards to swipe
// through; where a channel has no carousel, a good candidate to cut to its first
// card or to turn into a list.
type TemplatePendingDefinitionStlMessageCarousel struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []TemplatePendingDefinitionStlMessageCarouselCard `json:"cards" api:"required"`
	// Aliases: Card width. Group: Carousel. Usage: Map it to the RCS carousel card
	// width (small 180 DP, medium 296 DP). Size the cards; drop it on every other
	// channel.
	//
	// Any of "small", "medium".
	Width string `json:"width"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cards       respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCarousel) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageCarousel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageCarouselCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplatePendingDefinitionStlMessageCarouselCardButton `json:"buttons"`
	Media   TemplatePendingDefinitionStlMessageCarouselCardMedia    `json:"media"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Buttons     respjson.Field
		Media       respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCarouselCard) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageCarouselCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code string `json:"code"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event TemplatePendingDefinitionStlMessageCarouselCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                        `json:"flowId"`
	Location TemplatePendingDefinitionStlMessageCarouselCardButtonLocation `json:"location"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload string `json:"payload"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone string `json:"phone"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Event       respjson.Field
		FlowID      respjson.Field
		Location    respjson.Field
		Open        respjson.Field
		Payload     respjson.Field
		Phone       respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCarouselCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageCarouselCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplatePendingDefinitionStlMessageCarouselCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body string `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Title       respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCarouselCardButtonEvent) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatePendingDefinitionStlMessageCarouselCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageCarouselCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCarouselCardButtonLocation) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatePendingDefinitionStlMessageCarouselCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageCarouselCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageCarouselCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageCarouselCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageContact struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// name. Name the contact; never remove it.
	Name string `json:"name" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// phone number. Let the recipient save or call the number; keep it where the
	// channel's card takes one.
	Phone string `json:"phone"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Phone       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageContact) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
type TemplatePendingDefinitionStlMessageLink struct {
	// Aliases: none. Group: Other message types. Usage: Map it to the previewed page's
	// address. Open the page; never remove it.
	URL string `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageLink) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
type TemplatePendingDefinitionStlMessageList struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []TemplatePendingDefinitionStlMessageListSection `json:"sections" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sections    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageList) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageListSection struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []TemplatePendingDefinitionStlMessageListSectionItem `json:"items" api:"required"`
	// Aliases: Multi-select. Group: Lists and pickers. Usage: Map it to the Apple
	// per-section multi-select flag. Let the recipient pick more than one option;
	// where a channel allows one pick only, a good candidate to remove.
	Multiple bool `json:"multiple"`
	// Aliases: Section title. Group: Lists and pickers. Usage: Map it to the Apple
	// list picker section title. Name a group of options; drop it where a channel has
	// no sections.
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Multiple    respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageListSection) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageListSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageListSectionItem struct {
	// Aliases: none. Group: Lists and pickers. Usage: Send it back as the answer when
	// the option is picked. Keep it on every channel that has lists.
	ID string `json:"id" api:"required"`
	// Aliases: Item title. Group: Lists and pickers. Usage: Map it to the option's
	// text. Name the option; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Item image. Group: Lists and pickers. Usage: Map it to the Apple list
	// picker item image (60×60 pt, 180 px @3x). Show a picture beside the option; drop
	// it on Viber.
	Image string `json:"image" format:"uri"`
	// Aliases: Item subtitle. Group: Lists and pickers. Usage: Map it to the WhatsApp
	// list row description (72 characters) or the Apple list picker item subtitle. Add
	// a second line to the option; drop it on Viber.
	Subtitle string `json:"subtitle"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Title       respjson.Field
		Image       respjson.Field
		Subtitle    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageListSectionItem) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageListSectionItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatePendingDefinitionStlMessageLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatePendingDefinitionStlMessageLocationLongitudeUnion `json:"longitude" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address string `json:"address"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		Address     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionStlMessageLocationLatitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingDefinitionStlMessageLocationLatitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingDefinitionStlMessageLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingDefinitionStlMessageLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingDefinitionStlMessageLocationLatitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplatePendingDefinitionStlMessageLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatePendingDefinitionStlMessageLocationLongitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatePendingDefinitionStlMessageLocationLongitudeUnion struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfFloat  respjson.Field
		OfString respjson.Field
		raw      string
	} `json:"-"`
}

func (u TemplatePendingDefinitionStlMessageLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatePendingDefinitionStlMessageLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatePendingDefinitionStlMessageLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatePendingDefinitionStlMessageLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail string `json:"thumbnail" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type TemplatePendingDefinitionStlMessageOffer struct {
	// Aliases: Countdown timer. Group: Commerce and offers. Usage: Map it to the
	// offer's countdown timer (WhatsApp's has_expiration). Show the time left; false
	// shows no expiry, and an offer without a countdown may leave out expiry.
	Countdown bool `json:"countdown"`
	// Aliases: Expiry date. Group: Commerce and offers. Usage: Map it to the offer's
	// expiry date. Say when the offer ends. May be a variable ({{name}}) filled with
	// an ISO 8601 date-time per send. Required unless countdown is false.
	Expiry any `json:"expiry"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Countdown   respjson.Field
		Expiry      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageOffer) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type TemplatePendingDefinitionStlMessageTemplate struct {
	// Aliases: Template category. Group: Approved templates and free-form messages.
	// Usage: Map it to the template category for review, and check category-only
	// features against it (a carousel is marketing only; a location header is utility
	// and marketing only). Drop it on free-form channels.
	//
	// Any of "marketing", "utility", "authentication".
	Category string `json:"category"`
	// Aliases: Template name. Group: Approved templates and free-form messages. Usage:
	// Map it to the template name when submitting for approval. Not used on free-form
	// channels; drop it there.
	Name string `json:"name"`
	// Aliases: Variables. Group: Approved templates and free-form messages. Usage:
	// Read it to find each {{name}} in the text and its example value; send the
	// examples for template review and fill the real values at send time. Keep it on
	// every channel that sends personalized text.
	Variables map[string]TemplatePendingDefinitionStlMessageTemplateVariable `json:"variables"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Category    respjson.Field
		Name        respjson.Field
		Variables   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageTemplate) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatePendingDefinitionStlMessageTemplateVariable struct {
	// Aliases: Sample value. Group: Approved templates and free-form messages. Usage:
	// Send it as the variable's sample for template review, and show it in previews.
	// Not needed on free-form channels.
	Example string `json:"example" api:"required"`
	// Aliases: Fallback value, Saved value. Group: Approved templates and free-form
	// messages. Usage: Fill the variable with it when a send gives no value, so the
	// variable is optional; a send that gives one overrides it. Leave it out to make
	// every send give a value.
	Default string `json:"default"`
	// Aliases: Format, Validation, Regex. Group: Approved templates and free-form
	// messages. Usage: Refuse a send whose value for the variable does not match this
	// regular expression, which is not anchored: write ^ and $ to match the whole
	// value. The example and the default must match it. Only for a variable standing
	// for text; a file's address, a coordinate or a date-time has its own format.
	Pattern string `json:"pattern"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Example     respjson.Field
		Default     respjson.Field
		Pattern     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatePendingDefinitionStlMessageTemplateVariable) RawJSON() string { return r.JSON.raw }
func (r *TemplatePendingDefinitionStlMessageTemplateVariable) UnmarshalJSON(data []byte) error {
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
	// Supply nonblank template text, one media item, or both.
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
	// Supply nonblank template text, one media item, or both.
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
	// Up to 1,024 characters for multiChannel, sms and whatsapp, 1,600 for mms and
	// 3,072 for rcs. MMS may omit text when it supplies an attachment.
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
	// Up to 1,024 characters for multiChannel, sms and whatsapp, 1,600 for mms and
	// 3,072 for rcs. MMS may omit text when it supplies an attachment.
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
	// Except for OTP, include text. QUICK_REPLY needs quickReplyType, PHONE_NUMBER
	// needs countryCode and phoneNumber, COPY_CODE needs offerCode, VOICE_CALL needs
	// activeFor, and URL needs urlType and url. A dynamic URL needs one trailing
	// variable.
	Props TemplateButtonProps `json:"props" api:"required"`
	// Use QUICK_REPLY, URL, VOICE_CALL, PHONE_NUMBER, COPY_CODE or OTP. Button types
	// are case-sensitive.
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
	// Except for OTP, include text. QUICK_REPLY needs quickReplyType, PHONE_NUMBER
	// needs countryCode and phoneNumber, COPY_CODE needs offerCode, VOICE_CALL needs
	// activeFor, and URL needs urlType and url. A dynamic URL needs one trailing
	// variable.
	Props TemplateButtonPropsParam `json:"props,omitzero" api:"required"`
	// Use QUICK_REPLY, URL, VOICE_CALL, PHONE_NUMBER, COPY_CODE or OTP. Button types
	// are case-sensitive.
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

// Except for OTP, include text. QUICK_REPLY needs quickReplyType, PHONE_NUMBER
// needs countryCode and phoneNumber, COPY_CODE needs offerCode, VOICE_CALL needs
// activeFor, and URL needs urlType and url. A dynamic URL needs one trailing
// variable.
type TemplateButtonProps struct {
	ActiveFor   int64  `json:"activeFor" api:"required"`
	CountryCode string `json:"countryCode" api:"required"`
	OfferCode   string `json:"offerCode" api:"required"`
	PhoneNumber string `json:"phoneNumber" api:"required"`
	// For QUICK_REPLY, use custom or pre-configured.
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
	Text string `json:"text" api:"required"`
	// An HTTP or HTTPS address. Static URLs have no variables. A dynamic URL ends in
	// its single variable placeholder.
	URL string `json:"url" api:"required"`
	// For URL, use static or dynamic.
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

// Except for OTP, include text. QUICK_REPLY needs quickReplyType, PHONE_NUMBER
// needs countryCode and phoneNumber, COPY_CODE needs offerCode, VOICE_CALL needs
// activeFor, and URL needs urlType and url. A dynamic URL needs one trailing
// variable.
//
// The properties ActiveFor, CountryCode, OfferCode, PhoneNumber, QuickReplyType,
// Text, URL, URLType, Variables are required.
type TemplateButtonPropsParam struct {
	ActiveFor   int64  `json:"activeFor" api:"required"`
	CountryCode string `json:"countryCode" api:"required"`
	OfferCode   string `json:"offerCode" api:"required"`
	PhoneNumber string `json:"phoneNumber" api:"required"`
	// For QUICK_REPLY, use custom or pre-configured.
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
	Text string `json:"text" api:"required"`
	// An HTTP or HTTPS address. Static URLs have no variables. A dynamic URL ends in
	// its single variable placeholder.
	URL string `json:"url" api:"required"`
	// For URL, use static or dynamic.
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
// buttons (the legacy definition). Legacy definitions are deprecated and stop
// being accepted on 1 March 2027; write templates as STL (an object with
// `stlVersion`).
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
// buttons (the legacy definition). Legacy definitions are deprecated and stop
// being accepted on 1 March 2027; write templates as STL (an object with
// `stlVersion`).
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
	// Nonblank literal footer text. Placeholders are rejected.
	Template string `json:"template" api:"required"`
	// The type of footer (typically "text")
	Type string `json:"type" api:"nullable"`
	// Footer text cannot contain variables. Omit this list or leave it empty.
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
	// Nonblank literal footer text. Placeholders are rejected.
	Template string `json:"template" api:"required"`
	// The type of footer (typically "text")
	Type param.Opt[string] `json:"type,omitzero"`
	// Footer text cannot contain variables. Omit this list or leave it empty.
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
	// Header kinds supported for Meta submission. Saving a draft can apply text rules
	// to an unknown kind; submission rejects unsupported kinds. On creation, media
	// headers require an s.dm sample in example_url or the media variable's sample. On
	// update it is optional.
	//
	// text — up to 60 characters, at most one variable. image — png, jpg or jpeg.
	// video — mp4. gif — mp4, max 3.5MB. WhatsApp renders larger files as an ordinary
	// video. document — pdf or docx; only the first page is shown as a thumbnail, so
	// pdf is the practical choice. location — a map pin, supplied through Location.
	//
	// Kept lowercase because MetaToTemplateConverter writes Meta's format through
	// ToLowerInvariant() into this field on import, and the two are compared directly.
	Type string `json:"type" api:"nullable"`
	// A text header accepts one variable. A location header can contain four.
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
	// Header kinds supported for Meta submission. Saving a draft can apply text rules
	// to an unknown kind; submission rejects unsupported kinds. On creation, media
	// headers require an s.dm sample in example_url or the media variable's sample. On
	// update it is optional.
	//
	// text — up to 60 characters, at most one variable. image — png, jpg or jpeg.
	// video — mp4. gif — mp4, max 3.5MB. WhatsApp renders larger files as an ordinary
	// video. document — pdf or docx; only the first page is shown as a thumbnail, so
	// pdf is the practical choice. location — a map pin, supplied through Location.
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
	// A text header accepts one variable. A location header can contain four.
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
	// Optional, case-insensitive: image, video, document or contact.
	MediaType string `json:"mediaType" api:"nullable"`
	// When supplied, use a public HTTPS URL with a DNS hostname. IP literals are
	// refused.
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
	// Optional, case-insensitive: image, video, document or contact.
	MediaType param.Opt[string] `json:"mediaType,omitzero"`
	// When supplied, use a public HTTPS URL with a DNS hostname. IP literals are
	// refused.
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

// Supply nonblank template text, one media item, or both.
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

// Supply nonblank template text, one media item, or both.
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
	// Trimmed and lowercased. If nonblank, use up to 100 letters, digits and
	// underscores, starting with a letter or digit. A UUID must be supplied as id.
	Slug param.Opt[string] `json:"slug,omitzero"`
	// Values by variable name. Omit or leave blank to use a configured default.
	// Missing media slots are required only when all resolved channels are WhatsApp.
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
	// Values by variable name. Omit or leave blank to use a configured default.
	// Missing media slots are required only when all resolved channels are WhatsApp.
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
	// Trimmed and lowercased. If nonblank, use up to 100 letters, digits and
	// underscores, starting with a letter or digit. A UUID must be supplied as id.
	Slug param.Opt[string] `json:"slug,omitzero"`
	// Values by variable name. Omit or leave blank to use a configured default.
	// Missing media slots are required only when all resolved channels are WhatsApp.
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
	Name string `json:"name" api:"required"`
	// For variable, supply variableType and a sample (optional for authentication
	// templates). For link, supply url. For media, supply mediaType.
	Props TemplateVariableProps `json:"props" api:"required"`
	// Use variable, link or media. Each type requires different props.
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
	Name string `json:"name" api:"required"`
	// For variable, supply variableType and a sample (optional for authentication
	// templates). For link, supply url. For media, supply mediaType.
	Props TemplateVariablePropsParam `json:"props,omitzero" api:"required"`
	// Use variable, link or media. Each type requires different props.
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

// For variable, supply variableType and a sample (optional for authentication
// templates). For link, supply url. For media, supply mediaType.
type TemplateVariableProps struct {
	// Media format. A header media slot can supply a sample without a static URL.
	MediaType string `json:"mediaType" api:"required"`
	// Example value substituted into the template when previewing it and when
	// submitting it to Meta for review. Free text by nature, so the converter accepts
	// a JSON number or boolean here and normalizes it — see
	// JsonScalarToStringConverter for why — and guarantees it is always serialized
	// back out as a JSON string.
	Sample string `json:"sample" api:"required"`
	URL    string `json:"url" api:"required"`
	// Variable type: text, link, image or file.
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

// For variable, supply variableType and a sample (optional for authentication
// templates). For link, supply url. For media, supply mediaType.
//
// The properties MediaType, Sample, URL, VariableType are required.
type TemplateVariablePropsParam struct {
	// Media format. A header media slot can supply a sample without a static URL.
	MediaType string `json:"mediaType" api:"required"`
	// Example value substituted into the template when previewing it and when
	// submitting it to Meta for review. Free text by nature, so the converter accepts
	// a JSON number or boolean here and normalizes it — see
	// JsonScalarToStringConverter for why — and guarantees it is always serialized
	// back out as a JSON string.
	Sample string `json:"sample" api:"required"`
	URL    string `json:"url" api:"required"`
	// Variable type: text, link, image or file.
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
	// if not provided) When nonblank, use MARKETING, UTILITY or AUTHENTICATION.
	Category param.Opt[string] `json:"category,omitzero"`
	// Reserved after trimming, ignoring case: from-org-template,
	// from-inherited-template, from-agent and from-mcp.
	CreationSource param.Opt[string] `json:"creation_source,omitzero"`
	// Template language code (e.g., en_US) (optional, auto-detected if not provided)
	Language param.Opt[string] `json:"language,omitzero"`
	// Template display name (optional). When omitted or blank, a name is generated
	// from the template's content. It can be changed afterwards with PUT
	// /v3/templates/{id}. Up to 255 characters after trimming.
	Name param.Opt[string] `json:"name,omitzero"`
	// Create this template automatically on every sender profile of the organization,
	// now and in future (default: false). Accepted only from an organization that has
	// been enabled for it, and only at creation — it cannot be changed afterwards.
	AutoCreateForSp param.Opt[bool] `json:"auto_create_for_sp,omitzero"`
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox param.Opt[bool] `json:"sandbox,omitzero"`
	// Whether to submit the template for review after creation (default: false)
	SubmitForReview param.Opt[bool]   `json:"submit_for_review,omitzero"`
	IdempotencyKey  param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID      param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	// STL documents of channels that send content of their own instead of definition,
	// by channel name (for example sms). Only with an STL definition; a null value
	// gives that channel nothing of its own.
	ChannelDefinitions map[string]any `json:"channel_definitions,omitzero"`
	// A legacy definition, or an STL document (an object with `stlVersion`, see
	// stl.schema.json). Legacy definitions are deprecated and stop being accepted on 1
	// March 2027; write templates as STL (an object with `stlVersion`).
	Definition TemplateNewParamsDefinitionUnion `json:"definition,omitzero"`
	paramObj
}

func (r TemplateNewParams) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateNewParamsDefinitionUnion struct {
	OfTemplateDefinition *TemplateDefinitionParam               `json:",omitzero,inline"`
	OfStlMessage         *TemplateNewParamsDefinitionStlMessage `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateNewParamsDefinitionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTemplateDefinition, u.OfStlMessage)
}
func (u *TemplateNewParamsDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
//
// The properties Body, StlVersion are required.
type TemplateNewParamsDefinitionStlMessage struct {
	// Aliases: Body, SMS body, Text, Caption, Content, Description, Prompt, Paragraph.
	// Group: Text and length limits. Usage: Map it to the channel's main text field
	// (body, text, caption, card description or list prompt). Show the main message
	// text; every channel supports it, so never remove it.
	Body string `json:"body" api:"required"`
	// Aliases: none. Group: none (document). Usage: Read it first to choose the
	// parsing rules for the rest of the message. Never remove it.
	//
	// Any of "1.0".
	StlVersion string `json:"stlVersion,omitzero" api:"required"`
	// Aliases: Footer. Group: Footer. Usage: Map it to the WhatsApp footer. Show a
	// short static note under the body; a good candidate for removal, or for folding
	// into the body, elsewhere.
	Footer param.Opt[string] `json:"footer,omitzero"`
	// Aliases: Header, Bubble title. Group: Header. Usage: Map it to the WhatsApp text
	// header, the RCS card title, or the Apple bubble title (on a text message, its
	// bold subject). Show a short title above the body; a good candidate to fold into
	// the first line of the body where a channel has no header.
	Header param.Opt[string] `json:"header,omitzero"`
	// Aliases: Subject, MMS subject. Group: Header. Usage: Map it to the MMS subject
	// line. Show a short line above the message where the channel has a subject;
	// channels without one ignore it, so never fold it into the body.
	Subject param.Opt[string] `json:"subject,omitzero"`
	// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
	// it to the WhatsApp authentication template or an RCS one-time code read by the
	// SMS Retriever API. Give the recipient a one-time code; where a channel has no
	// code feature, a good candidate to fall back to a code in the body.
	Auth TemplateNewParamsDefinitionStlMessageAuth `json:"auth,omitzero"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []TemplateNewParamsDefinitionStlMessageButton `json:"buttons,omitzero"`
	Card    TemplateNewParamsDefinitionStlMessageCard     `json:"card,omitzero"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel TemplateNewParamsDefinitionStlMessageCarousel `json:"carousel,omitzero"`
	Contact  TemplateNewParamsDefinitionStlMessageContact  `json:"contact,omitzero"`
	// Aliases: Formatting; Markdown (markdown). Group: Text formatting. Usage: Read it
	// to turn STL marks in the text into the channel's markup. Where a channel has no
	// formatting, strip the marks and keep the words; a good candidate to simplify to
	// plain.
	//
	// Any of "plain", "markdown".
	Format string `json:"format,omitzero"`
	// Aliases: Link preview, Rich link, URL message. Group: Other message types.
	// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
	// Show a web page as a tappable preview; elsewhere a good candidate to simplify
	// into the URL in the body.
	Link TemplateNewParamsDefinitionStlMessageLink `json:"link,omitzero"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     TemplateNewParamsDefinitionStlMessageList     `json:"list,omitzero"`
	Location TemplateNewParamsDefinitionStlMessageLocation `json:"location,omitzero"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []TemplateNewParamsDefinitionStlMessageMedia `json:"media,omitzero"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer TemplateNewParamsDefinitionStlMessageOffer `json:"offer,omitzero"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template TemplateNewParamsDefinitionStlMessageTemplate `json:"template,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessage) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessage](
		"stlVersion", "1.0",
	)
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessage](
		"format", "plain", "markdown",
	)
}

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
//
// The properties Code, Method are required.
type TemplateNewParamsDefinitionStlMessageAuth struct {
	// Aliases: OTP code. Group: Payments and authentication. Usage: Map it to the
	// one-time code (on WhatsApp, the only variable). Give the recipient the code;
	// never remove it.
	Code string `json:"code" api:"required"`
	// Aliases: OTP (otp). Group: Payments and authentication. Usage: Read it to choose
	// the kind of authentication; STL 1.0 has one-time codes only. Never remove it.
	//
	// Any of "otp".
	Method string `json:"method,omitzero" api:"required"`
	// Aliases: Code expiration, Expiry note. Group: Payments and authentication.
	// Usage: Map it to the expiry footer WhatsApp adds ("This code expires in 10
	// minutes."). Say how long the code lasts; other channels ignore it, since their
	// text is the body.
	ExpiryMinutes param.Opt[int64] `json:"expiryMinutes,omitzero"`
	// Aliases: Button label. Group: Payments and authentication. Usage: Map it to the
	// label of the code button. Name the action; channels that set their own label
	// ignore it.
	Label param.Opt[string] `json:"label,omitzero"`
	// Aliases: Security recommendation. Group: Payments and authentication. Usage: Map
	// it to the security line WhatsApp adds after the code ("For your security, do not
	// share this code."). Warn the recipient not to share the code; other channels
	// ignore it, since their text is the body.
	SecurityNote param.Opt[bool] `json:"securityNote,omitzero"`
	// Aliases: Supported apps, Autofill apps. Group: Payments and authentication.
	// Usage: Map it to WhatsApp's supported apps for a one-tap button. Needed for
	// one-tap; other channels ignore it today.
	Apps []TemplateNewParamsDefinitionStlMessageAuthApp `json:"apps,omitzero"`
	// Aliases: OTP button; Copy code (copyCode); One-tap (oneTap). Group: Payments and
	// authentication. Usage: Map it to the WhatsApp authentication button type. Let
	// the recipient copy or autofill the code in one tap; drop it on channels without
	// code buttons.
	//
	// Any of "copyCode", "oneTap".
	Delivery string `json:"delivery,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageAuth) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageAuth
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageAuth](
		"method", "otp",
	)
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageAuth](
		"delivery", "copyCode", "oneTap",
	)
}

// The properties PackageName, SignatureHash are required.
type TemplateNewParamsDefinitionStlMessageAuthApp struct {
	// Aliases: Package name. Group: Payments and authentication. Usage: Map it to the
	// Android package name of the app that fills in the code. Name the app; never
	// remove it.
	PackageName string `json:"packageName" api:"required"`
	// Aliases: App signature hash. Group: Payments and authentication. Usage: Map it
	// to the app's 11-character signing-key hash, the one Android's SMS Retriever
	// uses. Prove the app is the one named; never remove it.
	SignatureHash string `json:"signatureHash" api:"required"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageAuthApp) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageAuthApp
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageAuthApp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Label, Type are required.
type TemplateNewParamsDefinitionStlMessageButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code param.Opt[string] `json:"code,omitzero"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID param.Opt[string] `json:"flowId,omitzero"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload param.Opt[string] `json:"payload,omitzero"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone param.Opt[string] `json:"phone,omitzero"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event    TemplateNewParamsDefinitionStlMessageButtonEvent    `json:"event,omitzero"`
	Location TemplateNewParamsDefinitionStlMessageButtonLocation `json:"location,omitzero"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open,omitzero"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size,omitzero"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageButton) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageButton
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageButton](
		"type", "reply", "url", "call", "copyCode", "shareLocation", "viewLocation", "calendar", "flow",
	)
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageButton](
		"open", "browser", "webview",
	)
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageButton](
		"size", "full", "half", "tall",
	)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
//
// The properties End, Start, Title are required.
type TemplateNewParamsDefinitionStlMessageButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body param.Opt[string] `json:"body,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageButtonEvent) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageButtonEvent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type TemplateNewParamsDefinitionStlMessageButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateNewParamsDefinitionStlMessageButtonLocationLatitudeUnion `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateNewParamsDefinitionStlMessageButtonLocationLongitudeUnion `json:"longitude,omitzero" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address param.Opt[string] `json:"address,omitzero"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageButtonLocation) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageButtonLocation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateNewParamsDefinitionStlMessageButtonLocationLatitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateNewParamsDefinitionStlMessageButtonLocationLatitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateNewParamsDefinitionStlMessageButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateNewParamsDefinitionStlMessageButtonLocationLongitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateNewParamsDefinitionStlMessageButtonLocationLongitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateNewParamsDefinitionStlMessageButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type TemplateNewParamsDefinitionStlMessageCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body param.Opt[string] `json:"body,omitzero"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title param.Opt[string] `json:"title,omitzero"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateNewParamsDefinitionStlMessageCardButton `json:"buttons,omitzero"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout TemplateNewParamsDefinitionStlMessageCardLayout `json:"layout,omitzero"`
	Media  TemplateNewParamsDefinitionStlMessageCardMedia  `json:"media,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCard) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCard
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Label, Type are required.
type TemplateNewParamsDefinitionStlMessageCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code param.Opt[string] `json:"code,omitzero"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID param.Opt[string] `json:"flowId,omitzero"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload param.Opt[string] `json:"payload,omitzero"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone param.Opt[string] `json:"phone,omitzero"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event    TemplateNewParamsDefinitionStlMessageCardButtonEvent    `json:"event,omitzero"`
	Location TemplateNewParamsDefinitionStlMessageCardButtonLocation `json:"location,omitzero"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open,omitzero"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size,omitzero"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCardButton) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCardButton
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCardButton](
		"type", "reply", "url", "call", "copyCode", "shareLocation", "viewLocation", "calendar", "flow",
	)
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCardButton](
		"open", "browser", "webview",
	)
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCardButton](
		"size", "full", "half", "tall",
	)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
//
// The properties End, Start, Title are required.
type TemplateNewParamsDefinitionStlMessageCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body param.Opt[string] `json:"body,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCardButtonEvent) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCardButtonEvent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type TemplateNewParamsDefinitionStlMessageCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateNewParamsDefinitionStlMessageCardButtonLocationLatitudeUnion `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateNewParamsDefinitionStlMessageCardButtonLocationLongitudeUnion `json:"longitude,omitzero" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address param.Opt[string] `json:"address,omitzero"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCardButtonLocation) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCardButtonLocation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateNewParamsDefinitionStlMessageCardButtonLocationLatitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateNewParamsDefinitionStlMessageCardButtonLocationLatitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateNewParamsDefinitionStlMessageCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateNewParamsDefinitionStlMessageCardButtonLocationLongitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateNewParamsDefinitionStlMessageCardButtonLocationLongitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateNewParamsDefinitionStlMessageCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type TemplateNewParamsDefinitionStlMessageCardLayout struct {
	// Aliases: Media height. Group: Rich card. Usage: Map it to the RCS media height
	// (short 112, medium 168, tall 264 DP). Size the card's media; drop it elsewhere.
	//
	// Any of "short", "medium", "tall".
	MediaHeight string `json:"mediaHeight,omitzero"`
	// Aliases: Card orientation. Group: Rich card. Usage: Map it to the RCS card
	// orientation. Put the media above or beside the text; drop it elsewhere.
	//
	// Any of "vertical", "horizontal".
	Orientation string `json:"orientation,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCardLayout) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCardLayout
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCardLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCardLayout](
		"mediaHeight", "short", "medium", "tall",
	)
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCardLayout](
		"orientation", "vertical", "horizontal",
	)
}

// The properties Type, URL are required.
type TemplateNewParamsDefinitionStlMessageCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url,omitzero" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail param.Opt[string] `json:"thumbnail,omitzero" format:"uri"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCardMedia) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCardMedia
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCardMedia](
		"type", "image", "video", "audio", "document", "animation", "sticker", "voice", "videoNote", "livePhoto",
	)
}

// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
// carousel or a Telegram media group or slideshow. Show several cards to swipe
// through; where a channel has no carousel, a good candidate to cut to its first
// card or to turn into a list.
//
// The property Cards is required.
type TemplateNewParamsDefinitionStlMessageCarousel struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []TemplateNewParamsDefinitionStlMessageCarouselCard `json:"cards,omitzero" api:"required"`
	// Aliases: Card width. Group: Carousel. Usage: Map it to the RCS carousel card
	// width (small 180 DP, medium 296 DP). Size the cards; drop it on every other
	// channel.
	//
	// Any of "small", "medium".
	Width string `json:"width,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCarousel) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCarousel
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCarousel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCarousel](
		"width", "small", "medium",
	)
}

type TemplateNewParamsDefinitionStlMessageCarouselCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body param.Opt[string] `json:"body,omitzero"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title param.Opt[string] `json:"title,omitzero"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateNewParamsDefinitionStlMessageCarouselCardButton `json:"buttons,omitzero"`
	Media   TemplateNewParamsDefinitionStlMessageCarouselCardMedia    `json:"media,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCarouselCard) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCarouselCard
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Label, Type are required.
type TemplateNewParamsDefinitionStlMessageCarouselCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code param.Opt[string] `json:"code,omitzero"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID param.Opt[string] `json:"flowId,omitzero"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload param.Opt[string] `json:"payload,omitzero"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone param.Opt[string] `json:"phone,omitzero"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event    TemplateNewParamsDefinitionStlMessageCarouselCardButtonEvent    `json:"event,omitzero"`
	Location TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocation `json:"location,omitzero"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open,omitzero"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size,omitzero"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCarouselCardButton) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCarouselCardButton
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCarouselCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCarouselCardButton](
		"type", "reply", "url", "call", "copyCode", "shareLocation", "viewLocation", "calendar", "flow",
	)
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCarouselCardButton](
		"open", "browser", "webview",
	)
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCarouselCardButton](
		"size", "full", "half", "tall",
	)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
//
// The properties End, Start, Title are required.
type TemplateNewParamsDefinitionStlMessageCarouselCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body param.Opt[string] `json:"body,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCarouselCardButtonEvent) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCarouselCardButtonEvent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCarouselCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion `json:"longitude,omitzero" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address param.Opt[string] `json:"address,omitzero"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocation) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateNewParamsDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Type, URL are required.
type TemplateNewParamsDefinitionStlMessageCarouselCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url,omitzero" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail param.Opt[string] `json:"thumbnail,omitzero" format:"uri"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageCarouselCardMedia) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageCarouselCardMedia
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageCarouselCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageCarouselCardMedia](
		"type", "image", "video", "audio", "document", "animation", "sticker", "voice", "videoNote", "livePhoto",
	)
}

// The property Name is required.
type TemplateNewParamsDefinitionStlMessageContact struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// name. Name the contact; never remove it.
	Name string `json:"name" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// phone number. Let the recipient save or call the number; keep it where the
	// channel's card takes one.
	Phone param.Opt[string] `json:"phone,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageContact) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageContact
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
//
// The property URL is required.
type TemplateNewParamsDefinitionStlMessageLink struct {
	// Aliases: none. Group: Other message types. Usage: Map it to the previewed page's
	// address. Open the page; never remove it.
	URL string `json:"url" api:"required" format:"uri"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageLink) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageLink
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
//
// The property Sections is required.
type TemplateNewParamsDefinitionStlMessageList struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []TemplateNewParamsDefinitionStlMessageListSection `json:"sections,omitzero" api:"required"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageList) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageList
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Items is required.
type TemplateNewParamsDefinitionStlMessageListSection struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []TemplateNewParamsDefinitionStlMessageListSectionItem `json:"items,omitzero" api:"required"`
	// Aliases: Multi-select. Group: Lists and pickers. Usage: Map it to the Apple
	// per-section multi-select flag. Let the recipient pick more than one option;
	// where a channel allows one pick only, a good candidate to remove.
	Multiple param.Opt[bool] `json:"multiple,omitzero"`
	// Aliases: Section title. Group: Lists and pickers. Usage: Map it to the Apple
	// list picker section title. Name a group of options; drop it where a channel has
	// no sections.
	Title param.Opt[string] `json:"title,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageListSection) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageListSection
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageListSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ID, Title are required.
type TemplateNewParamsDefinitionStlMessageListSectionItem struct {
	// Aliases: none. Group: Lists and pickers. Usage: Send it back as the answer when
	// the option is picked. Keep it on every channel that has lists.
	ID string `json:"id" api:"required"`
	// Aliases: Item title. Group: Lists and pickers. Usage: Map it to the option's
	// text. Name the option; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Item image. Group: Lists and pickers. Usage: Map it to the Apple list
	// picker item image (60×60 pt, 180 px @3x). Show a picture beside the option; drop
	// it on Viber.
	Image param.Opt[string] `json:"image,omitzero" format:"uri"`
	// Aliases: Item subtitle. Group: Lists and pickers. Usage: Map it to the WhatsApp
	// list row description (72 characters) or the Apple list picker item subtitle. Add
	// a second line to the option; drop it on Viber.
	Subtitle param.Opt[string] `json:"subtitle,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageListSectionItem) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageListSectionItem
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageListSectionItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type TemplateNewParamsDefinitionStlMessageLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateNewParamsDefinitionStlMessageLocationLatitudeUnion `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateNewParamsDefinitionStlMessageLocationLongitudeUnion `json:"longitude,omitzero" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address param.Opt[string] `json:"address,omitzero"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageLocation) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageLocation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateNewParamsDefinitionStlMessageLocationLatitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateNewParamsDefinitionStlMessageLocationLatitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateNewParamsDefinitionStlMessageLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateNewParamsDefinitionStlMessageLocationLongitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateNewParamsDefinitionStlMessageLocationLongitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateNewParamsDefinitionStlMessageLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Type, URL are required.
type TemplateNewParamsDefinitionStlMessageMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url,omitzero" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail param.Opt[string] `json:"thumbnail,omitzero" format:"uri"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageMedia) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageMedia
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageMedia](
		"type", "image", "video", "audio", "document", "animation", "sticker", "voice", "videoNote", "livePhoto",
	)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type TemplateNewParamsDefinitionStlMessageOffer struct {
	// Aliases: Countdown timer. Group: Commerce and offers. Usage: Map it to the
	// offer's countdown timer (WhatsApp's has_expiration). Show the time left; false
	// shows no expiry, and an offer without a countdown may leave out expiry.
	Countdown param.Opt[bool] `json:"countdown,omitzero"`
	// Aliases: Expiry date. Group: Commerce and offers. Usage: Map it to the offer's
	// expiry date. Say when the offer ends. May be a variable ({{name}}) filled with
	// an ISO 8601 date-time per send. Required unless countdown is false.
	Expiry any `json:"expiry,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageOffer) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageOffer
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type TemplateNewParamsDefinitionStlMessageTemplate struct {
	// Aliases: Template name. Group: Approved templates and free-form messages. Usage:
	// Map it to the template name when submitting for approval. Not used on free-form
	// channels; drop it there.
	Name param.Opt[string] `json:"name,omitzero"`
	// Aliases: Template category. Group: Approved templates and free-form messages.
	// Usage: Map it to the template category for review, and check category-only
	// features against it (a carousel is marketing only; a location header is utility
	// and marketing only). Drop it on free-form channels.
	//
	// Any of "marketing", "utility", "authentication".
	Category string `json:"category,omitzero"`
	// Aliases: Variables. Group: Approved templates and free-form messages. Usage:
	// Read it to find each {{name}} in the text and its example value; send the
	// examples for template review and fill the real values at send time. Keep it on
	// every channel that sends personalized text.
	Variables map[string]TemplateNewParamsDefinitionStlMessageTemplateVariable `json:"variables,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageTemplate) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageTemplate
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateNewParamsDefinitionStlMessageTemplate](
		"category", "marketing", "utility", "authentication",
	)
}

// The property Example is required.
type TemplateNewParamsDefinitionStlMessageTemplateVariable struct {
	// Aliases: Sample value. Group: Approved templates and free-form messages. Usage:
	// Send it as the variable's sample for template review, and show it in previews.
	// Not needed on free-form channels.
	Example string `json:"example" api:"required"`
	// Aliases: Fallback value, Saved value. Group: Approved templates and free-form
	// messages. Usage: Fill the variable with it when a send gives no value, so the
	// variable is optional; a send that gives one overrides it. Leave it out to make
	// every send give a value.
	Default param.Opt[string] `json:"default,omitzero"`
	// Aliases: Format, Validation, Regex. Group: Approved templates and free-form
	// messages. Usage: Refuse a send whose value for the variable does not match this
	// regular expression, which is not anchored: write ^ and $ to match the whole
	// value. The example and the default must match it. Only for a variable standing
	// for text; a file's address, a coordinate or a date-time has its own format.
	Pattern param.Opt[string] `json:"pattern,omitzero"`
	paramObj
}

func (r TemplateNewParamsDefinitionStlMessageTemplateVariable) MarshalJSON() (data []byte, err error) {
	type shadow TemplateNewParamsDefinitionStlMessageTemplateVariable
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateNewParamsDefinitionStlMessageTemplateVariable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateGetParams struct {
	// For a template written as content (STL): the version whose definition and
	// channel_definitions to return, a number from 1. Without it, what the template
	// sends now. A legacy template refuses it.
	Version    param.Opt[int64]  `query:"version,omitzero" json:"-"`
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [TemplateGetParams]'s query parameters as `url.Values`.
func (r TemplateGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type TemplateUpdateParams struct {
	// Template category: MARKETING, UTILITY, AUTHENTICATION When nonblank, use
	// MARKETING, UTILITY or AUTHENTICATION.
	Category param.Opt[string] `json:"category,omitzero"`
	// Template language code (e.g., en_US)
	Language param.Opt[string] `json:"language,omitzero"`
	// Display name. Legacy templates reserve the sent\_ prefix, ignoring leading
	// whitespace and case.
	Name param.Opt[string] `json:"name,omitzero"`
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox param.Opt[bool] `json:"sandbox,omitzero"`
	// Whether to submit the template for review after updating (default: false)
	SubmitForReview param.Opt[bool]   `json:"submit_for_review,omitzero"`
	IdempotencyKey  param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID      param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	// STL documents of channels that send content of their own instead of definition,
	// by channel name (for example sms). STL templates only; a null value takes that
	// channel's own document away.
	ChannelDefinitions map[string]any `json:"channel_definitions,omitzero"`
	// A legacy definition (header, body, footer, buttons), or an STL document (an
	// object with `stlVersion`, see stl.schema.json). An STL document is accepted on
	// an STL template only. Legacy definitions are deprecated and stop being accepted
	// on 1 March 2027; write templates as STL (an object with `stlVersion`).
	Definition TemplateUpdateParamsDefinitionUnion `json:"definition,omitzero"`
	paramObj
}

func (r TemplateUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateUpdateParamsDefinitionUnion struct {
	OfTemplateDefinition *TemplateDefinitionParam                  `json:",omitzero,inline"`
	OfStlMessage         *TemplateUpdateParamsDefinitionStlMessage `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateUpdateParamsDefinitionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTemplateDefinition, u.OfStlMessage)
}
func (u *TemplateUpdateParamsDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
//
// The properties Body, StlVersion are required.
type TemplateUpdateParamsDefinitionStlMessage struct {
	// Aliases: Body, SMS body, Text, Caption, Content, Description, Prompt, Paragraph.
	// Group: Text and length limits. Usage: Map it to the channel's main text field
	// (body, text, caption, card description or list prompt). Show the main message
	// text; every channel supports it, so never remove it.
	Body string `json:"body" api:"required"`
	// Aliases: none. Group: none (document). Usage: Read it first to choose the
	// parsing rules for the rest of the message. Never remove it.
	//
	// Any of "1.0".
	StlVersion string `json:"stlVersion,omitzero" api:"required"`
	// Aliases: Footer. Group: Footer. Usage: Map it to the WhatsApp footer. Show a
	// short static note under the body; a good candidate for removal, or for folding
	// into the body, elsewhere.
	Footer param.Opt[string] `json:"footer,omitzero"`
	// Aliases: Header, Bubble title. Group: Header. Usage: Map it to the WhatsApp text
	// header, the RCS card title, or the Apple bubble title (on a text message, its
	// bold subject). Show a short title above the body; a good candidate to fold into
	// the first line of the body where a channel has no header.
	Header param.Opt[string] `json:"header,omitzero"`
	// Aliases: Subject, MMS subject. Group: Header. Usage: Map it to the MMS subject
	// line. Show a short line above the message where the channel has a subject;
	// channels without one ignore it, so never fold it into the body.
	Subject param.Opt[string] `json:"subject,omitzero"`
	// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
	// it to the WhatsApp authentication template or an RCS one-time code read by the
	// SMS Retriever API. Give the recipient a one-time code; where a channel has no
	// code feature, a good candidate to fall back to a code in the body.
	Auth TemplateUpdateParamsDefinitionStlMessageAuth `json:"auth,omitzero"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []TemplateUpdateParamsDefinitionStlMessageButton `json:"buttons,omitzero"`
	Card    TemplateUpdateParamsDefinitionStlMessageCard     `json:"card,omitzero"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel TemplateUpdateParamsDefinitionStlMessageCarousel `json:"carousel,omitzero"`
	Contact  TemplateUpdateParamsDefinitionStlMessageContact  `json:"contact,omitzero"`
	// Aliases: Formatting; Markdown (markdown). Group: Text formatting. Usage: Read it
	// to turn STL marks in the text into the channel's markup. Where a channel has no
	// formatting, strip the marks and keep the words; a good candidate to simplify to
	// plain.
	//
	// Any of "plain", "markdown".
	Format string `json:"format,omitzero"`
	// Aliases: Link preview, Rich link, URL message. Group: Other message types.
	// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
	// Show a web page as a tappable preview; elsewhere a good candidate to simplify
	// into the URL in the body.
	Link TemplateUpdateParamsDefinitionStlMessageLink `json:"link,omitzero"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     TemplateUpdateParamsDefinitionStlMessageList     `json:"list,omitzero"`
	Location TemplateUpdateParamsDefinitionStlMessageLocation `json:"location,omitzero"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []TemplateUpdateParamsDefinitionStlMessageMedia `json:"media,omitzero"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer TemplateUpdateParamsDefinitionStlMessageOffer `json:"offer,omitzero"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template TemplateUpdateParamsDefinitionStlMessageTemplate `json:"template,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessage) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessage](
		"stlVersion", "1.0",
	)
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessage](
		"format", "plain", "markdown",
	)
}

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
//
// The properties Code, Method are required.
type TemplateUpdateParamsDefinitionStlMessageAuth struct {
	// Aliases: OTP code. Group: Payments and authentication. Usage: Map it to the
	// one-time code (on WhatsApp, the only variable). Give the recipient the code;
	// never remove it.
	Code string `json:"code" api:"required"`
	// Aliases: OTP (otp). Group: Payments and authentication. Usage: Read it to choose
	// the kind of authentication; STL 1.0 has one-time codes only. Never remove it.
	//
	// Any of "otp".
	Method string `json:"method,omitzero" api:"required"`
	// Aliases: Code expiration, Expiry note. Group: Payments and authentication.
	// Usage: Map it to the expiry footer WhatsApp adds ("This code expires in 10
	// minutes."). Say how long the code lasts; other channels ignore it, since their
	// text is the body.
	ExpiryMinutes param.Opt[int64] `json:"expiryMinutes,omitzero"`
	// Aliases: Button label. Group: Payments and authentication. Usage: Map it to the
	// label of the code button. Name the action; channels that set their own label
	// ignore it.
	Label param.Opt[string] `json:"label,omitzero"`
	// Aliases: Security recommendation. Group: Payments and authentication. Usage: Map
	// it to the security line WhatsApp adds after the code ("For your security, do not
	// share this code."). Warn the recipient not to share the code; other channels
	// ignore it, since their text is the body.
	SecurityNote param.Opt[bool] `json:"securityNote,omitzero"`
	// Aliases: Supported apps, Autofill apps. Group: Payments and authentication.
	// Usage: Map it to WhatsApp's supported apps for a one-tap button. Needed for
	// one-tap; other channels ignore it today.
	Apps []TemplateUpdateParamsDefinitionStlMessageAuthApp `json:"apps,omitzero"`
	// Aliases: OTP button; Copy code (copyCode); One-tap (oneTap). Group: Payments and
	// authentication. Usage: Map it to the WhatsApp authentication button type. Let
	// the recipient copy or autofill the code in one tap; drop it on channels without
	// code buttons.
	//
	// Any of "copyCode", "oneTap".
	Delivery string `json:"delivery,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageAuth) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageAuth
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageAuth](
		"method", "otp",
	)
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageAuth](
		"delivery", "copyCode", "oneTap",
	)
}

// The properties PackageName, SignatureHash are required.
type TemplateUpdateParamsDefinitionStlMessageAuthApp struct {
	// Aliases: Package name. Group: Payments and authentication. Usage: Map it to the
	// Android package name of the app that fills in the code. Name the app; never
	// remove it.
	PackageName string `json:"packageName" api:"required"`
	// Aliases: App signature hash. Group: Payments and authentication. Usage: Map it
	// to the app's 11-character signing-key hash, the one Android's SMS Retriever
	// uses. Prove the app is the one named; never remove it.
	SignatureHash string `json:"signatureHash" api:"required"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageAuthApp) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageAuthApp
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageAuthApp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Label, Type are required.
type TemplateUpdateParamsDefinitionStlMessageButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code param.Opt[string] `json:"code,omitzero"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID param.Opt[string] `json:"flowId,omitzero"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload param.Opt[string] `json:"payload,omitzero"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone param.Opt[string] `json:"phone,omitzero"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event    TemplateUpdateParamsDefinitionStlMessageButtonEvent    `json:"event,omitzero"`
	Location TemplateUpdateParamsDefinitionStlMessageButtonLocation `json:"location,omitzero"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open,omitzero"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size,omitzero"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageButton) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageButton
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageButton](
		"type", "reply", "url", "call", "copyCode", "shareLocation", "viewLocation", "calendar", "flow",
	)
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageButton](
		"open", "browser", "webview",
	)
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageButton](
		"size", "full", "half", "tall",
	)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
//
// The properties End, Start, Title are required.
type TemplateUpdateParamsDefinitionStlMessageButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body param.Opt[string] `json:"body,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageButtonEvent) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageButtonEvent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type TemplateUpdateParamsDefinitionStlMessageButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateUpdateParamsDefinitionStlMessageButtonLocationLatitudeUnion `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateUpdateParamsDefinitionStlMessageButtonLocationLongitudeUnion `json:"longitude,omitzero" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address param.Opt[string] `json:"address,omitzero"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageButtonLocation) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageButtonLocation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateUpdateParamsDefinitionStlMessageButtonLocationLatitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateUpdateParamsDefinitionStlMessageButtonLocationLatitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateUpdateParamsDefinitionStlMessageButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateUpdateParamsDefinitionStlMessageButtonLocationLongitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateUpdateParamsDefinitionStlMessageButtonLocationLongitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateUpdateParamsDefinitionStlMessageButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type TemplateUpdateParamsDefinitionStlMessageCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body param.Opt[string] `json:"body,omitzero"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title param.Opt[string] `json:"title,omitzero"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateUpdateParamsDefinitionStlMessageCardButton `json:"buttons,omitzero"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout TemplateUpdateParamsDefinitionStlMessageCardLayout `json:"layout,omitzero"`
	Media  TemplateUpdateParamsDefinitionStlMessageCardMedia  `json:"media,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCard) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCard
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Label, Type are required.
type TemplateUpdateParamsDefinitionStlMessageCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code param.Opt[string] `json:"code,omitzero"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID param.Opt[string] `json:"flowId,omitzero"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload param.Opt[string] `json:"payload,omitzero"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone param.Opt[string] `json:"phone,omitzero"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event    TemplateUpdateParamsDefinitionStlMessageCardButtonEvent    `json:"event,omitzero"`
	Location TemplateUpdateParamsDefinitionStlMessageCardButtonLocation `json:"location,omitzero"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open,omitzero"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size,omitzero"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCardButton) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCardButton
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCardButton](
		"type", "reply", "url", "call", "copyCode", "shareLocation", "viewLocation", "calendar", "flow",
	)
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCardButton](
		"open", "browser", "webview",
	)
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCardButton](
		"size", "full", "half", "tall",
	)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
//
// The properties End, Start, Title are required.
type TemplateUpdateParamsDefinitionStlMessageCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body param.Opt[string] `json:"body,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCardButtonEvent) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCardButtonEvent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type TemplateUpdateParamsDefinitionStlMessageCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateUpdateParamsDefinitionStlMessageCardButtonLocationLatitudeUnion `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateUpdateParamsDefinitionStlMessageCardButtonLocationLongitudeUnion `json:"longitude,omitzero" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address param.Opt[string] `json:"address,omitzero"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCardButtonLocation) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCardButtonLocation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateUpdateParamsDefinitionStlMessageCardButtonLocationLatitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateUpdateParamsDefinitionStlMessageCardButtonLocationLatitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateUpdateParamsDefinitionStlMessageCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateUpdateParamsDefinitionStlMessageCardButtonLocationLongitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateUpdateParamsDefinitionStlMessageCardButtonLocationLongitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateUpdateParamsDefinitionStlMessageCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type TemplateUpdateParamsDefinitionStlMessageCardLayout struct {
	// Aliases: Media height. Group: Rich card. Usage: Map it to the RCS media height
	// (short 112, medium 168, tall 264 DP). Size the card's media; drop it elsewhere.
	//
	// Any of "short", "medium", "tall".
	MediaHeight string `json:"mediaHeight,omitzero"`
	// Aliases: Card orientation. Group: Rich card. Usage: Map it to the RCS card
	// orientation. Put the media above or beside the text; drop it elsewhere.
	//
	// Any of "vertical", "horizontal".
	Orientation string `json:"orientation,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCardLayout) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCardLayout
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCardLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCardLayout](
		"mediaHeight", "short", "medium", "tall",
	)
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCardLayout](
		"orientation", "vertical", "horizontal",
	)
}

// The properties Type, URL are required.
type TemplateUpdateParamsDefinitionStlMessageCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url,omitzero" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail param.Opt[string] `json:"thumbnail,omitzero" format:"uri"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCardMedia) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCardMedia
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCardMedia](
		"type", "image", "video", "audio", "document", "animation", "sticker", "voice", "videoNote", "livePhoto",
	)
}

// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
// carousel or a Telegram media group or slideshow. Show several cards to swipe
// through; where a channel has no carousel, a good candidate to cut to its first
// card or to turn into a list.
//
// The property Cards is required.
type TemplateUpdateParamsDefinitionStlMessageCarousel struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []TemplateUpdateParamsDefinitionStlMessageCarouselCard `json:"cards,omitzero" api:"required"`
	// Aliases: Card width. Group: Carousel. Usage: Map it to the RCS carousel card
	// width (small 180 DP, medium 296 DP). Size the cards; drop it on every other
	// channel.
	//
	// Any of "small", "medium".
	Width string `json:"width,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCarousel) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCarousel
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCarousel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCarousel](
		"width", "small", "medium",
	)
}

type TemplateUpdateParamsDefinitionStlMessageCarouselCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body param.Opt[string] `json:"body,omitzero"`
	// Aliases: Title, Card title. Group: Rich card. Usage: Map it to the card title
	// (RCS 200 characters; Viber 38). Name the card; a good candidate to fold into the
	// card text where a channel has no card title (WhatsApp).
	Title param.Opt[string] `json:"title,omitzero"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateUpdateParamsDefinitionStlMessageCarouselCardButton `json:"buttons,omitzero"`
	Media   TemplateUpdateParamsDefinitionStlMessageCarouselCardMedia    `json:"media,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCarouselCard) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCarouselCard
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Label, Type are required.
type TemplateUpdateParamsDefinitionStlMessageCarouselCardButton struct {
	// Aliases: Button label. Group: Buttons and suggested replies. Usage: Map it to
	// the button's text. Name the action; never remove it, and shorten it to the
	// channel's limit (25 on WhatsApp and RCS, 30 on Viber).
	Label string `json:"label" api:"required"`
	// Aliases: Quick reply, Suggested reply, Callback (reply); URL button, Open URL,
	// Mini App, Web app (url); Phone number, Dial (call); Copy code, Copy-text, Coupon
	// code (copyCode); Share location, Request location (shareLocation); View location
	// (viewLocation); Create calendar event (calendar); WhatsApp Flow (flow). Group:
	// Buttons and suggested replies. Usage: Read it to pick the channel's button kind.
	// Do the right thing on tap; drop the button where a channel lacks the kind.
	//
	// Any of "reply", "url", "call", "copyCode", "shareLocation", "viewLocation",
	// "calendar", "flow".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Code. Group: Buttons and suggested replies. Usage: Map it to the code a
	// copyCode button copies (WhatsApp up to 20 characters). Put the code on the
	// clipboard; required for copyCode.
	Code param.Opt[string] `json:"code,omitzero"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID param.Opt[string] `json:"flowId,omitzero"`
	// Aliases: Postback data, Callback data. Group: Buttons and suggested replies.
	// Usage: Send it back when a reply button is tapped (RCS up to 2,048 characters;
	// Telegram 1–64 bytes). Tell the replies apart; where a channel sends back the
	// label only, a good candidate to remove.
	Payload param.Opt[string] `json:"payload,omitzero"`
	// Aliases: Number. Group: Buttons and suggested replies. Usage: Map it to the
	// number a call button dials (WhatsApp 20 characters). Start a phone call;
	// required for call.
	Phone param.Opt[string] `json:"phone,omitzero"`
	// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
	// the event an RCS create-calendar-event action adds. Save the event to the
	// recipient's calendar; required for calendar.
	Event    TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonEvent    `json:"event,omitzero"`
	Location TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocation `json:"location,omitzero"`
	// Aliases: Webview (webview). Group: Buttons and suggested replies. Usage: Map it
	// to the RCS browser or webview choice, or a Telegram Mini App for webview. Open
	// the page in a browser or inside the chat; where a channel opens a browser only,
	// a good candidate to remove.
	//
	// Any of "browser", "webview".
	Open string `json:"open,omitzero"`
	// Aliases: Webview mode. Group: Buttons and suggested replies. Usage: Map it to
	// the RCS webview mode. Size the in-chat page; drop it on every other channel.
	//
	// Any of "full", "half", "tall".
	Size string `json:"size,omitzero"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// address a url button opens (WhatsApp up to 2,000 characters with 1 variable at
	// the end; Viber 1,000). Open the page; required for url.
	URL any `json:"url,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCarouselCardButton) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCarouselCardButton
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCarouselCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCarouselCardButton](
		"type", "reply", "url", "call", "copyCode", "shareLocation", "viewLocation", "calendar", "flow",
	)
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCarouselCardButton](
		"open", "browser", "webview",
	)
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCarouselCardButton](
		"size", "full", "half", "tall",
	)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
//
// The properties End, Start, Title are required.
type TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonEvent struct {
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's end time. Place the event in the calendar; never remove it.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Aliases: none. Group: Buttons and suggested replies. Usage: Map it to the
	// event's start time. Place the event in the calendar; never remove it.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// Aliases: Event title. Group: Buttons and suggested replies. Usage: Map it to the
	// event title (RCS up to 100 characters). Name the event; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Event description. Group: Buttons and suggested replies. Usage: Map it
	// to the event description (RCS up to 500 characters). Describe the event; a good
	// candidate to remove when space is short.
	Body param.Opt[string] `json:"body,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonEvent) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonEvent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion `json:"longitude,omitzero" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address param.Opt[string] `json:"address,omitzero"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocation) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateUpdateParamsDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Type, URL are required.
type TemplateUpdateParamsDefinitionStlMessageCarouselCardMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url,omitzero" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail param.Opt[string] `json:"thumbnail,omitzero" format:"uri"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageCarouselCardMedia) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageCarouselCardMedia
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageCarouselCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageCarouselCardMedia](
		"type", "image", "video", "audio", "document", "animation", "sticker", "voice", "videoNote", "livePhoto",
	)
}

// The property Name is required.
type TemplateUpdateParamsDefinitionStlMessageContact struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// name. Name the contact; never remove it.
	Name string `json:"name" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// phone number. Let the recipient save or call the number; keep it where the
	// channel's card takes one.
	Phone param.Opt[string] `json:"phone,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageContact) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageContact
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
//
// The property URL is required.
type TemplateUpdateParamsDefinitionStlMessageLink struct {
	// Aliases: none. Group: Other message types. Usage: Map it to the previewed page's
	// address. Open the page; never remove it.
	URL string `json:"url" api:"required" format:"uri"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageLink) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageLink
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
//
// The property Sections is required.
type TemplateUpdateParamsDefinitionStlMessageList struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []TemplateUpdateParamsDefinitionStlMessageListSection `json:"sections,omitzero" api:"required"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageList) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageList
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Items is required.
type TemplateUpdateParamsDefinitionStlMessageListSection struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []TemplateUpdateParamsDefinitionStlMessageListSectionItem `json:"items,omitzero" api:"required"`
	// Aliases: Multi-select. Group: Lists and pickers. Usage: Map it to the Apple
	// per-section multi-select flag. Let the recipient pick more than one option;
	// where a channel allows one pick only, a good candidate to remove.
	Multiple param.Opt[bool] `json:"multiple,omitzero"`
	// Aliases: Section title. Group: Lists and pickers. Usage: Map it to the Apple
	// list picker section title. Name a group of options; drop it where a channel has
	// no sections.
	Title param.Opt[string] `json:"title,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageListSection) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageListSection
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageListSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ID, Title are required.
type TemplateUpdateParamsDefinitionStlMessageListSectionItem struct {
	// Aliases: none. Group: Lists and pickers. Usage: Send it back as the answer when
	// the option is picked. Keep it on every channel that has lists.
	ID string `json:"id" api:"required"`
	// Aliases: Item title. Group: Lists and pickers. Usage: Map it to the option's
	// text. Name the option; never remove it.
	Title string `json:"title" api:"required"`
	// Aliases: Item image. Group: Lists and pickers. Usage: Map it to the Apple list
	// picker item image (60×60 pt, 180 px @3x). Show a picture beside the option; drop
	// it on Viber.
	Image param.Opt[string] `json:"image,omitzero" format:"uri"`
	// Aliases: Item subtitle. Group: Lists and pickers. Usage: Map it to the WhatsApp
	// list row description (72 characters) or the Apple list picker item subtitle. Add
	// a second line to the option; drop it on Viber.
	Subtitle param.Opt[string] `json:"subtitle,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageListSectionItem) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageListSectionItem
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageListSectionItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type TemplateUpdateParamsDefinitionStlMessageLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateUpdateParamsDefinitionStlMessageLocationLatitudeUnion `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateUpdateParamsDefinitionStlMessageLocationLongitudeUnion `json:"longitude,omitzero" api:"required"`
	// Aliases: Venue address. Group: Location and contact. Usage: Map it to the
	// place's address (a Telegram venue's address). Describe where the place is; drop
	// it where a channel shows the pin only.
	Address param.Opt[string] `json:"address,omitzero"`
	// Aliases: Place name, Venue title. Group: Location and contact. Usage: Map it to
	// the place's name (a Telegram venue's title). Name the place; drop it where a
	// channel shows the pin only.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageLocation) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageLocation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateUpdateParamsDefinitionStlMessageLocationLatitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateUpdateParamsDefinitionStlMessageLocationLatitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateUpdateParamsDefinitionStlMessageLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TemplateUpdateParamsDefinitionStlMessageLocationLongitudeUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateUpdateParamsDefinitionStlMessageLocationLongitudeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *TemplateUpdateParamsDefinitionStlMessageLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Type, URL are required.
type TemplateUpdateParamsDefinitionStlMessageMedia struct {
	// Aliases: Picture, Photos (image); File (document); GIF (animation); Voice note
	// (voice). Group: Media attachments. Usage: Read it to pick the channel's media
	// kind. Show the file the right way; where a channel lacks the kind, fall back
	// (voice and videoNote to audio and video, livePhoto to image, animation to video)
	// or drop the item.
	//
	// Any of "image", "video", "audio", "document", "animation", "sticker", "voice",
	// "videoNote", "livePhoto".
	Type string `json:"type,omitzero" api:"required"`
	// Aliases: Media URL. Group: Media attachments. Usage: Read it to fetch or upload
	// the file for the channel. Point to the file; never remove it. May be a variable
	// alone ({{name}}) or contain variables, filled per send, so an approved template
	// can send a different file each time.
	URL any `json:"url,omitzero" api:"required"`
	// Aliases: Thumbnail. Group: Media attachments. Usage: Map it to the RCS thumbnail
	// or the Viber video thumbnail. Show a preview while the file loads; drop it where
	// a channel makes its own.
	Thumbnail param.Opt[string] `json:"thumbnail,omitzero" format:"uri"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageMedia) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageMedia
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageMedia](
		"type", "image", "video", "audio", "document", "animation", "sticker", "voice", "videoNote", "livePhoto",
	)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type TemplateUpdateParamsDefinitionStlMessageOffer struct {
	// Aliases: Countdown timer. Group: Commerce and offers. Usage: Map it to the
	// offer's countdown timer (WhatsApp's has_expiration). Show the time left; false
	// shows no expiry, and an offer without a countdown may leave out expiry.
	Countdown param.Opt[bool] `json:"countdown,omitzero"`
	// Aliases: Expiry date. Group: Commerce and offers. Usage: Map it to the offer's
	// expiry date. Say when the offer ends. May be a variable ({{name}}) filled with
	// an ISO 8601 date-time per send. Required unless countdown is false.
	Expiry any `json:"expiry,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageOffer) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageOffer
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type TemplateUpdateParamsDefinitionStlMessageTemplate struct {
	// Aliases: Template name. Group: Approved templates and free-form messages. Usage:
	// Map it to the template name when submitting for approval. Not used on free-form
	// channels; drop it there.
	Name param.Opt[string] `json:"name,omitzero"`
	// Aliases: Template category. Group: Approved templates and free-form messages.
	// Usage: Map it to the template category for review, and check category-only
	// features against it (a carousel is marketing only; a location header is utility
	// and marketing only). Drop it on free-form channels.
	//
	// Any of "marketing", "utility", "authentication".
	Category string `json:"category,omitzero"`
	// Aliases: Variables. Group: Approved templates and free-form messages. Usage:
	// Read it to find each {{name}} in the text and its example value; send the
	// examples for template review and fill the real values at send time. Keep it on
	// every channel that sends personalized text.
	Variables map[string]TemplateUpdateParamsDefinitionStlMessageTemplateVariable `json:"variables,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageTemplate) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageTemplate
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TemplateUpdateParamsDefinitionStlMessageTemplate](
		"category", "marketing", "utility", "authentication",
	)
}

// The property Example is required.
type TemplateUpdateParamsDefinitionStlMessageTemplateVariable struct {
	// Aliases: Sample value. Group: Approved templates and free-form messages. Usage:
	// Send it as the variable's sample for template review, and show it in previews.
	// Not needed on free-form channels.
	Example string `json:"example" api:"required"`
	// Aliases: Fallback value, Saved value. Group: Approved templates and free-form
	// messages. Usage: Fill the variable with it when a send gives no value, so the
	// variable is optional; a send that gives one overrides it. Leave it out to make
	// every send give a value.
	Default param.Opt[string] `json:"default,omitzero"`
	// Aliases: Format, Validation, Regex. Group: Approved templates and free-form
	// messages. Usage: Refuse a send whose value for the variable does not match this
	// regular expression, which is not anchored: write ^ and $ to match the whole
	// value. The example and the default must match it. Only for a variable standing
	// for text; a file's address, a coordinate or a date-time has its own format.
	Pattern param.Opt[string] `json:"pattern,omitzero"`
	paramObj
}

func (r TemplateUpdateParamsDefinitionStlMessageTemplateVariable) MarshalJSON() (data []byte, err error) {
	type shadow TemplateUpdateParamsDefinitionStlMessageTemplateVariable
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateUpdateParamsDefinitionStlMessageTemplateVariable) UnmarshalJSON(data []byte) error {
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
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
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
