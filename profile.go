// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package sentdm

import (
	"context"
	"encoding/json"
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

// **Deprecated — use Sender Profiles.**
//
// The original profile resource, kept because it has live callers. It still works,
// and its replacement is `/v3/sender-profiles`, which takes the identity and the
// campaign in one call instead of across three.
//
// New integrations should not start here.
//
// ProfileService contains methods and other services that help with interacting
// with the Sent API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewProfileService] method instead.
type ProfileService struct {
	Options []option.RequestOption
	// **Deprecated — use Sender Profiles.**
	//
	// The original profile resource, kept because it has live callers. It still works,
	// and its replacement is `/v3/sender-profiles`, which takes the identity and the
	// campaign in one call instead of across three.
	//
	// New integrations should not start here.
	Campaigns ProfileCampaignService
}

// NewProfileService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewProfileService(opts ...option.RequestOption) (r ProfileService) {
	r = ProfileService{}
	r.Options = opts
	r.Campaigns = NewProfileCampaignService(opts...)
	return
}

// **Deprecated.** This endpoint is replaced by `/v3/sender-profiles` and will be
// removed in a future release. New integrations should use `/v3/sender-profiles`,
// which models a profile's markets, compliance, brand, campaigns and billing
// explicitly.
//
// Creates a new sender profile within an organization. Profiles represent
// different brands, departments, or use cases, each with their own messaging
// configuration and settings. Requires admin role in the organization: a signed-in
// admin, or an API key issued with the admin role.
//
// ## WhatsApp Business Account
//
// To connect WhatsApp, provide `whatsapp_business_account` with `waba_id` and
// `access_token`. You can also supply `phone_number_id` for an existing number.
// Obtain these from Meta Business Manager by creating a System User with
// `whatsapp_business_messaging` and `whatsapp_business_management` permissions.
// With a number, Sent’s Meta app must be subscribed to the account’s webhooks:
// Sent subscribes it with your `access_token`, which has to be issued for Sent’s
// app. The request fails when the subscription cannot be confirmed.
//
// Omit the object to create a profile without WhatsApp. The organization’s account
// is never inherited. Only creation with credentials returns a live `waba_id`.
// Profile reads and updates omit it. Sandbox creation can return a placeholder ID.
//
// ## Brand
//
// Include the optional `brand` field to create the brand for this profile at the
// same time. Cannot be used when `inherit_tcr_brand` is `true`.
//
// ## Payment Details
//
// `billing_model` defaults to `profile`. Explicit `profile` and
// `profile_and_organization` require `billing_contact` for validation. This legacy
// route does not save an invoice recipient or register a card. Omit
// `payment_details` and manage payment methods in the dashboard.
//
// Deprecated: deprecated
func (r *ProfileService) New(ctx context.Context, params ProfileNewParams, opts ...option.RequestOption) (res *APIResponseOfProfileDetail, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "v3/profiles"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// **Deprecated.** This endpoint is replaced by `/v3/sender-profiles` and will be
// removed in a future release. New integrations should use `/v3/sender-profiles`,
// which models a profile's markets, compliance, brand, campaigns and billing
// explicitly.
//
// Retrieves detailed information about a specific sender profile within an
// organization, including brand and KYC information if a brand has been
// configured.
//
// Deprecated: deprecated
func (r *ProfileService) Get(ctx context.Context, profileID string, query ProfileGetParams, opts ...option.RequestOption) (res *APIResponseOfProfileDetail, err error) {
	if !param.IsOmitted(query.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", query.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if profileID == "" {
		err = errors.New("missing required profileId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/profiles/%s", profileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// **Deprecated.** This endpoint is replaced by `/v3/sender-profiles` and will be
// removed in a future release. New integrations should use `/v3/sender-profiles`,
// which models a profile's markets, compliance, brand, campaigns and billing
// explicitly.
//
// Updates a profile's configuration and settings. Requires admin role in the
// organization: a signed-in admin, or an API key issued with the admin role.
// Supply at least one supported change. An SMS number can be changed on its own.
// Number transfers involve separate operations. If release or association fails,
// other profile edits may already be saved and the old number may have been
// released. Check assignments before retrying. Replace an existing US SMS sender
// with a US number. Without a US sender, a first non-US assignment adds a sender
// in that market and `sending_phone_number` stays null. Check
// `GET /v3/channels/sms` for market senders. A number being released cannot be the
// final sender on the other channel. A WhatsApp-only change cannot release a
// number used by SMS in any market, MMS or voice. Configure WhatsApp on the
// profile before assigning a WhatsApp number. Changing the number clears its old
// Meta phone number ID. The new number needs registration before it can send. An
// empty `sending_phone_number` releases the current US sender when paired with
// another supported edit. Empty input alone returns 400. Whitespace alone is
// ignored. Set `short_name` to `""` to clear it. Omission, null and
// whitespace-only input leave it unchanged.
//
// ## Brand Management
//
// Include the optional `brand` field to create or update the brand associated with
// this profile. The brand holds KYC and TCR compliance data (legal business info,
// contact details, messaging vertical). Once a brand has been submitted to TCR it
// cannot be modified. Setting `inherit_tcr_brand: true` and providing `brand` in
// the same request is not allowed.
//
// ## Payment Details
//
// Only `billing_model` changes billing. Switching to `profile` or
// `profile_and_organization` requires `billing_contact`. It is validated for
// compatibility but does not change the invoice recipient. A change of payer
// returns `400` while the current payer has a negative balance. Sandbox checks
// billing transitions only for an existing profile you administer in this
// organization, and does not check the payer's balance: a change it accepts can
// still return `400` live. A request with only `billing_contact` returns `400`. Do
// not send `payment_details`: this route does not register a card. Manage payment
// methods in the dashboard.
//
// ## Deprecated fields
//
// `sending_phone_number_profile_id` and `sending_whatsapp_number_profile_id` are
// **accepted and ignored**. Sender borrowing is gone: a profile cannot send from
// another profile's number, because two profiles behind one sender makes an
// inbound reply and a delivery receipt ambiguous about whose they are.
//
// Neither field counts as a change. Sending only retired fields returns `400`.
// Both read back as `null`.
//
// Give the profile a sender of its own instead — `POST /v3/channels/sms` or
// `POST /v3/channels/whatsapp`, sent with the `x-profile-id` header naming it.
//
// Deprecated: deprecated
func (r *ProfileService) Update(ctx context.Context, profileID string, params ProfileUpdateParams, opts ...option.RequestOption) (res *APIResponseOfProfileDetail, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if profileID == "" {
		err = errors.New("missing required profileId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/profiles/%s", profileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// **Deprecated.** This endpoint is replaced by `/v3/sender-profiles` and will be
// removed in a future release. New integrations should use `/v3/sender-profiles`,
// which models a profile's markets, compliance, brand, campaigns and billing
// explicitly.
//
// Retrieves all sender profiles within an organization, including brand
// information for each profile. Profiles represent different brands, departments,
// or use cases within an organization, each with their own messaging
// configuration. When authenticated as a specific sender profile, only that
// profile is returned.
//
// Deprecated: deprecated
func (r *ProfileService) List(ctx context.Context, query ProfileListParams, opts ...option.RequestOption) (res *APIResponseOfProfilesList, err error) {
	if !param.IsOmitted(query.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", query.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "v3/profiles"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// **Deprecated.** This endpoint is replaced by `/v3/sender-profiles` and will be
// removed in a future release. New integrations should use `/v3/sender-profiles`,
// which models a profile's markets, compliance, brand, campaigns and billing
// explicitly.
//
// Soft deletes a sender profile. The profile will be marked as deleted but data is
// retained. Resource cleanup is best effort. Numbers may remain assigned. WhatsApp
// deregistration is attempted only for the last live account using the number.
// Requires admin role in the organization: a signed-in admin, or an API key issued
// with the admin role.
//
// A number it holds that your WhatsApp Business Account still carries refuses the
// delete with a `409 CONFLICT_012`, and nothing is deleted: the number would
// return to our shared inventory while Meta still routes WhatsApp to it, and only
// you can take it off the account — deregister **and** delete it in WhatsApp
// Manager, then try again. A `409 CONFLICT_013` means the account could not be
// read, so we cannot tell.
//
// Deprecated: deprecated
func (r *ProfileService) Delete(ctx context.Context, profileID string, params ProfileDeleteParams, opts ...option.RequestOption) (err error) {
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if profileID == "" {
		err = errors.New("missing required profileId parameter")
		return err
	}
	path := fmt.Sprintf("v3/profiles/%s", profileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, params, nil, opts...)
	return err
}

// **Deprecated.** This endpoint is replaced by `/v3/sender-profiles` and will be
// removed in a future release. New integrations should use `/v3/sender-profiles`,
// which models a profile's markets, compliance, brand, campaigns and billing
// explicitly.
//
// Checks setup prerequisites in order. A failure returns 400 at that step; correct
// it and retry to check the remaining steps. An already onboarded profile that
// passes the initial checks returns 200. Otherwise a successful request returns
// 202 and starts background provisioning. Sent attempts to report the outcome to
// `webHookUrl`. A 202 does not guarantee activation or callback delivery.
//
// Requires admin role: a signed-in admin, or an API key issued with the admin
// role. The key can be the organization's or the profile's own, and its account
// must be an admin or owner of the profile, or of the organization it belongs to.
// The key a new profile is issued is a developer key and is refused.
//
// Live setup checks the following prerequisites. The last check applies only to
// profiles that still need onboarding. Sandbox returns a simulated 202 after
// access checks and skips provisioning.
//
//   - Profile must have a name, short name, and description (short name max 50
//     characters, description max 5000)
//   - webHookUrl must be supplied on the request
//   - A KYC form submission is required
//   - A brand is required, either on the profile or inherited from the parent
//     organization
//   - TCR applications must have at least one campaign, own or inherited
//   - Main destinations outside the US must satisfy the applicable document groups
//   - TCR applications must state whether they inherit the organization's TCR brand
//     and campaign
//
// Outcome:
//
//   - Successful onboarding sets the profile's public status to `approved`. Check
//     the brand, campaigns and channels separately for registration and
//     availability.
//   - A profile can complete setup without WhatsApp.
//   - If the callback does not arrive, read the profile before retrying. A failed
//     attempt can leave some setup steps complete.
//
// Deprecated: deprecated
func (r *ProfileService) Complete(ctx context.Context, profileID string, params ProfileCompleteParams, opts ...option.RequestOption) (res *APIResponseOfProfileCompletionResult, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XProfileID) {
		opts = append(opts, option.WithHeader("x-profile-id", fmt.Sprintf("%v", params.XProfileID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if profileID == "" {
		err = errors.New("missing required profileId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/profiles/%s/complete", profileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfProfileCompletionResult struct {
	// Response when a profile is already in the completed state and no further action
	// is taken.
	Data ProfileCompletionResult `json:"data" api:"nullable"`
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
func (r APIResponseOfProfileCompletionResult) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfProfileCompletionResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfProfileDetail struct {
	// Detailed profile response for v3 API
	Data ProfileDetail `json:"data" api:"nullable"`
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
func (r APIResponseOfProfileDetail) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfProfileDetail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standard API response envelope for all v3 endpoints
type APIResponseOfProfilesList struct {
	// The profiles in the organization.
	Data ProfilesList `json:"data" api:"nullable"`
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
func (r APIResponseOfProfilesList) RawJSON() string { return r.JSON.raw }
func (r *APIResponseOfProfilesList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Billing contact info returned in profile responses
type BillingContact struct {
	Address string `json:"address" api:"nullable"`
	Email   string `json:"email" api:"nullable"`
	Name    string `json:"name" api:"nullable"`
	Phone   string `json:"phone" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Email       respjson.Field
		Name        respjson.Field
		Phone       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BillingContact) RawJSON() string { return r.JSON.raw }
func (r *BillingContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Legacy contact validated on explicit profile billing selections at creation and
// on switches to profile billing. Supplying a contact does not update invoice
// delivery.
//
// The properties Email, Name are required.
type BillingContactInfoParam struct {
	// Required for validation. This legacy field does not change the invoice
	// recipient.
	Email string `json:"email" api:"required" format:"email"`
	// Full name of the billing contact or company (required)
	Name string `json:"name" api:"required"`
	// Billing address (optional). Free-form text including street, city, state, postal
	// code, and country.
	Address param.Opt[string] `json:"address,omitzero"`
	// Phone number for the billing contact (optional)
	Phone param.Opt[string] `json:"phone,omitzero"`
	paramObj
}

func (r BillingContactInfoParam) MarshalJSON() (data []byte, err error) {
	type shadow BillingContactInfoParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BillingContactInfoParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandBusiness struct {
	// City
	City string `json:"city" api:"nullable"`
	// Country code (e.g., US, CA)
	Country string `json:"country" api:"nullable"`
	// Country where the business is registered
	CountryOfRegistration string `json:"country_of_registration" api:"nullable"`
	// Business entity type
	EntityType string `json:"entity_type" api:"nullable"`
	// Legal business name
	LegalName string `json:"legal_name" api:"nullable"`
	// Postal/ZIP code
	PostalCode string `json:"postal_code" api:"nullable"`
	// State/province code
	State string `json:"state" api:"nullable"`
	// Street address
	Street string `json:"street" api:"nullable"`
	// Tax ID/EIN number
	TaxID string `json:"tax_id" api:"nullable"`
	// Type of tax ID (e.g., us_ein, ca_bn)
	TaxIDType string `json:"tax_id_type" api:"nullable"`
	// Business website URL
	URL string `json:"url" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City                  respjson.Field
		Country               respjson.Field
		CountryOfRegistration respjson.Field
		EntityType            respjson.Field
		LegalName             respjson.Field
		PostalCode            respjson.Field
		State                 respjson.Field
		Street                respjson.Field
		TaxID                 respjson.Field
		TaxIDType             respjson.Field
		URL                   respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandBusiness) RawJSON() string { return r.JSON.raw }
func (r *BrandBusiness) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Business details and address for brand KYC
type BrandBusinessInfoParam struct {
	// City
	City param.Opt[string] `json:"city,omitzero"`
	// Country code (e.g., US, CA)
	Country param.Opt[string] `json:"country,omitzero"`
	// Country where the business is registered
	CountryOfRegistration param.Opt[string] `json:"countryOfRegistration,omitzero"`
	// Legal business name
	LegalName param.Opt[string] `json:"legalName,omitzero"`
	// Postal/ZIP code
	PostalCode param.Opt[string] `json:"postalCode,omitzero"`
	// State/province code
	State param.Opt[string] `json:"state,omitzero"`
	// Street address
	Street param.Opt[string] `json:"street,omitzero"`
	// Tax ID/EIN number
	TaxID param.Opt[string] `json:"taxId,omitzero"`
	// Type of tax ID (e.g., us_ein, ca_bn)
	TaxIDType param.Opt[string] `json:"taxIdType,omitzero"`
	// Business website URL
	URL param.Opt[string] `json:"url,omitzero" format:"uri"`
	// Any of "PRIVATE_PROFIT", "PUBLIC_PROFIT", "NON_PROFIT", "SOLE_PROPRIETOR",
	// "GOVERNMENT".
	EntityType EntityType `json:"entityType,omitzero"`
	paramObj
}

func (r BrandBusinessInfoParam) MarshalJSON() (data []byte, err error) {
	type shadow BrandBusinessInfoParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandBusinessInfoParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandCompliance struct {
	// Any of "BASIC_ACCOUNT", "MEDIUM_ACCOUNT", "LARGE_ACCOUNT", "SMALL_ACCOUNT",
	// "KEY_ACCOUNT".
	BrandRelationship TcrBrandRelationship `json:"brand_relationship" api:"nullable"`
	// List of destination countries for messaging
	DestinationCountries []DestinationCountry `json:"destination_countries"`
	// Whether this is a TCR (Campaign Registry) application
	IsTcrApplication bool `json:"is_tcr_application"`
	// Additional notes about the business or use case
	Notes string `json:"notes" api:"nullable"`
	// Phone number prefix for messaging (e.g., "+1")
	PhoneNumberPrefix string `json:"phone_number_prefix" api:"nullable"`
	// Always null. The brand's free-text primary use case is no longer stored: it
	// reached neither TCR nor any decision, and its column is dropped with no
	// backfill, because the values were prose and the typed equivalent is the
	// campaign's MessagingUseCaseUS.
	//
	// Retained so existing v3 clients reading primary_use_case keep deserializing.
	// Unlike the profile sharing flags, which can answer false truthfully, there is no
	// value to report here — the field is present and empty rather than present and
	// wrong.
	//
	// Deprecated: deprecated
	PrimaryUseCase string `json:"primary_use_case" api:"nullable"`
	// Any of "PROFESSIONAL", "REAL_ESTATE", "HEALTHCARE", "HUMAN_RESOURCES", "ENERGY",
	// "ENTERTAINMENT", "RETAIL", "TRANSPORTATION", "AGRICULTURE", "INSURANCE",
	// "POSTAL", "EDUCATION", "HOSPITALITY", "FINANCIAL", "POLITICAL", "GAMBLING",
	// "LEGAL", "CONSTRUCTION", "NGO", "MANUFACTURING", "GOVERNMENT", "TECHNOLOGY",
	// "COMMUNICATION".
	Vertical TcrVertical `json:"vertical" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BrandRelationship    respjson.Field
		DestinationCountries respjson.Field
		IsTcrApplication     respjson.Field
		Notes                respjson.Field
		PhoneNumberPrefix    respjson.Field
		PrimaryUseCase       respjson.Field
		Vertical             respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandCompliance) RawJSON() string { return r.JSON.raw }
func (r *BrandCompliance) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Compliance and TCR information for brand registration
//
// The properties BrandRelationship, Vertical are required.
type BrandComplianceInfoParam struct {
	// Any of "BASIC_ACCOUNT", "MEDIUM_ACCOUNT", "LARGE_ACCOUNT", "SMALL_ACCOUNT",
	// "KEY_ACCOUNT".
	BrandRelationship TcrBrandRelationship `json:"brandRelationship,omitzero" api:"required"`
	// Any of "PROFESSIONAL", "REAL_ESTATE", "HEALTHCARE", "HUMAN_RESOURCES", "ENERGY",
	// "ENTERTAINMENT", "RETAIL", "TRANSPORTATION", "AGRICULTURE", "INSURANCE",
	// "POSTAL", "EDUCATION", "HOSPITALITY", "FINANCIAL", "POLITICAL", "GAMBLING",
	// "LEGAL", "CONSTRUCTION", "NGO", "MANUFACTURING", "GOVERNMENT", "TECHNOLOGY",
	// "COMMUNICATION".
	Vertical TcrVertical `json:"vertical,omitzero" api:"required"`
	// Whether this is a TCR (Campaign Registry) application
	IsTcrApplication param.Opt[bool] `json:"isTcrApplication,omitzero"`
	// Additional notes about the business or use case
	Notes param.Opt[string] `json:"notes,omitzero"`
	// Phone number prefix for messaging (e.g., "+1")
	PhoneNumberPrefix param.Opt[string] `json:"phoneNumberPrefix,omitzero"`
	// List of destination countries for messaging
	DestinationCountries []DestinationCountryParam `json:"destinationCountries,omitzero"`
	paramObj
}

func (r BrandComplianceInfoParam) MarshalJSON() (data []byte, err error) {
	type shadow BrandComplianceInfoParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandComplianceInfoParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandContact struct {
	// Business/brand name
	BusinessName string `json:"business_name" api:"nullable"`
	// Contact email address
	Email string `json:"email" api:"nullable"`
	// Primary contact name
	Name string `json:"name"`
	// Contact phone as submitted. No specific format is enforced.
	Phone string `json:"phone" api:"nullable"`
	// Contact phone country code (e.g., "1" for US)
	PhoneCountryCode string `json:"phone_country_code" api:"nullable"`
	// Contact's role in the business
	Role string `json:"role" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BusinessName     respjson.Field
		Email            respjson.Field
		Name             respjson.Field
		Phone            respjson.Field
		PhoneCountryCode respjson.Field
		Role             respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandContact) RawJSON() string { return r.JSON.raw }
func (r *BrandContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Contact information for brand KYC
//
// The property Name is required.
type BrandContactInfoParam struct {
	// Primary contact name (required)
	Name string `json:"name" api:"required"`
	// Business/brand name
	BusinessName param.Opt[string] `json:"businessName,omitzero"`
	// Contact email address
	Email param.Opt[string] `json:"email,omitzero" format:"email"`
	// Contact phone number in E.164 format
	Phone param.Opt[string] `json:"phone,omitzero"`
	// Contact phone country code (e.g., "1" for US)
	PhoneCountryCode param.Opt[string] `json:"phoneCountryCode,omitzero"`
	// Contact's role in the business
	Role param.Opt[string] `json:"role,omitzero"`
	paramObj
}

func (r BrandContactInfoParam) MarshalJSON() (data []byte, err error) {
	type shadow BrandContactInfoParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandContactInfoParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Brand response with nested contact, business, and compliance sections — mirrors
// the request structure.
type BrandWithKYC struct {
	// Unique identifier for the brand
	ID string `json:"id" format:"uuid"`
	// Business details and address information
	Business BrandBusiness `json:"business" api:"nullable"`
	// Compliance and TCR-related information
	Compliance BrandCompliance `json:"compliance" api:"nullable"`
	// Contact information for the brand
	Contact BrandContact `json:"contact" api:"nullable"`
	// When the brand was created
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// Deprecated and scheduled for removal. Identifies the Campaign Service Provider
	// that registered the brand, which is Sent, so the value is the same for every
	// brand and every account. Nothing on your side can act on it and there is no
	// replacement. Stop reading it.
	//
	// Deprecated: deprecated
	CspID string `json:"csp_id" api:"nullable"`
	// Any of "SELF_DECLARED", "UNVERIFIED", "VERIFIED", "VETTED_VERIFIED".
	IdentityStatus TcrBrandIdentityStatus `json:"identity_status" api:"nullable"`
	// Whether this brand is inherited from the parent organization
	IsInherited bool `json:"is_inherited"`
	// Any of "ACTIVE", "INACTIVE", "SUSPENDED".
	Status TcrBrandStatus `json:"status" api:"nullable"`
	// When the brand was submitted to TCR
	SubmittedAt time.Time `json:"submitted_at" api:"nullable" format:"date-time"`
	// Whether this brand has been submitted to TCR
	SubmittedToTcr bool `json:"submitted_to_tcr"`
	// TCR brand ID (populated after TCR submission)
	TcrBrandID string `json:"tcr_brand_id" api:"nullable"`
	// Universal EIN from TCR
	UniversalEin string `json:"universal_ein" api:"nullable"`
	// When the brand was last updated
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		Business       respjson.Field
		Compliance     respjson.Field
		Contact        respjson.Field
		CreatedAt      respjson.Field
		CspID          respjson.Field
		IdentityStatus respjson.Field
		IsInherited    respjson.Field
		Status         respjson.Field
		SubmittedAt    respjson.Field
		SubmittedToTcr respjson.Field
		TcrBrandID     respjson.Field
		UniversalEin   respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandWithKYC) RawJSON() string { return r.JSON.raw }
func (r *BrandWithKYC) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Brand and KYC data grouped into contact, business, and compliance sections
//
// The properties Compliance, Contact are required.
type BrandsBrandDataParam struct {
	// Compliance and TCR information for brand registration
	Compliance BrandComplianceInfoParam `json:"compliance,omitzero" api:"required"`
	// Contact information for brand KYC
	Contact BrandContactInfoParam `json:"contact,omitzero" api:"required"`
	// Business details and address for brand KYC
	Business BrandBusinessInfoParam `json:"business,omitzero"`
	paramObj
}

func (r BrandsBrandDataParam) MarshalJSON() (data []byte, err error) {
	type shadow BrandsBrandDataParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandsBrandDataParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationCountry struct {
	ID     string `json:"id"`
	IsMain bool   `json:"isMain"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		IsMain      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationCountry) RawJSON() string { return r.JSON.raw }
func (r *DestinationCountry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this DestinationCountry to a DestinationCountryParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// DestinationCountryParam.Overrides()
func (r DestinationCountry) ToParam() DestinationCountryParam {
	return param.Override[DestinationCountryParam](json.RawMessage(r.RawJSON()))
}

type DestinationCountryParam struct {
	ID     param.Opt[string] `json:"id,omitzero"`
	IsMain param.Opt[bool]   `json:"isMain,omitzero"`
	paramObj
}

func (r DestinationCountryParam) MarshalJSON() (data []byte, err error) {
	type shadow DestinationCountryParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DestinationCountryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EntityType string

const (
	EntityTypePrivateProfit  EntityType = "PRIVATE_PROFIT"
	EntityTypePublicProfit   EntityType = "PUBLIC_PROFIT"
	EntityTypeNonProfit      EntityType = "NON_PROFIT"
	EntityTypeSoleProprietor EntityType = "SOLE_PROPRIETOR"
	EntityTypeGovernment     EntityType = "GOVERNMENT"
)

// The properties CardNumber, Cvc, Expiry, ZipCode are required.
type PaymentDetailsParam struct {
	// Card number (digits only, 13–19 characters)
	CardNumber string `json:"card_number" api:"required"`
	// Card security code (3–4 digits)
	Cvc string `json:"cvc" api:"required"`
	// Card expiry date in MM/YY format (e.g. "09/27")
	Expiry string `json:"expiry" api:"required"`
	// Billing ZIP / postal code associated with the card
	ZipCode string `json:"zip_code" api:"required"`
	paramObj
}

func (r PaymentDetailsParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentDetailsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentDetailsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response when a profile is already in the completed state and no further action
// is taken.
type ProfileCompletionResult struct {
	// Human-readable message describing the result.
	Message string `json:"message"`
	// An already onboarded profile returns 200 with status approved. New background
	// work returns a separate 202 response.
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProfileCompletionResult) RawJSON() string { return r.JSON.raw }
func (r *ProfileCompletionResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Detailed profile response for v3 API
type ProfileDetail struct {
	// Profile unique identifier
	ID string `json:"id" format:"uuid"`
	// Always false. A profile no longer shares contacts with sibling profiles — it
	// sees only what it owns. Retained so existing v3 clients reading
	// allow_contact_sharing keep deserializing; it carries no information.
	//
	// Deprecated: deprecated
	AllowContactSharing bool `json:"allow_contact_sharing" api:"nullable"`
	// Whether number changes are allowed during onboarding. Populated on writes only.
	AllowNumberChangeDuringOnboarding bool `json:"allow_number_change_during_onboarding" api:"nullable"`
	// Always false. A profile no longer shares templates with sibling profiles.
	// Retained so existing v3 clients reading allow_template_sharing keep
	// deserializing; it carries no information.
	//
	// Deprecated: deprecated
	AllowTemplateSharing bool `json:"allow_template_sharing" api:"nullable"`
	// Billing contact info returned in profile responses
	BillingContact BillingContact `json:"billing_contact" api:"nullable"`
	// Billing model: profile, organization, or profile_and_organization
	BillingModel string `json:"billing_model"`
	// Brand response with nested contact, business, and compliance sections — mirrors
	// the request structure.
	Brand BrandWithKYC `json:"brand" api:"nullable"`
	// When the profile was created
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// Profile description
	Description string `json:"description" api:"nullable"`
	// Profile email (inherited from organization)
	Email string `json:"email" api:"nullable"`
	// Profile icon URL
	Icon string `json:"icon" api:"nullable"`
	// Always false. A profile no longer inherits its organization's contacts. Retained
	// so existing v3 clients reading inherit_contacts keep deserializing; it carries
	// no information.
	//
	// Deprecated: deprecated
	InheritContacts bool `json:"inherit_contacts" api:"nullable"`
	// Whether this profile inherits TCR brand from the organization
	InheritTcrBrand bool `json:"inherit_tcr_brand"`
	// Whether this profile inherits TCR campaign from the organization
	InheritTcrCampaign bool `json:"inherit_tcr_campaign"`
	// Always false. A profile no longer inherits its organization's templates.
	// Retained so existing v3 clients reading inherit_templates keep deserializing; it
	// carries no information.
	//
	// Deprecated: deprecated
	InheritTemplates bool `json:"inherit_templates" api:"nullable"`
	// Profile name
	Name string `json:"name"`
	// Parent organization ID
	OrganizationID string `json:"organization_id" api:"nullable" format:"uuid"`
	// SMS number when available on create or update. Unset on list and detail reads.
	SendingPhoneNumber string `json:"sending_phone_number" api:"nullable"`
	// Deprecated. Always null. Sender borrowing is gone: a profile no longer points at
	// another profile for its SMS sender, and every profile owns the sender it sends
	// from.
	//
	// Kept on the wire, and never populated, because those are two different promises.
	// Removing the key changes the response's shape — a generated client loses the
	// property and stops compiling on the next regenerate, for a value that is now
	// null for every profile in existence. Keeping it null costs a key and breaks
	// nobody, and null is the honest answer rather than a placeholder: there is no
	// borrowing left to report.
	//
	// Nothing could populate it. Migration 260813161500 dropped the column and copied
	// each borrower its own channel-provider row; its Down() says outright that the
	// borrower-to-lender pairing is not recoverable. The only surviving trace is a
	// notes string on the copied row.
	//
	// Deprecated: deprecated
	SendingPhoneNumberProfileID string `json:"sending_phone_number_profile_id" api:"nullable" format:"uuid"`
	// Deprecated: deprecated
	SendingWhatsappNumberProfileID string `json:"sending_whatsapp_number_profile_id" api:"nullable" format:"uuid"`
	// Profile short name/abbreviation. 3–11 characters: letters, numbers, and spaces
	// only, with at least one letter.
	ShortName string `json:"short_name" api:"nullable"`
	// Profile setup status: incomplete, processing, pending_review or approved.
	Status string `json:"status"`
	// When the profile was last updated
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// WhatsApp Business Account ID on live creation with supplied credentials. Unset
	// on reads and updates.
	WabaID string `json:"waba_id" api:"nullable"`
	// WhatsApp number when available on create or update. Unset on list and detail
	// reads.
	WhatsappPhoneNumber string `json:"whatsapp_phone_number" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                                respjson.Field
		AllowContactSharing               respjson.Field
		AllowNumberChangeDuringOnboarding respjson.Field
		AllowTemplateSharing              respjson.Field
		BillingContact                    respjson.Field
		BillingModel                      respjson.Field
		Brand                             respjson.Field
		CreatedAt                         respjson.Field
		Description                       respjson.Field
		Email                             respjson.Field
		Icon                              respjson.Field
		InheritContacts                   respjson.Field
		InheritTcrBrand                   respjson.Field
		InheritTcrCampaign                respjson.Field
		InheritTemplates                  respjson.Field
		Name                              respjson.Field
		OrganizationID                    respjson.Field
		SendingPhoneNumber                respjson.Field
		SendingPhoneNumberProfileID       respjson.Field
		SendingWhatsappNumberProfileID    respjson.Field
		ShortName                         respjson.Field
		Status                            respjson.Field
		UpdatedAt                         respjson.Field
		WabaID                            respjson.Field
		WhatsappPhoneNumber               respjson.Field
		ExtraFields                       map[string]respjson.Field
		raw                               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProfileDetail) RawJSON() string { return r.JSON.raw }
func (r *ProfileDetail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The profiles in the organization.
type ProfilesList struct {
	// Pagination metadata for list responses
	Pagination PaginationMeta `json:"pagination"`
	// The profiles on this page.
	Profiles []ProfileDetail `json:"profiles"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pagination  respjson.Field
		Profiles    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProfilesList) RawJSON() string { return r.JSON.raw }
func (r *ProfilesList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TcrBrandIdentityStatus string

const (
	TcrBrandIdentityStatusSelfDeclared   TcrBrandIdentityStatus = "SELF_DECLARED"
	TcrBrandIdentityStatusUnverified     TcrBrandIdentityStatus = "UNVERIFIED"
	TcrBrandIdentityStatusVerified       TcrBrandIdentityStatus = "VERIFIED"
	TcrBrandIdentityStatusVettedVerified TcrBrandIdentityStatus = "VETTED_VERIFIED"
)

type TcrBrandRelationship string

const (
	TcrBrandRelationshipBasicAccount  TcrBrandRelationship = "BASIC_ACCOUNT"
	TcrBrandRelationshipMediumAccount TcrBrandRelationship = "MEDIUM_ACCOUNT"
	TcrBrandRelationshipLargeAccount  TcrBrandRelationship = "LARGE_ACCOUNT"
	TcrBrandRelationshipSmallAccount  TcrBrandRelationship = "SMALL_ACCOUNT"
	TcrBrandRelationshipKeyAccount    TcrBrandRelationship = "KEY_ACCOUNT"
)

type TcrBrandStatus string

const (
	TcrBrandStatusActive    TcrBrandStatus = "ACTIVE"
	TcrBrandStatusInactive  TcrBrandStatus = "INACTIVE"
	TcrBrandStatusSuspended TcrBrandStatus = "SUSPENDED"
)

type TcrCampaignStatus string

const (
	TcrCampaignStatusSentCreated TcrCampaignStatus = "SENT_CREATED"
	TcrCampaignStatusActive      TcrCampaignStatus = "ACTIVE"
	TcrCampaignStatusExpired     TcrCampaignStatus = "EXPIRED"
)

type TcrVertical string

const (
	TcrVerticalProfessional   TcrVertical = "PROFESSIONAL"
	TcrVerticalRealEstate     TcrVertical = "REAL_ESTATE"
	TcrVerticalHealthcare     TcrVertical = "HEALTHCARE"
	TcrVerticalHumanResources TcrVertical = "HUMAN_RESOURCES"
	TcrVerticalEnergy         TcrVertical = "ENERGY"
	TcrVerticalEntertainment  TcrVertical = "ENTERTAINMENT"
	TcrVerticalRetail         TcrVertical = "RETAIL"
	TcrVerticalTransportation TcrVertical = "TRANSPORTATION"
	TcrVerticalAgriculture    TcrVertical = "AGRICULTURE"
	TcrVerticalInsurance      TcrVertical = "INSURANCE"
	TcrVerticalPostal         TcrVertical = "POSTAL"
	TcrVerticalEducation      TcrVertical = "EDUCATION"
	TcrVerticalHospitality    TcrVertical = "HOSPITALITY"
	TcrVerticalFinancial      TcrVertical = "FINANCIAL"
	TcrVerticalPolitical      TcrVertical = "POLITICAL"
	TcrVerticalGambling       TcrVertical = "GAMBLING"
	TcrVerticalLegal          TcrVertical = "LEGAL"
	TcrVerticalConstruction   TcrVertical = "CONSTRUCTION"
	TcrVerticalNgo            TcrVertical = "NGO"
	TcrVerticalManufacturing  TcrVertical = "MANUFACTURING"
	TcrVerticalGovernment     TcrVertical = "GOVERNMENT"
	TcrVerticalTechnology     TcrVertical = "TECHNOLOGY"
	TcrVerticalCommunication  TcrVertical = "COMMUNICATION"
)

type ProfileNewParams struct {
	// Deprecated. Accepted and ignored. Contact and template sharing between sender
	// profiles is gone — a profile sees only what it owns, and the organization still
	// sees all of its profiles' contacts and templates through read-time widening. The
	// four columns behind these flags were dropped by M260720120000.
	//
	// Bound rather than dropped so the properties survive on the wire and in a
	// generated client: an SDK that assigns them keeps compiling, which is the
	// compatibility this exists for. Deliberately not refused either — a 400 would
	// break an integration that is otherwise working, and the capability they ask for
	// is gone either way. Same rule as SendingPhoneNumberProfileId.
	//
	// The read is what makes this survivable: every profile reports all four as false,
	// so a caller that checks its own write can see it did not take. Requests carrying
	// one are logged, so we can tell when nobody sends them any more and the fields
	// can go for real.
	AllowContactSharing  param.Opt[bool] `json:"allow_contact_sharing,omitzero"`
	AllowTemplateSharing param.Opt[bool] `json:"allow_template_sharing,omitzero"`
	// Omission defaults to profile without requiring billing_contact. Explicit profile
	// or profile_and_organization requires billing_contact. Use organization for
	// organization billing.
	BillingModel param.Opt[string] `json:"billing_model,omitzero"`
	// Profile description (optional)
	Description param.Opt[string] `json:"description,omitzero"`
	// HTTP or HTTPS icon URL. On PATCH, an empty string clears it.
	Icon            param.Opt[string] `json:"icon,omitzero"`
	InheritContacts param.Opt[bool]   `json:"inherit_contacts,omitzero"`
	// Whether this profile inherits TCR brand from organization (default: false)
	InheritTcrBrand param.Opt[bool] `json:"inherit_tcr_brand,omitzero"`
	// Whether this profile inherits TCR campaign from organization (default: false)
	InheritTcrCampaign param.Opt[bool] `json:"inherit_tcr_campaign,omitzero"`
	InheritTemplates   param.Opt[bool] `json:"inherit_templates,omitzero"`
	// Profile short name/abbreviation (optional). Must be 3–11 characters, contain
	// only letters, numbers, and spaces, and include at least one letter. Example:
	// "SALES", "Mkt 2", "Support1".
	ShortName param.Opt[string] `json:"short_name,omitzero"`
	// Profile name (required)
	Name param.Opt[string] `json:"name,omitzero"`
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox        param.Opt[bool]   `json:"sandbox,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID     param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	// Direct WhatsApp Business Account credentials for a profile. An omitted account
	// leaves WhatsApp unconfigured; it is never inherited. Credentials must be
	// obtained from Meta Business Manager by creating a System User with
	// whatsapp_business_messaging and whatsapp_business_management scopes.
	WhatsappBusinessAccount ProfileNewParamsWhatsappBusinessAccount `json:"whatsapp_business_account,omitzero"`
	// Legacy contact validated on explicit profile billing selections at creation and
	// on switches to profile billing. Supplying a contact does not update invoice
	// delivery.
	BillingContact BillingContactInfoParam `json:"billing_contact,omitzero"`
	// Brand and KYC data grouped into contact, business, and compliance sections
	Brand BrandsBrandDataParam `json:"brand,omitzero"`
	// Deprecated. Omit this field. No card is registered or forwarded to a payment
	// processor.
	PaymentDetails PaymentDetailsParam `json:"payment_details,omitzero"`
	paramObj
}

func (r ProfileNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ProfileNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProfileNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Direct WhatsApp Business Account credentials for a profile. An omitted account
// leaves WhatsApp unconfigured; it is never inherited. Credentials must be
// obtained from Meta Business Manager by creating a System User with
// whatsapp_business_messaging and whatsapp_business_management scopes.
//
// The properties AccessToken, WabaID are required.
type ProfileNewParamsWhatsappBusinessAccount struct {
	// System User access token with whatsapp_business_messaging and
	// whatsapp_business_management permissions. This value is stored securely and
	// never returned in API responses.
	AccessToken string `json:"access_token" api:"required"`
	// WhatsApp Business Account ID from Meta Business Manager
	WabaID string `json:"waba_id" api:"required"`
	// Phone Number ID of an existing number already registered under this WABA in Meta
	// Business Manager. Optional — when omitted, a number will be provisioned from our
	// pool and registered in the WABA during the onboarding flow. When provided, the
	// number must already exist in the WABA.
	PhoneNumberID param.Opt[string] `json:"phone_number_id,omitzero"`
	paramObj
}

func (r ProfileNewParamsWhatsappBusinessAccount) MarshalJSON() (data []byte, err error) {
	type shadow ProfileNewParamsWhatsappBusinessAccount
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProfileNewParamsWhatsappBusinessAccount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProfileGetParams struct {
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

type ProfileUpdateParams struct {
	// Deprecated. Accepted and ignored. Contact and template sharing between sender
	// profiles is gone — a profile sees only what it owns, and the organization still
	// sees all of its profiles' contacts and templates through read-time widening. The
	// four columns behind these flags were dropped by M260720120000.
	//
	// Retired the same way as SendingPhoneNumberProfileId, and for the same reason:
	// the properties stay bound so an SDK that assigns them keeps compiling, and a 400
	// would break a working integration over a capability that is gone regardless.
	// Every profile reports all four as false, so a caller that checks its own write
	// can see it did not take.
	AllowContactSharing param.Opt[bool] `json:"allow_contact_sharing,omitzero"`
	// Whether number changes are allowed during onboarding (optional)
	AllowNumberChangeDuringOnboarding param.Opt[bool] `json:"allow_number_change_during_onboarding,omitzero"`
	AllowTemplateSharing              param.Opt[bool] `json:"allow_template_sharing,omitzero"`
	// Billing model: profile, organization, or profile_and_organization (optional).
	// Switching to either profile billing model requires billing_contact.
	//
	//   - "organization": the organization's billing details are used; no profile-level
	//     billing info needed.
	//   - "profile": the profile is billed independently.
	//   - "profile_and_organization": the profile is billed first with the organization
	//     as fallback.
	BillingModel param.Opt[string] `json:"billing_model,omitzero"`
	// Profile description (optional)
	Description param.Opt[string] `json:"description,omitzero"`
	// HTTP or HTTPS icon URL. On PATCH, an empty string clears it.
	Icon            param.Opt[string] `json:"icon,omitzero"`
	InheritContacts param.Opt[bool]   `json:"inherit_contacts,omitzero"`
	// Whether this profile inherits TCR brand from organization (optional)
	InheritTcrBrand param.Opt[bool] `json:"inherit_tcr_brand,omitzero"`
	// Whether this profile inherits TCR campaign from organization (optional)
	InheritTcrCampaign param.Opt[bool] `json:"inherit_tcr_campaign,omitzero"`
	InheritTemplates   param.Opt[bool] `json:"inherit_templates,omitzero"`
	// Profile name (optional)
	Name param.Opt[string] `json:"name,omitzero"`
	// Direct phone number for SMS sending (optional). Replace a US sender with another
	// US number. With no US sender, a first non-US assignment appears in GET
	// /v3/channels/sms and leaves the profile's US sending_phone_number null. An empty
	// string alongside another supported edit releases the current US sender. Empty
	// input alone returns 400. Omission, null and whitespace leave the number
	// unchanged.
	SendingPhoneNumber param.Opt[string] `json:"sending_phone_number,omitzero"`
	// Deprecated. Accepted and ignored. Sender borrowing is gone: a profile cannot
	// send from another profile's SMS number. This field reads back as null. A request
	// with only retired fields returns 400.
	//
	// Give the profile a sender of its own instead: POST /v3/channels/sms with the
	// x-profile-id header naming it.
	SendingPhoneNumberProfileID    param.Opt[string] `json:"sending_phone_number_profile_id,omitzero" format:"uuid"`
	SendingWhatsappNumberProfileID param.Opt[string] `json:"sending_whatsapp_number_profile_id,omitzero" format:"uuid"`
	// Set to an empty string to clear. Omit or send null to leave unchanged. A new
	// name must be 3–11 ASCII letters, digits and spaces, including at least one
	// letter. Whitespace alone is ignored.
	ShortName param.Opt[string] `json:"short_name,omitzero"`
	// Direct phone number for WhatsApp sending (optional). An empty string clears it.
	// The profile changes after the inventory transfer succeeds. A replacement needs
	// its own Meta registration before it can send.
	WhatsappPhoneNumber param.Opt[string] `json:"whatsapp_phone_number,omitzero"`
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox        param.Opt[bool]   `json:"sandbox,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID     param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	// Legacy contact validated on explicit profile billing selections at creation and
	// on switches to profile billing. Supplying a contact does not update invoice
	// delivery.
	BillingContact BillingContactInfoParam `json:"billing_contact,omitzero"`
	// Brand and KYC data grouped into contact, business, and compliance sections
	Brand BrandsBrandDataParam `json:"brand,omitzero"`
	// Deprecated. Omit this field. No card is registered or forwarded to a payment
	// processor.
	PaymentDetails PaymentDetailsParam `json:"payment_details,omitzero"`
	paramObj
}

func (r ProfileUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ProfileUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProfileUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProfileListParams struct {
	XProfileID param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

type ProfileDeleteParams struct {
	XProfileID      param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	MutationRequest MutationRequestParam
	paramObj
}

func (r ProfileDeleteParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.MutationRequest)
}
func (r *ProfileDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProfileCompleteParams struct {
	// Public HTTPS callback. Local and private destinations, numeric host shortcuts
	// and restricted ports are rejected.
	WebHookURL string `json:"webHookUrl" api:"required" format:"uri"`
	// Set to true to simulate this change. Validation can read live data. Rate limits
	// and replay handling still apply.
	Sandbox        param.Opt[bool]   `json:"sandbox,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XProfileID     param.Opt[string] `header:"x-profile-id,omitzero" format:"uuid" json:"-"`
	paramObj
}

func (r ProfileCompleteParams) MarshalJSON() (data []byte, err error) {
	type shadow ProfileCompleteParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProfileCompleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
