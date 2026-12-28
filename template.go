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
// left without `name` or `language` (or with `language` set to `AUTO`) gets them
// from its text, and one left without `category` gets one too; its optional
// `channel_definitions` gives channels STL documents of their own (for example
// `sms`), and `submit_for_review` submits it. It answers `content_format: content`
// with the STL under `pending` until a version is approved. An STL template's
// `language` can be changed with `PUT /v3/templates/{id}`; WhatsApp takes it with
// the next version submitted. An STL document that is not valid answers 400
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

// Retrieves a specific template by its ID. `status` and `definition` describe what
// the template sends now; for a template written as content (STL,
// `content_format: content`), `definition` is the STL document, null until a
// version is approved. `versions` lists the latest version and each older one a
// channel still needs, newest first, with its content and its review on each
// channel: `live` says which version a channel sends. An edit not submitted yet is
// listed as `DRAFT`. The `version` query parameter returns that version alone in
// `versions` (404 when the template has no such version, 400 for a number below
// 1). A legacy template keeps no earlier versions and lists the current one as
// version 1. Example:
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
// readiness keeps the draft just saved (and `name`, `category` and `language`). An
// STL template's `language` can change at any time. WhatsApp takes it with the
// next submit, also when the content is unchanged, and keeps sending the approved
// version in its own language until WhatsApp approves the new one. An STL
// `definition` or `channel_definitions` on a legacy template answers 400
// VALIDATION_001, and a legacy `definition` on an STL template answers 409
// CONFLICT_026.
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
// Supports filtering by status, category, and search term. Each template's
// `channel_statuses` says where it stands on each channel it was submitted for;
// `definition` is what the template sends now, null for a template written as
// content (STL) until a version is approved. `GET /v3/templates/{id}` has its
// versions and their content.
func (r *TemplateService) List(ctx context.Context, params TemplateListParams, opts ...option.RequestOption) (res *pagination.TemplatesPage[TemplatesListTemplate], err error) {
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
// Supports filtering by status, category, and search term. Each template's
// `channel_statuses` says where it stands on each channel it was submitted for;
// `definition` is what the template sends now, null for a template written as
// content (STL) until a version is approved. `GET /v3/templates/{id}` has its
// versions and their content.
func (r *TemplateService) ListAutoPaging(ctx context.Context, params TemplateListParams, opts ...option.RequestOption) *pagination.TemplatesPageAutoPager[TemplatesListTemplate] {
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
	// What the template sends, in the shape a create or an update takes, so a caller
	// can read what the template says before it sends it. For a template written as
	// content (STL), the document of the newest version some channel sends, null while
	// none does. versions on GET /v3/templates/{id} has each version's, and says which
	// one a channel sends.
	Definition TemplateDefinitionUnion `json:"definition" api:"nullable"`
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
	// Template status: DRAFT, PENDING, APPROVED, REJECTED, PAUSED, DISABLED or
	// REVOKED. A template created with submit_for_review: false starts as DRAFT and
	// stays there until it is submitted.
	//
	// Describes what the template sends, as do channels and variables: while an edit
	// of an approved template is in review, or after it was rejected, the template
	// stays APPROVED and keeps sending its approved content, and GET
	// /v3/templates/{id} lists the edit in versions.
	Status string `json:"status"`
	// When the template was last updated
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Template variables for personalization
	Variables []string `json:"variables" api:"nullable"`
	// The template's versions, newest first, with the content of each and its review
	// on each channel: the latest version, each older one a channel still needs (it
	// sends it, or its newest review is there) with only those channels, and the draft
	// when it was not submitted or was edited since. GET /v3/templates/{id}?version=
	// lists that version alone. A legacy template keeps no earlier versions, so it
	// lists one, number 1: the template as it is now.
	Versions []TemplateVersion `json:"versions"`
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
		ContentFormat       respjson.Field
		CreatedAt           respjson.Field
		Definition          respjson.Field
		IsPublished         respjson.Field
		Language            respjson.Field
		Name                respjson.Field
		Slug                respjson.Field
		Status              respjson.Field
		UpdatedAt           respjson.Field
		Variables           respjson.Field
		Versions            respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Template) RawJSON() string { return r.JSON.raw }
func (r *Template) UnmarshalJSON(data []byte) error {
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

// One version of a template.
type TemplateVersion struct {
	// For a template written as content (STL): the content of the channels that have
	// their own, by channel. A channel not listed uses definition. Omitted when there
	// is none.
	ChannelDefinitions map[string]TemplateVersionChannelDefinitionUnion `json:"channel_definitions" api:"nullable"`
	// The review on each channel, in canonical order: sms, whatsapp, rcs, mms. A
	// channel whose content did not change is not reviewed again and stays on its
	// older version, which is listed too.
	Channels []TemplateVersionChannel `json:"channels"`
	// The version's content
	Definition TemplateVersionDefinitionUnion `json:"definition" api:"nullable"`
	// DRAFT for an edit not submitted yet, PENDING while it is in review, APPROVED
	// once at least one channel approved it, REJECTED when no channel approved it or
	// is reviewing it, or SUPERSEDED when a newer version replaced it before it was
	// decided. A legacy template's is the template's own status.
	Status string `json:"status"`
	// When it was submitted for review. Null for a draft, and for a legacy template,
	// which does not record it.
	SubmittedAt time.Time `json:"submitted_at" api:"nullable" format:"date-time"`
	// 1 for the first version, counting up
	Version int64 `json:"version"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChannelDefinitions respjson.Field
		Channels           respjson.Field
		Definition         respjson.Field
		Status             respjson.Field
		SubmittedAt        respjson.Field
		Version            respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateVersion) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionUnion contains all possible properties and
// values from [TemplateDefinition], [TemplateVersionChannelDefinitionStlMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplateVersionChannelDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplateVersionChannelDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton],
	// [[]TemplateVersionChannelDefinitionStlMessageButton]
	Buttons TemplateVersionChannelDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplateVersionChannelDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplateVersionChannelDefinitionUnionHeader `json:"header"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	StlVersion string `json:"stlVersion"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Auth TemplateVersionChannelDefinitionStlMessageAuth `json:"auth"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Card TemplateVersionChannelDefinitionStlMessageCard `json:"card"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Carousel TemplateVersionChannelDefinitionStlMessageCarousel `json:"carousel"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Contact TemplateVersionChannelDefinitionStlMessageContact `json:"contact"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Format string `json:"format"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Link TemplateVersionChannelDefinitionStlMessageLink `json:"link"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	List TemplateVersionChannelDefinitionStlMessageList `json:"list"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Location TemplateVersionChannelDefinitionStlMessageLocation `json:"location"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Media []TemplateVersionChannelDefinitionStlMessageMedia `json:"media"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Offer TemplateVersionChannelDefinitionStlMessageOffer `json:"offer"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Subject string `json:"subject"`
	// This field is from variant [TemplateVersionChannelDefinitionStlMessage].
	Template TemplateVersionChannelDefinitionStlMessageTemplate `json:"template"`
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

func (u TemplateVersionChannelDefinitionUnion) AsTemplateDefinition() (v TemplateDefinition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionChannelDefinitionUnion) AsStlMessage() (v TemplateVersionChannelDefinitionStlMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionChannelDefinitionUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateVersionChannelDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionUnionBody is an implicit subunion of
// [TemplateVersionChannelDefinitionUnion].
// TemplateVersionChannelDefinitionUnionBody provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateVersionChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateVersionChannelDefinitionUnionBody struct {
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

func (r *TemplateVersionChannelDefinitionUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionUnionButtons is an implicit subunion of
// [TemplateVersionChannelDefinitionUnion].
// TemplateVersionChannelDefinitionUnionButtons provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateVersionChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfTemplateButtonArray
// OfTemplateVersionChannelDefinitionStlMessageButtons]
type TemplateVersionChannelDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a
	// [[]TemplateVersionChannelDefinitionStlMessageButton] instead of an object.
	OfTemplateVersionChannelDefinitionStlMessageButtons []TemplateVersionChannelDefinitionStlMessageButton `json:",inline"`
	JSON                                                struct {
		OfTemplateButtonArray                               respjson.Field
		OfTemplateVersionChannelDefinitionStlMessageButtons respjson.Field
		raw                                                 string
	} `json:"-"`
}

func (r *TemplateVersionChannelDefinitionUnionButtons) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionUnionFooter is an implicit subunion of
// [TemplateVersionChannelDefinitionUnion].
// TemplateVersionChannelDefinitionUnionFooter provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateVersionChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateVersionChannelDefinitionUnionFooter struct {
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

func (r *TemplateVersionChannelDefinitionUnionFooter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionUnionHeader is an implicit subunion of
// [TemplateVersionChannelDefinitionUnion].
// TemplateVersionChannelDefinitionUnionHeader provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateVersionChannelDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateVersionChannelDefinitionUnionHeader struct {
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

func (r *TemplateVersionChannelDefinitionUnionHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
type TemplateVersionChannelDefinitionStlMessage struct {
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
	Auth TemplateVersionChannelDefinitionStlMessageAuth `json:"auth"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []TemplateVersionChannelDefinitionStlMessageButton `json:"buttons"`
	Card    TemplateVersionChannelDefinitionStlMessageCard     `json:"card"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel TemplateVersionChannelDefinitionStlMessageCarousel `json:"carousel"`
	Contact  TemplateVersionChannelDefinitionStlMessageContact  `json:"contact"`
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
	Link TemplateVersionChannelDefinitionStlMessageLink `json:"link"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     TemplateVersionChannelDefinitionStlMessageList     `json:"list"`
	Location TemplateVersionChannelDefinitionStlMessageLocation `json:"location"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []TemplateVersionChannelDefinitionStlMessageMedia `json:"media"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer TemplateVersionChannelDefinitionStlMessageOffer `json:"offer"`
	// Aliases: Subject, MMS subject. Group: Header. Usage: Map it to the MMS subject
	// line. Show a short line above the message where the channel has a subject;
	// channels without one ignore it, so never fold it into the body.
	Subject string `json:"subject"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template TemplateVersionChannelDefinitionStlMessageTemplate `json:"template"`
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
func (r TemplateVersionChannelDefinitionStlMessage) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
type TemplateVersionChannelDefinitionStlMessageAuth struct {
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
	Apps []TemplateVersionChannelDefinitionStlMessageAuthApp `json:"apps"`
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
func (r TemplateVersionChannelDefinitionStlMessageAuth) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageAuthApp struct {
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
func (r TemplateVersionChannelDefinitionStlMessageAuthApp) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageAuthApp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageButton struct {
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
	Event TemplateVersionChannelDefinitionStlMessageButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                   `json:"flowId"`
	Location TemplateVersionChannelDefinitionStlMessageButtonLocation `json:"location"`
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
func (r TemplateVersionChannelDefinitionStlMessageButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateVersionChannelDefinitionStlMessageButtonEvent struct {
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
func (r TemplateVersionChannelDefinitionStlMessageButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateVersionChannelDefinitionStlMessageButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateVersionChannelDefinitionStlMessageButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplateVersionChannelDefinitionStlMessageButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionStlMessageButtonLocationLatitudeUnion contains
// all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionChannelDefinitionStlMessageButtonLocationLatitudeUnion struct {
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

func (u TemplateVersionChannelDefinitionStlMessageButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionChannelDefinitionStlMessageButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionChannelDefinitionStlMessageButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionChannelDefinitionStlMessageButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionStlMessageButtonLocationLongitudeUnion contains
// all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionChannelDefinitionStlMessageButtonLocationLongitudeUnion struct {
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

func (u TemplateVersionChannelDefinitionStlMessageButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionChannelDefinitionStlMessageButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionChannelDefinitionStlMessageButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionChannelDefinitionStlMessageButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateVersionChannelDefinitionStlMessageCardButton `json:"buttons"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout TemplateVersionChannelDefinitionStlMessageCardLayout `json:"layout"`
	Media  TemplateVersionChannelDefinitionStlMessageCardMedia  `json:"media"`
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
func (r TemplateVersionChannelDefinitionStlMessageCard) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageCardButton struct {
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
	Event TemplateVersionChannelDefinitionStlMessageCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                       `json:"flowId"`
	Location TemplateVersionChannelDefinitionStlMessageCardButtonLocation `json:"location"`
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
func (r TemplateVersionChannelDefinitionStlMessageCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateVersionChannelDefinitionStlMessageCardButtonEvent struct {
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
func (r TemplateVersionChannelDefinitionStlMessageCardButtonEvent) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateVersionChannelDefinitionStlMessageCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateVersionChannelDefinitionStlMessageCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateVersionChannelDefinitionStlMessageCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplateVersionChannelDefinitionStlMessageCardButtonLocation) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateVersionChannelDefinitionStlMessageCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionStlMessageCardButtonLocationLatitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionChannelDefinitionStlMessageCardButtonLocationLatitudeUnion struct {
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

func (u TemplateVersionChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionChannelDefinitionStlMessageCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionStlMessageCardButtonLocationLongitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionChannelDefinitionStlMessageCardButtonLocationLongitudeUnion struct {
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

func (u TemplateVersionChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionChannelDefinitionStlMessageCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type TemplateVersionChannelDefinitionStlMessageCardLayout struct {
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
func (r TemplateVersionChannelDefinitionStlMessageCardLayout) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageCardLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageCardMedia struct {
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
func (r TemplateVersionChannelDefinitionStlMessageCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
// carousel or a Telegram media group or slideshow. Show several cards to swipe
// through; where a channel has no carousel, a good candidate to cut to its first
// card or to turn into a list.
type TemplateVersionChannelDefinitionStlMessageCarousel struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []TemplateVersionChannelDefinitionStlMessageCarouselCard `json:"cards" api:"required"`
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
func (r TemplateVersionChannelDefinitionStlMessageCarousel) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageCarousel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageCarouselCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateVersionChannelDefinitionStlMessageCarouselCardButton `json:"buttons"`
	Media   TemplateVersionChannelDefinitionStlMessageCarouselCardMedia    `json:"media"`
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
func (r TemplateVersionChannelDefinitionStlMessageCarouselCard) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageCarouselCardButton struct {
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
	Event TemplateVersionChannelDefinitionStlMessageCarouselCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                               `json:"flowId"`
	Location TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocation `json:"location"`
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
func (r TemplateVersionChannelDefinitionStlMessageCarouselCardButton) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateVersionChannelDefinitionStlMessageCarouselCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateVersionChannelDefinitionStlMessageCarouselCardButtonEvent struct {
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
func (r TemplateVersionChannelDefinitionStlMessageCarouselCardButtonEvent) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateVersionChannelDefinitionStlMessageCarouselCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocation) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion struct {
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

func (u TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion struct {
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

func (u TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionChannelDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageCarouselCardMedia struct {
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
func (r TemplateVersionChannelDefinitionStlMessageCarouselCardMedia) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateVersionChannelDefinitionStlMessageCarouselCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageContact struct {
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
func (r TemplateVersionChannelDefinitionStlMessageContact) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
type TemplateVersionChannelDefinitionStlMessageLink struct {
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
func (r TemplateVersionChannelDefinitionStlMessageLink) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
type TemplateVersionChannelDefinitionStlMessageList struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []TemplateVersionChannelDefinitionStlMessageListSection `json:"sections" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sections    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateVersionChannelDefinitionStlMessageList) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageListSection struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []TemplateVersionChannelDefinitionStlMessageListSectionItem `json:"items" api:"required"`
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
func (r TemplateVersionChannelDefinitionStlMessageListSection) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageListSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageListSectionItem struct {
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
func (r TemplateVersionChannelDefinitionStlMessageListSectionItem) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateVersionChannelDefinitionStlMessageListSectionItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateVersionChannelDefinitionStlMessageLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateVersionChannelDefinitionStlMessageLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplateVersionChannelDefinitionStlMessageLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionStlMessageLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionChannelDefinitionStlMessageLocationLatitudeUnion struct {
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

func (u TemplateVersionChannelDefinitionStlMessageLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionChannelDefinitionStlMessageLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionChannelDefinitionStlMessageLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionChannelDefinitionStlMessageLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionChannelDefinitionStlMessageLocationLongitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionChannelDefinitionStlMessageLocationLongitudeUnion struct {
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

func (u TemplateVersionChannelDefinitionStlMessageLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionChannelDefinitionStlMessageLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionChannelDefinitionStlMessageLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionChannelDefinitionStlMessageLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageMedia struct {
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
func (r TemplateVersionChannelDefinitionStlMessageMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type TemplateVersionChannelDefinitionStlMessageOffer struct {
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
func (r TemplateVersionChannelDefinitionStlMessageOffer) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type TemplateVersionChannelDefinitionStlMessageTemplate struct {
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
	Variables map[string]TemplateVersionChannelDefinitionStlMessageTemplateVariable `json:"variables"`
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
func (r TemplateVersionChannelDefinitionStlMessageTemplate) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannelDefinitionStlMessageTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionChannelDefinitionStlMessageTemplateVariable struct {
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
func (r TemplateVersionChannelDefinitionStlMessageTemplateVariable) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateVersionChannelDefinitionStlMessageTemplateVariable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The review of one version of a template on one channel.
type TemplateVersionChannel struct {
	// The channel: sms, whatsapp, rcs or mms
	Channel string `json:"channel"`
	// Whether this is the version the channel sends, when it sends: approved there and
	// not stopped by Meta. Whether the account can send on the channel (an active
	// sender) is not part of it
	Live bool `json:"live"`
	// Why the channel is not approved, when a reason was given
	Reason string `json:"reason" api:"nullable"`
	// PENDING, APPROVED, REJECTED, REVOKED when an approval was withdrawn, SUPERSEDED
	// when a newer version replaced it before a decision, or the state WhatsApp
	// reports for the template (PAUSED, DISABLED, DELETED and the like)
	Status string `json:"status"`
	// When the channel was decided, or submitted while it is in review
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channel     respjson.Field
		Live        respjson.Field
		Reason      respjson.Field
		Status      respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateVersionChannel) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionChannel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionUnion contains all possible properties and values from
// [TemplateDefinition], [TemplateVersionDefinitionStlMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplateVersionDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplateVersionDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton],
	// [[]TemplateVersionDefinitionStlMessageButton]
	Buttons TemplateVersionDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplateVersionDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplateVersionDefinitionUnionHeader `json:"header"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	StlVersion string `json:"stlVersion"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Auth TemplateVersionDefinitionStlMessageAuth `json:"auth"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Card TemplateVersionDefinitionStlMessageCard `json:"card"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Carousel TemplateVersionDefinitionStlMessageCarousel `json:"carousel"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Contact TemplateVersionDefinitionStlMessageContact `json:"contact"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Format string `json:"format"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Link TemplateVersionDefinitionStlMessageLink `json:"link"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	List TemplateVersionDefinitionStlMessageList `json:"list"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Location TemplateVersionDefinitionStlMessageLocation `json:"location"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Media []TemplateVersionDefinitionStlMessageMedia `json:"media"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Offer TemplateVersionDefinitionStlMessageOffer `json:"offer"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Subject string `json:"subject"`
	// This field is from variant [TemplateVersionDefinitionStlMessage].
	Template TemplateVersionDefinitionStlMessageTemplate `json:"template"`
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

func (u TemplateVersionDefinitionUnion) AsTemplateDefinition() (v TemplateDefinition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionDefinitionUnion) AsStlMessage() (v TemplateVersionDefinitionStlMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionDefinitionUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateVersionDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionUnionBody is an implicit subunion of
// [TemplateVersionDefinitionUnion]. TemplateVersionDefinitionUnionBody provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateVersionDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateVersionDefinitionUnionBody struct {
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

func (r *TemplateVersionDefinitionUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionUnionButtons is an implicit subunion of
// [TemplateVersionDefinitionUnion]. TemplateVersionDefinitionUnionButtons provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateVersionDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfTemplateButtonArray
// OfTemplateVersionDefinitionStlMessageButtons]
type TemplateVersionDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a
	// [[]TemplateVersionDefinitionStlMessageButton] instead of an object.
	OfTemplateVersionDefinitionStlMessageButtons []TemplateVersionDefinitionStlMessageButton `json:",inline"`
	JSON                                         struct {
		OfTemplateButtonArray                        respjson.Field
		OfTemplateVersionDefinitionStlMessageButtons respjson.Field
		raw                                          string
	} `json:"-"`
}

func (r *TemplateVersionDefinitionUnionButtons) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionUnionFooter is an implicit subunion of
// [TemplateVersionDefinitionUnion]. TemplateVersionDefinitionUnionFooter provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateVersionDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateVersionDefinitionUnionFooter struct {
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

func (r *TemplateVersionDefinitionUnionFooter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionUnionHeader is an implicit subunion of
// [TemplateVersionDefinitionUnion]. TemplateVersionDefinitionUnionHeader provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateVersionDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateVersionDefinitionUnionHeader struct {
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

func (r *TemplateVersionDefinitionUnionHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
type TemplateVersionDefinitionStlMessage struct {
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
	Auth TemplateVersionDefinitionStlMessageAuth `json:"auth"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []TemplateVersionDefinitionStlMessageButton `json:"buttons"`
	Card    TemplateVersionDefinitionStlMessageCard     `json:"card"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel TemplateVersionDefinitionStlMessageCarousel `json:"carousel"`
	Contact  TemplateVersionDefinitionStlMessageContact  `json:"contact"`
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
	Link TemplateVersionDefinitionStlMessageLink `json:"link"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     TemplateVersionDefinitionStlMessageList     `json:"list"`
	Location TemplateVersionDefinitionStlMessageLocation `json:"location"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []TemplateVersionDefinitionStlMessageMedia `json:"media"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer TemplateVersionDefinitionStlMessageOffer `json:"offer"`
	// Aliases: Subject, MMS subject. Group: Header. Usage: Map it to the MMS subject
	// line. Show a short line above the message where the channel has a subject;
	// channels without one ignore it, so never fold it into the body.
	Subject string `json:"subject"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template TemplateVersionDefinitionStlMessageTemplate `json:"template"`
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
func (r TemplateVersionDefinitionStlMessage) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
type TemplateVersionDefinitionStlMessageAuth struct {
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
	Apps []TemplateVersionDefinitionStlMessageAuthApp `json:"apps"`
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
func (r TemplateVersionDefinitionStlMessageAuth) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageAuthApp struct {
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
func (r TemplateVersionDefinitionStlMessageAuthApp) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageAuthApp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageButton struct {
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
	Event TemplateVersionDefinitionStlMessageButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                            `json:"flowId"`
	Location TemplateVersionDefinitionStlMessageButtonLocation `json:"location"`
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
func (r TemplateVersionDefinitionStlMessageButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateVersionDefinitionStlMessageButtonEvent struct {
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
func (r TemplateVersionDefinitionStlMessageButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateVersionDefinitionStlMessageButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateVersionDefinitionStlMessageButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplateVersionDefinitionStlMessageButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionStlMessageButtonLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionDefinitionStlMessageButtonLocationLatitudeUnion struct {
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

func (u TemplateVersionDefinitionStlMessageButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionDefinitionStlMessageButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionDefinitionStlMessageButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionDefinitionStlMessageButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionStlMessageButtonLocationLongitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionDefinitionStlMessageButtonLocationLongitudeUnion struct {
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

func (u TemplateVersionDefinitionStlMessageButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionDefinitionStlMessageButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionDefinitionStlMessageButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionDefinitionStlMessageButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateVersionDefinitionStlMessageCardButton `json:"buttons"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout TemplateVersionDefinitionStlMessageCardLayout `json:"layout"`
	Media  TemplateVersionDefinitionStlMessageCardMedia  `json:"media"`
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
func (r TemplateVersionDefinitionStlMessageCard) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageCardButton struct {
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
	Event TemplateVersionDefinitionStlMessageCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                `json:"flowId"`
	Location TemplateVersionDefinitionStlMessageCardButtonLocation `json:"location"`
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
func (r TemplateVersionDefinitionStlMessageCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateVersionDefinitionStlMessageCardButtonEvent struct {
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
func (r TemplateVersionDefinitionStlMessageCardButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateVersionDefinitionStlMessageCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateVersionDefinitionStlMessageCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplateVersionDefinitionStlMessageCardButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionStlMessageCardButtonLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionDefinitionStlMessageCardButtonLocationLatitudeUnion struct {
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

func (u TemplateVersionDefinitionStlMessageCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionDefinitionStlMessageCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionDefinitionStlMessageCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionDefinitionStlMessageCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionStlMessageCardButtonLocationLongitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionDefinitionStlMessageCardButtonLocationLongitudeUnion struct {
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

func (u TemplateVersionDefinitionStlMessageCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionDefinitionStlMessageCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionDefinitionStlMessageCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionDefinitionStlMessageCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type TemplateVersionDefinitionStlMessageCardLayout struct {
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
func (r TemplateVersionDefinitionStlMessageCardLayout) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageCardLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageCardMedia struct {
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
func (r TemplateVersionDefinitionStlMessageCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
// carousel or a Telegram media group or slideshow. Show several cards to swipe
// through; where a channel has no carousel, a good candidate to cut to its first
// card or to turn into a list.
type TemplateVersionDefinitionStlMessageCarousel struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []TemplateVersionDefinitionStlMessageCarouselCard `json:"cards" api:"required"`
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
func (r TemplateVersionDefinitionStlMessageCarousel) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageCarousel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageCarouselCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplateVersionDefinitionStlMessageCarouselCardButton `json:"buttons"`
	Media   TemplateVersionDefinitionStlMessageCarouselCardMedia    `json:"media"`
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
func (r TemplateVersionDefinitionStlMessageCarouselCard) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageCarouselCardButton struct {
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
	Event TemplateVersionDefinitionStlMessageCarouselCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                        `json:"flowId"`
	Location TemplateVersionDefinitionStlMessageCarouselCardButtonLocation `json:"location"`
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
func (r TemplateVersionDefinitionStlMessageCarouselCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageCarouselCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplateVersionDefinitionStlMessageCarouselCardButtonEvent struct {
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
func (r TemplateVersionDefinitionStlMessageCarouselCardButtonEvent) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateVersionDefinitionStlMessageCarouselCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageCarouselCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplateVersionDefinitionStlMessageCarouselCardButtonLocation) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplateVersionDefinitionStlMessageCarouselCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion struct {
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

func (u TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion struct {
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

func (u TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageCarouselCardMedia struct {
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
func (r TemplateVersionDefinitionStlMessageCarouselCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageCarouselCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageContact struct {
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
func (r TemplateVersionDefinitionStlMessageContact) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
type TemplateVersionDefinitionStlMessageLink struct {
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
func (r TemplateVersionDefinitionStlMessageLink) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
type TemplateVersionDefinitionStlMessageList struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []TemplateVersionDefinitionStlMessageListSection `json:"sections" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sections    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplateVersionDefinitionStlMessageList) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageListSection struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []TemplateVersionDefinitionStlMessageListSectionItem `json:"items" api:"required"`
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
func (r TemplateVersionDefinitionStlMessageListSection) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageListSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageListSectionItem struct {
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
func (r TemplateVersionDefinitionStlMessageListSectionItem) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageListSectionItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplateVersionDefinitionStlMessageLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplateVersionDefinitionStlMessageLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplateVersionDefinitionStlMessageLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionStlMessageLocationLatitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionDefinitionStlMessageLocationLatitudeUnion struct {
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

func (u TemplateVersionDefinitionStlMessageLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionDefinitionStlMessageLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionDefinitionStlMessageLocationLatitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateVersionDefinitionStlMessageLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateVersionDefinitionStlMessageLocationLongitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplateVersionDefinitionStlMessageLocationLongitudeUnion struct {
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

func (u TemplateVersionDefinitionStlMessageLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateVersionDefinitionStlMessageLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateVersionDefinitionStlMessageLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplateVersionDefinitionStlMessageLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageMedia struct {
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
func (r TemplateVersionDefinitionStlMessageMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type TemplateVersionDefinitionStlMessageOffer struct {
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
func (r TemplateVersionDefinitionStlMessageOffer) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type TemplateVersionDefinitionStlMessageTemplate struct {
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
	Variables map[string]TemplateVersionDefinitionStlMessageTemplateVariable `json:"variables"`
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
func (r TemplateVersionDefinitionStlMessageTemplate) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplateVersionDefinitionStlMessageTemplateVariable struct {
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
func (r TemplateVersionDefinitionStlMessageTemplateVariable) RawJSON() string { return r.JSON.raw }
func (r *TemplateVersionDefinitionStlMessageTemplateVariable) UnmarshalJSON(data []byte) error {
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

// SDK-style template reference: resolve by id, by slug or by name (exactly one),
// with optional parameters.
type TemplateRefParam struct {
	// Template ID (mutually exclusive with slug and name)
	ID param.Opt[string] `json:"id,omitzero" format:"uuid"`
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

func (r TemplateRefParam) MarshalJSON() (data []byte, err error) {
	type shadow TemplateRefParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TemplateRefParam) UnmarshalJSON(data []byte) error {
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
	Templates []TemplatesListTemplate `json:"templates"`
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

// A template as GET /v3/templates lists it: where it stands on each channel,
// without its versions.
type TemplatesListTemplate struct {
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
	// Where the template stands on each channel it was submitted for, in canonical
	// order (sms, whatsapp, rcs, mms). A channel sends the template only while its
	// entry is APPROVED, whatever status says of the template as a whole. Empty for a
	// template that was never submitted. GET /v3/templates/{id} has it per version, in
	// versions.
	ChannelStatuses []TemplatesListTemplateChannelStatus `json:"channel_statuses"`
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
	// What the template sends, in the shape a create or an update takes, so a caller
	// can read what the template says before it sends it. For a template written as
	// content (STL), the document of the newest version some channel sends, null while
	// none does. versions on GET /v3/templates/{id} has each version's, and says which
	// one a channel sends.
	Definition TemplatesListTemplateDefinitionUnion `json:"definition" api:"nullable"`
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
	// Template status: DRAFT, PENDING, APPROVED, REJECTED, PAUSED, DISABLED or
	// REVOKED. A template created with submit_for_review: false starts as DRAFT and
	// stays there until it is submitted.
	//
	// Describes what the template sends, as do channels and variables: while an edit
	// of an approved template is in review, or after it was rejected, the template
	// stays APPROVED and keeps sending its approved content, and GET
	// /v3/templates/{id} lists the edit in versions.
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
		ChannelStatuses     respjson.Field
		Channels            respjson.Field
		ContentFormat       respjson.Field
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
func (r TemplatesListTemplate) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where a template stands on one channel.
type TemplatesListTemplateChannelStatus struct {
	// The channel: sms, whatsapp, rcs or mms
	Channel string `json:"channel"`
	// Why the channel is not approved, when a reason was given
	Reason string `json:"reason" api:"nullable"`
	// APPROVED while the channel sends the template. Otherwise where its review
	// stands: PENDING while it is in review, REJECTED once it was rejected, REVOKED
	// when an approval was withdrawn, or the state WhatsApp reports for the template
	// (PAUSED, DISABLED, DELETED and the like).
	Status string `json:"status"`
	// When the channel's status was last decided
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channel     respjson.Field
		Reason      respjson.Field
		Status      respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatesListTemplateChannelStatus) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateChannelStatus) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionUnion contains all possible properties and values
// from [TemplateDefinition], [TemplatesListTemplateDefinitionStlMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplatesListTemplateDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplatesListTemplateDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton],
	// [[]TemplatesListTemplateDefinitionStlMessageButton]
	Buttons TemplatesListTemplateDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplatesListTemplateDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplatesListTemplateDefinitionUnionHeader `json:"header"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	StlVersion string `json:"stlVersion"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Auth TemplatesListTemplateDefinitionStlMessageAuth `json:"auth"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Card TemplatesListTemplateDefinitionStlMessageCard `json:"card"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Carousel TemplatesListTemplateDefinitionStlMessageCarousel `json:"carousel"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Contact TemplatesListTemplateDefinitionStlMessageContact `json:"contact"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Format string `json:"format"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Link TemplatesListTemplateDefinitionStlMessageLink `json:"link"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	List TemplatesListTemplateDefinitionStlMessageList `json:"list"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Location TemplatesListTemplateDefinitionStlMessageLocation `json:"location"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Media []TemplatesListTemplateDefinitionStlMessageMedia `json:"media"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Offer TemplatesListTemplateDefinitionStlMessageOffer `json:"offer"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Subject string `json:"subject"`
	// This field is from variant [TemplatesListTemplateDefinitionStlMessage].
	Template TemplatesListTemplateDefinitionStlMessageTemplate `json:"template"`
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

func (u TemplatesListTemplateDefinitionUnion) AsTemplateDefinition() (v TemplateDefinition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatesListTemplateDefinitionUnion) AsStlMessage() (v TemplatesListTemplateDefinitionStlMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatesListTemplateDefinitionUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplatesListTemplateDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionUnionBody is an implicit subunion of
// [TemplatesListTemplateDefinitionUnion]. TemplatesListTemplateDefinitionUnionBody
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatesListTemplateDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplatesListTemplateDefinitionUnionBody struct {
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

func (r *TemplatesListTemplateDefinitionUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionUnionButtons is an implicit subunion of
// [TemplatesListTemplateDefinitionUnion].
// TemplatesListTemplateDefinitionUnionButtons provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatesListTemplateDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfTemplateButtonArray
// OfTemplatesListTemplateDefinitionStlMessageButtons]
type TemplatesListTemplateDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a
	// [[]TemplatesListTemplateDefinitionStlMessageButton] instead of an object.
	OfTemplatesListTemplateDefinitionStlMessageButtons []TemplatesListTemplateDefinitionStlMessageButton `json:",inline"`
	JSON                                               struct {
		OfTemplateButtonArray                              respjson.Field
		OfTemplatesListTemplateDefinitionStlMessageButtons respjson.Field
		raw                                                string
	} `json:"-"`
}

func (r *TemplatesListTemplateDefinitionUnionButtons) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionUnionFooter is an implicit subunion of
// [TemplatesListTemplateDefinitionUnion].
// TemplatesListTemplateDefinitionUnionFooter provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatesListTemplateDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplatesListTemplateDefinitionUnionFooter struct {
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

func (r *TemplatesListTemplateDefinitionUnionFooter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionUnionHeader is an implicit subunion of
// [TemplatesListTemplateDefinitionUnion].
// TemplatesListTemplateDefinitionUnionHeader provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplatesListTemplateDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplatesListTemplateDefinitionUnionHeader struct {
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

func (r *TemplatesListTemplateDefinitionUnionHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
type TemplatesListTemplateDefinitionStlMessage struct {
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
	Auth TemplatesListTemplateDefinitionStlMessageAuth `json:"auth"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []TemplatesListTemplateDefinitionStlMessageButton `json:"buttons"`
	Card    TemplatesListTemplateDefinitionStlMessageCard     `json:"card"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel TemplatesListTemplateDefinitionStlMessageCarousel `json:"carousel"`
	Contact  TemplatesListTemplateDefinitionStlMessageContact  `json:"contact"`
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
	Link TemplatesListTemplateDefinitionStlMessageLink `json:"link"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     TemplatesListTemplateDefinitionStlMessageList     `json:"list"`
	Location TemplatesListTemplateDefinitionStlMessageLocation `json:"location"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []TemplatesListTemplateDefinitionStlMessageMedia `json:"media"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer TemplatesListTemplateDefinitionStlMessageOffer `json:"offer"`
	// Aliases: Subject, MMS subject. Group: Header. Usage: Map it to the MMS subject
	// line. Show a short line above the message where the channel has a subject;
	// channels without one ignore it, so never fold it into the body.
	Subject string `json:"subject"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template TemplatesListTemplateDefinitionStlMessageTemplate `json:"template"`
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
func (r TemplatesListTemplateDefinitionStlMessage) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
type TemplatesListTemplateDefinitionStlMessageAuth struct {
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
	Apps []TemplatesListTemplateDefinitionStlMessageAuthApp `json:"apps"`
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
func (r TemplatesListTemplateDefinitionStlMessageAuth) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageAuthApp struct {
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
func (r TemplatesListTemplateDefinitionStlMessageAuthApp) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageAuthApp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageButton struct {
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
	Event TemplatesListTemplateDefinitionStlMessageButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                  `json:"flowId"`
	Location TemplatesListTemplateDefinitionStlMessageButtonLocation `json:"location"`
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
func (r TemplatesListTemplateDefinitionStlMessageButton) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplatesListTemplateDefinitionStlMessageButtonEvent struct {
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
func (r TemplatesListTemplateDefinitionStlMessageButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatesListTemplateDefinitionStlMessageButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatesListTemplateDefinitionStlMessageButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplatesListTemplateDefinitionStlMessageButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionStlMessageButtonLocationLatitudeUnion contains
// all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatesListTemplateDefinitionStlMessageButtonLocationLatitudeUnion struct {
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

func (u TemplatesListTemplateDefinitionStlMessageButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatesListTemplateDefinitionStlMessageButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatesListTemplateDefinitionStlMessageButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatesListTemplateDefinitionStlMessageButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionStlMessageButtonLocationLongitudeUnion contains
// all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatesListTemplateDefinitionStlMessageButtonLocationLongitudeUnion struct {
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

func (u TemplatesListTemplateDefinitionStlMessageButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatesListTemplateDefinitionStlMessageButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatesListTemplateDefinitionStlMessageButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatesListTemplateDefinitionStlMessageButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplatesListTemplateDefinitionStlMessageCardButton `json:"buttons"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout TemplatesListTemplateDefinitionStlMessageCardLayout `json:"layout"`
	Media  TemplatesListTemplateDefinitionStlMessageCardMedia  `json:"media"`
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
func (r TemplatesListTemplateDefinitionStlMessageCard) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageCardButton struct {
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
	Event TemplatesListTemplateDefinitionStlMessageCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                      `json:"flowId"`
	Location TemplatesListTemplateDefinitionStlMessageCardButtonLocation `json:"location"`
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
func (r TemplatesListTemplateDefinitionStlMessageCardButton) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplatesListTemplateDefinitionStlMessageCardButtonEvent struct {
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
func (r TemplatesListTemplateDefinitionStlMessageCardButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatesListTemplateDefinitionStlMessageCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatesListTemplateDefinitionStlMessageCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplatesListTemplateDefinitionStlMessageCardButtonLocation) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatesListTemplateDefinitionStlMessageCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionStlMessageCardButtonLocationLatitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatesListTemplateDefinitionStlMessageCardButtonLocationLatitudeUnion struct {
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

func (u TemplatesListTemplateDefinitionStlMessageCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatesListTemplateDefinitionStlMessageCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatesListTemplateDefinitionStlMessageCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatesListTemplateDefinitionStlMessageCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionStlMessageCardButtonLocationLongitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatesListTemplateDefinitionStlMessageCardButtonLocationLongitudeUnion struct {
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

func (u TemplatesListTemplateDefinitionStlMessageCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatesListTemplateDefinitionStlMessageCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatesListTemplateDefinitionStlMessageCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatesListTemplateDefinitionStlMessageCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type TemplatesListTemplateDefinitionStlMessageCardLayout struct {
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
func (r TemplatesListTemplateDefinitionStlMessageCardLayout) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageCardLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageCardMedia struct {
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
func (r TemplatesListTemplateDefinitionStlMessageCardMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
// carousel or a Telegram media group or slideshow. Show several cards to swipe
// through; where a channel has no carousel, a good candidate to cut to its first
// card or to turn into a list.
type TemplatesListTemplateDefinitionStlMessageCarousel struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []TemplatesListTemplateDefinitionStlMessageCarouselCard `json:"cards" api:"required"`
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
func (r TemplatesListTemplateDefinitionStlMessageCarousel) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageCarousel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageCarouselCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []TemplatesListTemplateDefinitionStlMessageCarouselCardButton `json:"buttons"`
	Media   TemplatesListTemplateDefinitionStlMessageCarouselCardMedia    `json:"media"`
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
func (r TemplatesListTemplateDefinitionStlMessageCarouselCard) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageCarouselCardButton struct {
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
	Event TemplatesListTemplateDefinitionStlMessageCarouselCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                                              `json:"flowId"`
	Location TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocation `json:"location"`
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
func (r TemplatesListTemplateDefinitionStlMessageCarouselCardButton) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatesListTemplateDefinitionStlMessageCarouselCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type TemplatesListTemplateDefinitionStlMessageCarouselCardButtonEvent struct {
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
func (r TemplatesListTemplateDefinitionStlMessageCarouselCardButtonEvent) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatesListTemplateDefinitionStlMessageCarouselCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocation) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion struct {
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

func (u TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion
// contains all possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion struct {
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

func (u TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatesListTemplateDefinitionStlMessageCarouselCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageCarouselCardMedia struct {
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
func (r TemplatesListTemplateDefinitionStlMessageCarouselCardMedia) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatesListTemplateDefinitionStlMessageCarouselCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageContact struct {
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
func (r TemplatesListTemplateDefinitionStlMessageContact) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
type TemplatesListTemplateDefinitionStlMessageLink struct {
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
func (r TemplatesListTemplateDefinitionStlMessageLink) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
type TemplatesListTemplateDefinitionStlMessageList struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []TemplatesListTemplateDefinitionStlMessageListSection `json:"sections" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sections    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TemplatesListTemplateDefinitionStlMessageList) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageListSection struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []TemplatesListTemplateDefinitionStlMessageListSectionItem `json:"items" api:"required"`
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
func (r TemplatesListTemplateDefinitionStlMessageListSection) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageListSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageListSectionItem struct {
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
func (r TemplatesListTemplateDefinitionStlMessageListSectionItem) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageListSectionItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude TemplatesListTemplateDefinitionStlMessageLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude TemplatesListTemplateDefinitionStlMessageLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r TemplatesListTemplateDefinitionStlMessageLocation) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionStlMessageLocationLatitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatesListTemplateDefinitionStlMessageLocationLatitudeUnion struct {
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

func (u TemplatesListTemplateDefinitionStlMessageLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatesListTemplateDefinitionStlMessageLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatesListTemplateDefinitionStlMessageLocationLatitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatesListTemplateDefinitionStlMessageLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplatesListTemplateDefinitionStlMessageLocationLongitudeUnion contains all
// possible properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type TemplatesListTemplateDefinitionStlMessageLocationLongitudeUnion struct {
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

func (u TemplatesListTemplateDefinitionStlMessageLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplatesListTemplateDefinitionStlMessageLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplatesListTemplateDefinitionStlMessageLocationLongitudeUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *TemplatesListTemplateDefinitionStlMessageLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageMedia struct {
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
func (r TemplatesListTemplateDefinitionStlMessageMedia) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type TemplatesListTemplateDefinitionStlMessageOffer struct {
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
func (r TemplatesListTemplateDefinitionStlMessageOffer) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type TemplatesListTemplateDefinitionStlMessageTemplate struct {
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
	Variables map[string]TemplatesListTemplateDefinitionStlMessageTemplateVariable `json:"variables"`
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
func (r TemplatesListTemplateDefinitionStlMessageTemplate) RawJSON() string { return r.JSON.raw }
func (r *TemplatesListTemplateDefinitionStlMessageTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TemplatesListTemplateDefinitionStlMessageTemplateVariable struct {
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
func (r TemplatesListTemplateDefinitionStlMessageTemplateVariable) RawJSON() string {
	return r.JSON.raw
}
func (r *TemplatesListTemplateDefinitionStlMessageTemplateVariable) UnmarshalJSON(data []byte) error {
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
	// The one version to return in versions, a number from 1. Without it, the latest
	// version and each older one a channel still needs. A legacy template has version
	// 1 only.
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
