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
func (r *TemplateService) List(ctx context.Context, params TemplateListParams, opts ...option.RequestOption) (res *pagination.TemplatesPage[TemplateListItem], err error) {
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
func (r *TemplateService) ListAutoPaging(ctx context.Context, params TemplateListParams, opts ...option.RequestOption) *pagination.TemplatesPageAutoPager[TemplateListItem] {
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

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
type StlDocument struct {
	// Aliases: Body, SMS body, Text, Caption, Content, Description, Prompt, Paragraph.
	// Group: Text and length limits. Usage: Map it to the channel's main text field
	// (body, text, caption, card description or list prompt). Show the main message
	// text; every channel supports it, so never remove it.
	Body string `json:"body" api:"required"`
	// Aliases: none. Group: none (document). Usage: Read it first to choose the
	// parsing rules for the rest of the message. Never remove it.
	//
	// Any of "1.0".
	StlVersion StlDocumentStlVersion `json:"stlVersion" api:"required"`
	// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
	// it to the WhatsApp authentication template or an RCS one-time code read by the
	// SMS Retriever API. Give the recipient a one-time code; where a channel has no
	// code feature, a good candidate to fall back to a code in the body.
	Auth StlDocumentAuth `json:"auth"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []StlDocumentButton `json:"buttons"`
	Card    StlDocumentCard     `json:"card"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel StlDocumentCarousel `json:"carousel"`
	Contact  StlDocumentContact  `json:"contact"`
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
	Format StlDocumentFormat `json:"format"`
	// Aliases: Header, Bubble title. Group: Header. Usage: Map it to the WhatsApp text
	// header, the RCS card title, or the Apple bubble title (on a text message, its
	// bold subject). Show a short title above the body; a good candidate to fold into
	// the first line of the body where a channel has no header.
	Header string `json:"header"`
	// Aliases: Link preview, Rich link, URL message. Group: Other message types.
	// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
	// Show a web page as a tappable preview; elsewhere a good candidate to simplify
	// into the URL in the body.
	Link StlDocumentLink `json:"link"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     StlList             `json:"list"`
	Location StlDocumentLocation `json:"location"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []StlDocumentMedia `json:"media"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer StlDocumentOffer `json:"offer"`
	// Aliases: Subject, MMS subject. Group: Header. Usage: Map it to the MMS subject
	// line. Show a short line above the message where the channel has a subject;
	// channels without one ignore it, so never fold it into the body.
	Subject string `json:"subject"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template StlTemplate `json:"template"`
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
func (r StlDocument) RawJSON() string { return r.JSON.raw }
func (r *StlDocument) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this StlDocument to a StlDocumentParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// StlDocumentParam.Overrides()
func (r StlDocument) ToParam() StlDocumentParam {
	return param.Override[StlDocumentParam](json.RawMessage(r.RawJSON()))
}

// Aliases: none. Group: none (document). Usage: Read it first to choose the
// parsing rules for the rest of the message. Never remove it.
type StlDocumentStlVersion string

const (
	StlDocumentStlVersion1_0 StlDocumentStlVersion = "1.0"
)

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
type StlDocumentAuth struct {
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
	Apps []StlDocumentAuthApp `json:"apps"`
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
func (r StlDocumentAuth) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentAuth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentAuthApp struct {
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
func (r StlDocumentAuthApp) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentAuthApp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentButton struct {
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
	Event StlDocumentButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                    `json:"flowId"`
	Location StlDocumentButtonLocation `json:"location"`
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
func (r StlDocumentButton) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type StlDocumentButtonEvent struct {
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
func (r StlDocumentButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude StlDocumentButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude StlDocumentButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r StlDocumentButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// StlDocumentButtonLocationLatitudeUnion contains all possible properties and
// values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type StlDocumentButtonLocationLatitudeUnion struct {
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

func (u StlDocumentButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u StlDocumentButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u StlDocumentButtonLocationLatitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *StlDocumentButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// StlDocumentButtonLocationLongitudeUnion contains all possible properties and
// values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type StlDocumentButtonLocationLongitudeUnion struct {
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

func (u StlDocumentButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u StlDocumentButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u StlDocumentButtonLocationLongitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *StlDocumentButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []StlDocumentCardButton `json:"buttons"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout StlDocumentCardLayout `json:"layout"`
	Media  StlDocumentCardMedia  `json:"media"`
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
func (r StlDocumentCard) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentCardButton struct {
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
	Event StlDocumentCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                        `json:"flowId"`
	Location StlDocumentCardButtonLocation `json:"location"`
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
func (r StlDocumentCardButton) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type StlDocumentCardButtonEvent struct {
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
func (r StlDocumentCardButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude StlDocumentCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude StlDocumentCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r StlDocumentCardButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// StlDocumentCardButtonLocationLatitudeUnion contains all possible properties and
// values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type StlDocumentCardButtonLocationLatitudeUnion struct {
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

func (u StlDocumentCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u StlDocumentCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u StlDocumentCardButtonLocationLatitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *StlDocumentCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// StlDocumentCardButtonLocationLongitudeUnion contains all possible properties and
// values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type StlDocumentCardButtonLocationLongitudeUnion struct {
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

func (u StlDocumentCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u StlDocumentCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u StlDocumentCardButtonLocationLongitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *StlDocumentCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type StlDocumentCardLayout struct {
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
func (r StlDocumentCardLayout) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCardLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentCardMedia struct {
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
func (r StlDocumentCardMedia) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
// carousel or a Telegram media group or slideshow. Show several cards to swipe
// through; where a channel has no carousel, a good candidate to cut to its first
// card or to turn into a list.
type StlDocumentCarousel struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []StlDocumentCarouselCard `json:"cards" api:"required"`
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
func (r StlDocumentCarousel) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCarousel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentCarouselCard struct {
	// Aliases: Card body. Group: Rich card. Usage: Map it to the card text (RCS
	// description 2,000; WhatsApp card body 160; Viber content 1,000, 200
	// recommended). Describe the card; shorten it to the channel's limit.
	Body string `json:"body"`
	// Aliases: Card buttons, Card suggestions. Group: Rich card. Usage: Map each item
	// to a card button (RCS up to 4, WhatsApp carousel up to 2). Let the recipient act
	// on this card; past the limit, drop the last items.
	Buttons []StlDocumentCarouselCardButton `json:"buttons"`
	Media   StlDocumentCarouselCardMedia    `json:"media"`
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
func (r StlDocumentCarouselCard) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentCarouselCardButton struct {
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
	Event StlDocumentCarouselCardButtonEvent `json:"event"`
	// Aliases: Flow ID. Group: Buttons and suggested replies. Usage: Map it to the
	// flow_id of a WhatsApp FLOW button: the id WhatsApp Manager shows for a Flow
	// published on the WhatsApp account that sends the template. Open the Flow;
	// required for flow. Only WhatsApp shows a flow button; drop it on every other
	// channel.
	FlowID   string                                `json:"flowId"`
	Location StlDocumentCarouselCardButtonLocation `json:"location"`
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
func (r StlDocumentCarouselCardButton) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCarouselCardButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
type StlDocumentCarouselCardButtonEvent struct {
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
func (r StlDocumentCarouselCardButtonEvent) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCarouselCardButtonEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentCarouselCardButtonLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude StlDocumentCarouselCardButtonLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude StlDocumentCarouselCardButtonLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r StlDocumentCarouselCardButtonLocation) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCarouselCardButtonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// StlDocumentCarouselCardButtonLocationLatitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type StlDocumentCarouselCardButtonLocationLatitudeUnion struct {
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

func (u StlDocumentCarouselCardButtonLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u StlDocumentCarouselCardButtonLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u StlDocumentCarouselCardButtonLocationLatitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *StlDocumentCarouselCardButtonLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// StlDocumentCarouselCardButtonLocationLongitudeUnion contains all possible
// properties and values from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type StlDocumentCarouselCardButtonLocationLongitudeUnion struct {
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

func (u StlDocumentCarouselCardButtonLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u StlDocumentCarouselCardButtonLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u StlDocumentCarouselCardButtonLocationLongitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *StlDocumentCarouselCardButtonLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentCarouselCardMedia struct {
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
func (r StlDocumentCarouselCardMedia) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentCarouselCardMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentContact struct {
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
func (r StlDocumentContact) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Formatting; Markdown (markdown). Group: Text formatting. Usage: Read it
// to turn STL marks in the text into the channel's markup. Where a channel has no
// formatting, strip the marks and keep the words; a good candidate to simplify to
// plain.
type StlDocumentFormat string

const (
	StlDocumentFormatPlain    StlDocumentFormat = "plain"
	StlDocumentFormatMarkdown StlDocumentFormat = "markdown"
)

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
type StlDocumentLink struct {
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
func (r StlDocumentLink) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentLocation struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude StlDocumentLocationLatitudeUnion `json:"latitude" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude StlDocumentLocationLongitudeUnion `json:"longitude" api:"required"`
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
func (r StlDocumentLocation) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// StlDocumentLocationLatitudeUnion contains all possible properties and values
// from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type StlDocumentLocationLatitudeUnion struct {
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

func (u StlDocumentLocationLatitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u StlDocumentLocationLatitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u StlDocumentLocationLatitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *StlDocumentLocationLatitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// StlDocumentLocationLongitudeUnion contains all possible properties and values
// from [float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfString]
type StlDocumentLocationLongitudeUnion struct {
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

func (u StlDocumentLocationLongitudeUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u StlDocumentLocationLongitudeUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u StlDocumentLocationLongitudeUnion) RawJSON() string { return u.JSON.raw }

func (r *StlDocumentLocationLongitudeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlDocumentMedia struct {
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
func (r StlDocumentMedia) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type StlDocumentOffer struct {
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
func (r StlDocumentOffer) RawJSON() string { return r.JSON.raw }
func (r *StlDocumentOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One message written in STL. Shared properties work on every channel that has the
// feature; x\_<channel> blocks hold features only one channel has. Channel limits
// live in the descriptions, not in the shared properties, because they differ per
// channel. Extension blocks do encode their channel's limits.
//
// The properties Body, StlVersion are required.
type StlDocumentParam struct {
	// Aliases: Body, SMS body, Text, Caption, Content, Description, Prompt, Paragraph.
	// Group: Text and length limits. Usage: Map it to the channel's main text field
	// (body, text, caption, card description or list prompt). Show the main message
	// text; every channel supports it, so never remove it.
	Body string `json:"body" api:"required"`
	// Aliases: none. Group: none (document). Usage: Read it first to choose the
	// parsing rules for the rest of the message. Never remove it.
	//
	// Any of "1.0".
	StlVersion StlDocumentStlVersion `json:"stlVersion,omitzero" api:"required"`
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
	Auth StlDocumentAuthParam `json:"auth,omitzero"`
	// Aliases: Buttons, Suggestions, Suggested actions, Keyboards, CTA. Group: Buttons
	// and suggested replies. Usage: Map each item to the channel's buttons,
	// suggestions, keyboard or quick replies. Let the recipient reply or act in one
	// tap; past a channel's limit, drop the last items first. Where a channel lacks a
	// type, put its link, number or code in the body, or drop it.
	Buttons []StlDocumentButtonParam `json:"buttons,omitzero"`
	Card    StlDocumentCardParam     `json:"card,omitzero"`
	// Aliases: Carousel, Media card carousel, Rich media, Slideshow. Group: Carousel.
	// Usage: Map it to the WhatsApp media card carousel, the RCS carousel, the Viber
	// carousel or a Telegram media group or slideshow. Show several cards to swipe
	// through; where a channel has no carousel, a good candidate to cut to its first
	// card or to turn into a list.
	Carousel StlDocumentCarouselParam `json:"carousel,omitzero"`
	Contact  StlDocumentContactParam  `json:"contact,omitzero"`
	// Aliases: Formatting; Markdown (markdown). Group: Text formatting. Usage: Read it
	// to turn STL marks in the text into the channel's markup. Where a channel has no
	// formatting, strip the marks and keep the words; a good candidate to simplify to
	// plain.
	//
	// Any of "plain", "markdown".
	Format StlDocumentFormat `json:"format,omitzero"`
	// Aliases: Link preview, Rich link, URL message. Group: Other message types.
	// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
	// Show a web page as a tappable preview; elsewhere a good candidate to simplify
	// into the URL in the body.
	Link StlDocumentLinkParam `json:"link,omitzero"`
	// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
	// the Viber list message or the Apple list picker; the body is the list's prompt.
	// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
	// reply buttons or numbered lines in the body.
	List     StlListParam             `json:"list,omitzero"`
	Location StlDocumentLocationParam `json:"location,omitzero"`
	// Aliases: Media, Attachments, Header media, Media group. Group: Media
	// attachments. Usage: Map each item to the channel's media field (header media,
	// attachment, picture, file, or a Telegram media group). Show files with the
	// message; where a channel takes fewer items, send the rest as messages of their
	// own or drop them.
	Media []StlDocumentMediaParam `json:"media,omitzero"`
	// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
	// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
	// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
	// candidate to simplify into a date in the body.
	Offer StlDocumentOfferParam `json:"offer,omitzero"`
	// Aliases: Message template, Templates. Group: Approved templates and free-form
	// messages. Usage: Map it to the channel's template object where one exists
	// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
	// free-form channels read only its variables. Leave it out for a free-form
	// message.
	Template StlTemplateParam `json:"template,omitzero"`
	paramObj
}

func (r StlDocumentParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Authentication template. Group: Payments and authentication. Usage: Map
// it to the WhatsApp authentication template or an RCS one-time code read by the
// SMS Retriever API. Give the recipient a one-time code; where a channel has no
// code feature, a good candidate to fall back to a code in the body.
//
// The properties Code, Method are required.
type StlDocumentAuthParam struct {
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
	Apps []StlDocumentAuthAppParam `json:"apps,omitzero"`
	// Aliases: OTP button; Copy code (copyCode); One-tap (oneTap). Group: Payments and
	// authentication. Usage: Map it to the WhatsApp authentication button type. Let
	// the recipient copy or autofill the code in one tap; drop it on channels without
	// code buttons.
	//
	// Any of "copyCode", "oneTap".
	Delivery string `json:"delivery,omitzero"`
	paramObj
}

func (r StlDocumentAuthParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentAuthParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentAuthParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[StlDocumentAuthParam](
		"method", "otp",
	)
	apijson.RegisterFieldValidator[StlDocumentAuthParam](
		"delivery", "copyCode", "oneTap",
	)
}

// The properties PackageName, SignatureHash are required.
type StlDocumentAuthAppParam struct {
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

func (r StlDocumentAuthAppParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentAuthAppParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentAuthAppParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Label, Type are required.
type StlDocumentButtonParam struct {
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
	Event    StlDocumentButtonEventParam    `json:"event,omitzero"`
	Location StlDocumentButtonLocationParam `json:"location,omitzero"`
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

func (r StlDocumentButtonParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentButtonParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentButtonParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[StlDocumentButtonParam](
		"type", "reply", "url", "call", "copyCode", "shareLocation", "viewLocation", "calendar", "flow",
	)
	apijson.RegisterFieldValidator[StlDocumentButtonParam](
		"open", "browser", "webview",
	)
	apijson.RegisterFieldValidator[StlDocumentButtonParam](
		"size", "full", "half", "tall",
	)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
//
// The properties End, Start, Title are required.
type StlDocumentButtonEventParam struct {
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

func (r StlDocumentButtonEventParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentButtonEventParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentButtonEventParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type StlDocumentButtonLocationParam struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude StlDocumentButtonLocationLatitudeUnionParam `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude StlDocumentButtonLocationLongitudeUnionParam `json:"longitude,omitzero" api:"required"`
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

func (r StlDocumentButtonLocationParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentButtonLocationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentButtonLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type StlDocumentButtonLocationLatitudeUnionParam struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u StlDocumentButtonLocationLatitudeUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *StlDocumentButtonLocationLatitudeUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type StlDocumentButtonLocationLongitudeUnionParam struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u StlDocumentButtonLocationLongitudeUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *StlDocumentButtonLocationLongitudeUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type StlDocumentCardParam struct {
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
	Buttons []StlDocumentCardButtonParam `json:"buttons,omitzero"`
	// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
	// card's orientation and media height. Arrange the card; drop it on every other
	// channel.
	Layout StlDocumentCardLayoutParam `json:"layout,omitzero"`
	Media  StlDocumentCardMediaParam  `json:"media,omitzero"`
	paramObj
}

func (r StlDocumentCardParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCardParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCardParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Label, Type are required.
type StlDocumentCardButtonParam struct {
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
	Event    StlDocumentCardButtonEventParam    `json:"event,omitzero"`
	Location StlDocumentCardButtonLocationParam `json:"location,omitzero"`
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

func (r StlDocumentCardButtonParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCardButtonParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCardButtonParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[StlDocumentCardButtonParam](
		"type", "reply", "url", "call", "copyCode", "shareLocation", "viewLocation", "calendar", "flow",
	)
	apijson.RegisterFieldValidator[StlDocumentCardButtonParam](
		"open", "browser", "webview",
	)
	apijson.RegisterFieldValidator[StlDocumentCardButtonParam](
		"size", "full", "half", "tall",
	)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
//
// The properties End, Start, Title are required.
type StlDocumentCardButtonEventParam struct {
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

func (r StlDocumentCardButtonEventParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCardButtonEventParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCardButtonEventParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type StlDocumentCardButtonLocationParam struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude StlDocumentCardButtonLocationLatitudeUnionParam `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude StlDocumentCardButtonLocationLongitudeUnionParam `json:"longitude,omitzero" api:"required"`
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

func (r StlDocumentCardButtonLocationParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCardButtonLocationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCardButtonLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type StlDocumentCardButtonLocationLatitudeUnionParam struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u StlDocumentCardButtonLocationLatitudeUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *StlDocumentCardButtonLocationLatitudeUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type StlDocumentCardButtonLocationLongitudeUnionParam struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u StlDocumentCardButtonLocationLongitudeUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *StlDocumentCardButtonLocationLongitudeUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Aliases: Card layout. Group: Rich card. Usage: Map it to the RCS standalone
// card's orientation and media height. Arrange the card; drop it on every other
// channel.
type StlDocumentCardLayoutParam struct {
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

func (r StlDocumentCardLayoutParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCardLayoutParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCardLayoutParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[StlDocumentCardLayoutParam](
		"mediaHeight", "short", "medium", "tall",
	)
	apijson.RegisterFieldValidator[StlDocumentCardLayoutParam](
		"orientation", "vertical", "horizontal",
	)
}

// The properties Type, URL are required.
type StlDocumentCardMediaParam struct {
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

func (r StlDocumentCardMediaParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCardMediaParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCardMediaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[StlDocumentCardMediaParam](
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
type StlDocumentCarouselParam struct {
	// Aliases: Cards. Group: Carousel. Usage: Map each item to one carousel card, in
	// order. Show one swipeable card per item; past a channel's count (Viber 2–5),
	// drop the last cards.
	Cards []StlDocumentCarouselCardParam `json:"cards,omitzero" api:"required"`
	// Aliases: Card width. Group: Carousel. Usage: Map it to the RCS carousel card
	// width (small 180 DP, medium 296 DP). Size the cards; drop it on every other
	// channel.
	//
	// Any of "small", "medium".
	Width string `json:"width,omitzero"`
	paramObj
}

func (r StlDocumentCarouselParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCarouselParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCarouselParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[StlDocumentCarouselParam](
		"width", "small", "medium",
	)
}

type StlDocumentCarouselCardParam struct {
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
	Buttons []StlDocumentCarouselCardButtonParam `json:"buttons,omitzero"`
	Media   StlDocumentCarouselCardMediaParam    `json:"media,omitzero"`
	paramObj
}

func (r StlDocumentCarouselCardParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCarouselCardParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCarouselCardParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Label, Type are required.
type StlDocumentCarouselCardButtonParam struct {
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
	Event    StlDocumentCarouselCardButtonEventParam    `json:"event,omitzero"`
	Location StlDocumentCarouselCardButtonLocationParam `json:"location,omitzero"`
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

func (r StlDocumentCarouselCardButtonParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCarouselCardButtonParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCarouselCardButtonParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[StlDocumentCarouselCardButtonParam](
		"type", "reply", "url", "call", "copyCode", "shareLocation", "viewLocation", "calendar", "flow",
	)
	apijson.RegisterFieldValidator[StlDocumentCarouselCardButtonParam](
		"open", "browser", "webview",
	)
	apijson.RegisterFieldValidator[StlDocumentCarouselCardButtonParam](
		"size", "full", "half", "tall",
	)
}

// Aliases: Calendar event. Group: Buttons and suggested replies. Usage: Map it to
// the event an RCS create-calendar-event action adds. Save the event to the
// recipient's calendar; required for calendar.
//
// The properties End, Start, Title are required.
type StlDocumentCarouselCardButtonEventParam struct {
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

func (r StlDocumentCarouselCardButtonEventParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCarouselCardButtonEventParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCarouselCardButtonEventParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type StlDocumentCarouselCardButtonLocationParam struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude StlDocumentCarouselCardButtonLocationLatitudeUnionParam `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude StlDocumentCarouselCardButtonLocationLongitudeUnionParam `json:"longitude,omitzero" api:"required"`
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

func (r StlDocumentCarouselCardButtonLocationParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCarouselCardButtonLocationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCarouselCardButtonLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type StlDocumentCarouselCardButtonLocationLatitudeUnionParam struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u StlDocumentCarouselCardButtonLocationLatitudeUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *StlDocumentCarouselCardButtonLocationLatitudeUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type StlDocumentCarouselCardButtonLocationLongitudeUnionParam struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u StlDocumentCarouselCardButtonLocationLongitudeUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *StlDocumentCarouselCardButtonLocationLongitudeUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Type, URL are required.
type StlDocumentCarouselCardMediaParam struct {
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

func (r StlDocumentCarouselCardMediaParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentCarouselCardMediaParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentCarouselCardMediaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[StlDocumentCarouselCardMediaParam](
		"type", "image", "video", "audio", "document", "animation", "sticker", "voice", "videoNote", "livePhoto",
	)
}

// The property Name is required.
type StlDocumentContactParam struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// name. Name the contact; never remove it.
	Name string `json:"name" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the contact card's
	// phone number. Let the recipient save or call the number; keep it where the
	// channel's card takes one.
	Phone param.Opt[string] `json:"phone,omitzero"`
	paramObj
}

func (r StlDocumentContactParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentContactParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentContactParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Link preview, Rich link, URL message. Group: Other message types.
// Usage: Map it to an RCS link preview, an Apple rich link or a Viber URL message.
// Show a web page as a tappable preview; elsewhere a good candidate to simplify
// into the URL in the body.
//
// The property URL is required.
type StlDocumentLinkParam struct {
	// Aliases: none. Group: Other message types. Usage: Map it to the previewed page's
	// address. Open the page; never remove it.
	URL string `json:"url" api:"required" format:"uri"`
	paramObj
}

func (r StlDocumentLinkParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentLinkParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentLinkParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type StlDocumentLocationParam struct {
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// latitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Latitude StlDocumentLocationLatitudeUnionParam `json:"latitude,omitzero" api:"required"`
	// Aliases: none. Group: Location and contact. Usage: Map it to the location's
	// longitude. Place the pin; never remove it. May be a variable ({{name}}) filled
	// with a number per send.
	Longitude StlDocumentLocationLongitudeUnionParam `json:"longitude,omitzero" api:"required"`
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

func (r StlDocumentLocationParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentLocationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type StlDocumentLocationLatitudeUnionParam struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u StlDocumentLocationLatitudeUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *StlDocumentLocationLatitudeUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type StlDocumentLocationLongitudeUnionParam struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u StlDocumentLocationLongitudeUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *StlDocumentLocationLongitudeUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Type, URL are required.
type StlDocumentMediaParam struct {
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

func (r StlDocumentMediaParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentMediaParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentMediaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[StlDocumentMediaParam](
		"type", "image", "video", "audio", "document", "animation", "sticker", "voice", "videoNote", "livePhoto",
	)
}

// Aliases: Limited-time offer. Group: Commerce and offers. Usage: Map it to the
// WhatsApp limited-time offer's expiry date and countdown timer; elsewhere write
// the expiry as a date in the body. Show how long an offer lasts; elsewhere a good
// candidate to simplify into a date in the body.
type StlDocumentOfferParam struct {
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

func (r StlDocumentOfferParam) MarshalJSON() (data []byte, err error) {
	type shadow StlDocumentOfferParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlDocumentOfferParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
type StlList struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []StlListSection `json:"sections" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sections    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r StlList) RawJSON() string { return r.JSON.raw }
func (r *StlList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this StlList to a StlListParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// StlListParam.Overrides()
func (r StlList) ToParam() StlListParam {
	return param.Override[StlListParam](json.RawMessage(r.RawJSON()))
}

type StlListSection struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []StlListSectionItem `json:"items" api:"required"`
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
func (r StlListSection) RawJSON() string { return r.JSON.raw }
func (r *StlListSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StlListSectionItem struct {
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
func (r StlListSectionItem) RawJSON() string { return r.JSON.raw }
func (r *StlListSectionItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: List message, List picker. Group: Lists and pickers. Usage: Map it to
// the Viber list message or the Apple list picker; the body is the list's prompt.
// Let the recipient pick from a menu; elsewhere a good candidate to simplify into
// reply buttons or numbered lines in the body.
//
// The property Sections is required.
type StlListParam struct {
	// Aliases: Sections. Group: Lists and pickers. Usage: Map each item to an Apple
	// list picker section; Viber takes one section. Group the options; merge them into
	// one section where a channel has no sections.
	Sections []StlListSectionParam `json:"sections,omitzero" api:"required"`
	paramObj
}

func (r StlListParam) MarshalJSON() (data []byte, err error) {
	type shadow StlListParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlListParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Items is required.
type StlListSectionParam struct {
	// Aliases: Selectable replies, Items. Group: Lists and pickers. Usage: Map each
	// item to one list option. Show the options to pick from; past a channel's count
	// (Viber 2–5), drop the last items.
	Items []StlListSectionItemParam `json:"items,omitzero" api:"required"`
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

func (r StlListSectionParam) MarshalJSON() (data []byte, err error) {
	type shadow StlListSectionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlListSectionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ID, Title are required.
type StlListSectionItemParam struct {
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

func (r StlListSectionItemParam) MarshalJSON() (data []byte, err error) {
	type shadow StlListSectionItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlListSectionItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type StlTemplate struct {
	// Aliases: Template category. Group: Approved templates and free-form messages.
	// Usage: Map it to the template category for review, and check category-only
	// features against it (a carousel is marketing only; a location header is utility
	// and marketing only). Drop it on free-form channels.
	//
	// Any of "marketing", "utility", "authentication".
	Category StlTemplateCategory `json:"category"`
	// Aliases: Template name. Group: Approved templates and free-form messages. Usage:
	// Map it to the template name when submitting for approval. Not used on free-form
	// channels; drop it there.
	Name string `json:"name"`
	// Aliases: Variables. Group: Approved templates and free-form messages. Usage:
	// Read it to find each {{name}} in the text and its example value; send the
	// examples for template review and fill the real values at send time. Keep it on
	// every channel that sends personalized text.
	Variables map[string]StlTemplateVariable `json:"variables"`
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
func (r StlTemplate) RawJSON() string { return r.JSON.raw }
func (r *StlTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this StlTemplate to a StlTemplateParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// StlTemplateParam.Overrides()
func (r StlTemplate) ToParam() StlTemplateParam {
	return param.Override[StlTemplateParam](json.RawMessage(r.RawJSON()))
}

// Aliases: Template category. Group: Approved templates and free-form messages.
// Usage: Map it to the template category for review, and check category-only
// features against it (a carousel is marketing only; a location header is utility
// and marketing only). Drop it on free-form channels.
type StlTemplateCategory string

const (
	StlTemplateCategoryMarketing      StlTemplateCategory = "marketing"
	StlTemplateCategoryUtility        StlTemplateCategory = "utility"
	StlTemplateCategoryAuthentication StlTemplateCategory = "authentication"
)

type StlTemplateVariable struct {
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
func (r StlTemplateVariable) RawJSON() string { return r.JSON.raw }
func (r *StlTemplateVariable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aliases: Message template, Templates. Group: Approved templates and free-form
// messages. Usage: Map it to the channel's template object where one exists
// (WhatsApp; Viber in Russia, Ukraine and Belarus) to submit for approval;
// free-form channels read only its variables. Leave it out for a free-form
// message.
type StlTemplateParam struct {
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
	Category StlTemplateCategory `json:"category,omitzero"`
	// Aliases: Variables. Group: Approved templates and free-form messages. Usage:
	// Read it to find each {{name}} in the text and its example value; send the
	// examples for template review and fill the real values at send time. Keep it on
	// every channel that sends personalized text.
	Variables map[string]StlTemplateVariableParam `json:"variables,omitzero"`
	paramObj
}

func (r StlTemplateParam) MarshalJSON() (data []byte, err error) {
	type shadow StlTemplateParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlTemplateParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Example is required.
type StlTemplateVariableParam struct {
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

func (r StlTemplateVariableParam) MarshalJSON() (data []byte, err error) {
	type shadow StlTemplateVariableParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StlTemplateVariableParam) UnmarshalJSON(data []byte) error {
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
// [TemplateDefinition], [StlDocument].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplateDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplateDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton], [[]StlDocumentButton]
	Buttons TemplateDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplateDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplateDefinitionUnionHeader `json:"header"`
	// This field is from variant [StlDocument].
	StlVersion StlDocumentStlVersion `json:"stlVersion"`
	// This field is from variant [StlDocument].
	Auth StlDocumentAuth `json:"auth"`
	// This field is from variant [StlDocument].
	Card StlDocumentCard `json:"card"`
	// This field is from variant [StlDocument].
	Carousel StlDocumentCarousel `json:"carousel"`
	// This field is from variant [StlDocument].
	Contact StlDocumentContact `json:"contact"`
	// This field is from variant [StlDocument].
	Format StlDocumentFormat `json:"format"`
	// This field is from variant [StlDocument].
	Link StlDocumentLink `json:"link"`
	// This field is from variant [StlDocument].
	List StlList `json:"list"`
	// This field is from variant [StlDocument].
	Location StlDocumentLocation `json:"location"`
	// This field is from variant [StlDocument].
	Media []StlDocumentMedia `json:"media"`
	// This field is from variant [StlDocument].
	Offer StlDocumentOffer `json:"offer"`
	// This field is from variant [StlDocument].
	Subject string `json:"subject"`
	// This field is from variant [StlDocument].
	Template StlTemplate `json:"template"`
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

func (u TemplateDefinitionUnion) AsStlMessage() (v StlDocument) {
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
// will be valid: OfTemplateButtonArray OfStlDocumentButtons]
type TemplateDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a [[]StlDocumentButton] instead of an
	// object.
	OfStlDocumentButtons []StlDocumentButton `json:",inline"`
	JSON                 struct {
		OfTemplateButtonArray respjson.Field
		OfStlDocumentButtons  respjson.Field
		raw                   string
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

// Where a template stands on one channel.
type TemplateChannelStatus struct {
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
func (r TemplateChannelStatus) RawJSON() string { return r.JSON.raw }
func (r *TemplateChannelStatus) UnmarshalJSON(data []byte) error {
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

// A template as GET /v3/templates lists it: where it stands on each channel,
// without its versions.
type TemplateListItem struct {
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
	ChannelStatuses []TemplateChannelStatus `json:"channel_statuses"`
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
	Definition TemplateListItemDefinitionUnion `json:"definition" api:"nullable"`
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
func (r TemplateListItem) RawJSON() string { return r.JSON.raw }
func (r *TemplateListItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateListItemDefinitionUnion contains all possible properties and values from
// [TemplateDefinition], [StlDocument].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplateListItemDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplateListItemDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton], [[]StlDocumentButton]
	Buttons TemplateListItemDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplateListItemDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplateListItemDefinitionUnionHeader `json:"header"`
	// This field is from variant [StlDocument].
	StlVersion StlDocumentStlVersion `json:"stlVersion"`
	// This field is from variant [StlDocument].
	Auth StlDocumentAuth `json:"auth"`
	// This field is from variant [StlDocument].
	Card StlDocumentCard `json:"card"`
	// This field is from variant [StlDocument].
	Carousel StlDocumentCarousel `json:"carousel"`
	// This field is from variant [StlDocument].
	Contact StlDocumentContact `json:"contact"`
	// This field is from variant [StlDocument].
	Format StlDocumentFormat `json:"format"`
	// This field is from variant [StlDocument].
	Link StlDocumentLink `json:"link"`
	// This field is from variant [StlDocument].
	List StlList `json:"list"`
	// This field is from variant [StlDocument].
	Location StlDocumentLocation `json:"location"`
	// This field is from variant [StlDocument].
	Media []StlDocumentMedia `json:"media"`
	// This field is from variant [StlDocument].
	Offer StlDocumentOffer `json:"offer"`
	// This field is from variant [StlDocument].
	Subject string `json:"subject"`
	// This field is from variant [StlDocument].
	Template StlTemplate `json:"template"`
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

func (u TemplateListItemDefinitionUnion) AsTemplateDefinition() (v TemplateDefinition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TemplateListItemDefinitionUnion) AsStlMessage() (v StlDocument) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TemplateListItemDefinitionUnion) RawJSON() string { return u.JSON.raw }

func (r *TemplateListItemDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateListItemDefinitionUnionBody is an implicit subunion of
// [TemplateListItemDefinitionUnion]. TemplateListItemDefinitionUnionBody provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateListItemDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateListItemDefinitionUnionBody struct {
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

func (r *TemplateListItemDefinitionUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateListItemDefinitionUnionButtons is an implicit subunion of
// [TemplateListItemDefinitionUnion]. TemplateListItemDefinitionUnionButtons
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateListItemDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfTemplateButtonArray OfStlDocumentButtons]
type TemplateListItemDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a [[]StlDocumentButton] instead of an
	// object.
	OfStlDocumentButtons []StlDocumentButton `json:",inline"`
	JSON                 struct {
		OfTemplateButtonArray respjson.Field
		OfStlDocumentButtons  respjson.Field
		raw                   string
	} `json:"-"`
}

func (r *TemplateListItemDefinitionUnionButtons) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateListItemDefinitionUnionFooter is an implicit subunion of
// [TemplateListItemDefinitionUnion]. TemplateListItemDefinitionUnionFooter
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateListItemDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateListItemDefinitionUnionFooter struct {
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

func (r *TemplateListItemDefinitionUnionFooter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TemplateListItemDefinitionUnionHeader is an implicit subunion of
// [TemplateListItemDefinitionUnion]. TemplateListItemDefinitionUnionHeader
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TemplateListItemDefinitionUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type TemplateListItemDefinitionUnionHeader struct {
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

func (r *TemplateListItemDefinitionUnionHeader) UnmarshalJSON(data []byte) error {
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
// values from [TemplateDefinition], [StlDocument].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplateVersionChannelDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplateVersionChannelDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton], [[]StlDocumentButton]
	Buttons TemplateVersionChannelDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplateVersionChannelDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplateVersionChannelDefinitionUnionHeader `json:"header"`
	// This field is from variant [StlDocument].
	StlVersion StlDocumentStlVersion `json:"stlVersion"`
	// This field is from variant [StlDocument].
	Auth StlDocumentAuth `json:"auth"`
	// This field is from variant [StlDocument].
	Card StlDocumentCard `json:"card"`
	// This field is from variant [StlDocument].
	Carousel StlDocumentCarousel `json:"carousel"`
	// This field is from variant [StlDocument].
	Contact StlDocumentContact `json:"contact"`
	// This field is from variant [StlDocument].
	Format StlDocumentFormat `json:"format"`
	// This field is from variant [StlDocument].
	Link StlDocumentLink `json:"link"`
	// This field is from variant [StlDocument].
	List StlList `json:"list"`
	// This field is from variant [StlDocument].
	Location StlDocumentLocation `json:"location"`
	// This field is from variant [StlDocument].
	Media []StlDocumentMedia `json:"media"`
	// This field is from variant [StlDocument].
	Offer StlDocumentOffer `json:"offer"`
	// This field is from variant [StlDocument].
	Subject string `json:"subject"`
	// This field is from variant [StlDocument].
	Template StlTemplate `json:"template"`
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

func (u TemplateVersionChannelDefinitionUnion) AsStlMessage() (v StlDocument) {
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
// will be valid: OfTemplateButtonArray OfStlDocumentButtons]
type TemplateVersionChannelDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a [[]StlDocumentButton] instead of an
	// object.
	OfStlDocumentButtons []StlDocumentButton `json:",inline"`
	JSON                 struct {
		OfTemplateButtonArray respjson.Field
		OfStlDocumentButtons  respjson.Field
		raw                   string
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

// TemplateVersionDefinitionUnion contains all possible properties and values from
// [TemplateDefinition], [StlDocument].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TemplateVersionDefinitionUnion struct {
	// This field is a union of [TemplateBody], [string]
	Body TemplateVersionDefinitionUnionBody `json:"body"`
	// This field is from variant [TemplateDefinition].
	AuthenticationConfig AuthenticationConfig `json:"authenticationConfig"`
	// This field is a union of [[]TemplateButton], [[]StlDocumentButton]
	Buttons TemplateVersionDefinitionUnionButtons `json:"buttons"`
	// This field is from variant [TemplateDefinition].
	DefinitionVersion string `json:"definitionVersion"`
	// This field is a union of [TemplateFooter], [string]
	Footer TemplateVersionDefinitionUnionFooter `json:"footer"`
	// This field is a union of [TemplateHeader], [string]
	Header TemplateVersionDefinitionUnionHeader `json:"header"`
	// This field is from variant [StlDocument].
	StlVersion StlDocumentStlVersion `json:"stlVersion"`
	// This field is from variant [StlDocument].
	Auth StlDocumentAuth `json:"auth"`
	// This field is from variant [StlDocument].
	Card StlDocumentCard `json:"card"`
	// This field is from variant [StlDocument].
	Carousel StlDocumentCarousel `json:"carousel"`
	// This field is from variant [StlDocument].
	Contact StlDocumentContact `json:"contact"`
	// This field is from variant [StlDocument].
	Format StlDocumentFormat `json:"format"`
	// This field is from variant [StlDocument].
	Link StlDocumentLink `json:"link"`
	// This field is from variant [StlDocument].
	List StlList `json:"list"`
	// This field is from variant [StlDocument].
	Location StlDocumentLocation `json:"location"`
	// This field is from variant [StlDocument].
	Media []StlDocumentMedia `json:"media"`
	// This field is from variant [StlDocument].
	Offer StlDocumentOffer `json:"offer"`
	// This field is from variant [StlDocument].
	Subject string `json:"subject"`
	// This field is from variant [StlDocument].
	Template StlTemplate `json:"template"`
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

func (u TemplateVersionDefinitionUnion) AsStlMessage() (v StlDocument) {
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
// will be valid: OfTemplateButtonArray OfStlDocumentButtons]
type TemplateVersionDefinitionUnionButtons struct {
	// This field will be present if the value is a [[]TemplateButton] instead of an
	// object.
	OfTemplateButtonArray []TemplateButton `json:",inline"`
	// This field will be present if the value is a [[]StlDocumentButton] instead of an
	// object.
	OfStlDocumentButtons []StlDocumentButton `json:",inline"`
	JSON                 struct {
		OfTemplateButtonArray respjson.Field
		OfStlDocumentButtons  respjson.Field
		raw                   string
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

// A paginated list of templates.
type TemplatesList struct {
	// Pagination metadata for list responses
	Pagination PaginationMeta `json:"pagination"`
	// The templates on this page.
	Templates []TemplateListItem `json:"templates"`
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
	OfTemplateDefinition *TemplateDefinitionParam `json:",omitzero,inline"`
	OfStlMessage         *StlDocumentParam        `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateNewParamsDefinitionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTemplateDefinition, u.OfStlMessage)
}
func (u *TemplateNewParamsDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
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
	OfTemplateDefinition *TemplateDefinitionParam `json:",omitzero,inline"`
	OfStlMessage         *StlDocumentParam        `json:",omitzero,inline"`
	paramUnion
}

func (u TemplateUpdateParamsDefinitionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTemplateDefinition, u.OfStlMessage)
}
func (u *TemplateUpdateParamsDefinitionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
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
