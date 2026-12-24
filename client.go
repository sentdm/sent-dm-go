// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package sentdm

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/sentdm/sent-dm-go/internal/requestconfig"
	"github.com/sentdm/sent-dm-go/option"
)

// Client creates a struct with services and top level methods that help with
// interacting with the Sent API. You should not instantiate this client directly,
// and instead use the [NewClient] method instead.
type Client struct {
	Options []option.RequestOption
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
	Webhooks WebhookService
	// The people who can sign in to your organization, and what each may do.
	//
	// Users are dashboard access and nothing else — they do not send, and removing one
	// does not affect traffic. An API key is not a user: it belongs to the
	// organization or to a sender profile, so revoking a person's access leaves your
	// integration running.
	Users UserService
	// Reusable message bodies with named variables.
	//
	// A template is substituted at send time from the values you pass, so the copy
	// lives here rather than in your application. WhatsApp templates additionally need
	// Meta's approval before they can be sent, and a template's channel status reports
	// where that stands — an approved SMS template and an unapproved WhatsApp one are
	// the same template in two states.
	Templates TemplateService
	// **Deprecated — use Sender Profiles.**
	//
	// The original profile resource, kept because it has live callers. It still works,
	// and its replacement is `/v3/sender-profiles`, which takes the identity and the
	// campaign in one call instead of across three.
	//
	// New integrations should not start here.
	Profiles ProfileService
	// Your customers, each sending as itself.
	//
	// A sender profile is a tenant of yours: it has its own API key, its own balance,
	// and can have its own identity and senders — so your customers send under their
	// own brand and never see Sent. Depth is one; a profile cannot create profiles.
	//
	// **Everything is inherited unless the profile owns it.** `{ "name": "…" }` alone
	// gives you a usable profile immediately, running on your identity, your inbox and
	// your billing. Supply a capability's fields and the profile owns that one
	// instead.
	//
	// **A sender is the exception.** A brand and a campaign can be inherited; a number
	// cannot. A profile either has a sender of its own or reaches only the countries
	// Sent runs a shared route for, and the US is not one of them.
	//
	// To act for a profile on any other resource, send `x-profile-id` with your
	// organization key rather than looking for a parallel set of endpoints.
	SenderProfiles SenderProfileService
	// What a phone number actually is, before you send to it.
	//
	// A lookup returns the number's country, line type and carrier, which is what
	// decides whether it is reachable on a channel and what it costs. Worth doing on
	// import rather than on send: a landline in a contact list is a message that can
	// never be delivered.
	Numbers NumberService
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
	Messages MessageService
	// The people you message, and their channel identities.
	//
	// A contact holds one identity per channel — a phone number, a WhatsApp number —
	// so routing can choose between them for the same person. Opt-out is recorded
	// against the contact and honoured on every send, whichever channel it came
	// through.
	//
	// `GET /v3/contacts/{id}/message-summary` is the per-contact view of what you have
	// sent and what happened to it.
	Contacts ContactService
	// Inbound and outbound messages, grouped by the person they are with.
	//
	// A conversation is the thread for one contact across every channel — a reply by
	// SMS and one by WhatsApp belong to the same conversation, because they are the
	// same person talking to you.
	//
	// Read-only. Sending is **Messages**; a reply arrives here and through your
	// webhooks.
	Conversations ConversationService
	Voice         VoiceService
	// The senders you send from, one per channel.
	//
	// **SMS is a list of markets**, each keyed by `(country, number_type)` — a
	// customer can hold `us/10dlc` and `gb/alphanumeric` at once, so a market is
	// addressed by the pair rather than by country alone. **WhatsApp and RCS are
	// single**: a customer has one business account and one agent. **Voice is per
	// number**: each number you hold can carry phone calls on its own
	// (`POST /v3/channels/voice`), each with the callback URL Sent asks what to do
	// with its calls, one of them is the default line for calls placed from your app,
	// and voice tokens are minted with `POST /v3/voice/tokens`. Read your voice
	// numbers with `GET /v3/channels/voice` and change one with
	// `PATCH /v3/channels/voice/{number}`.
	//
	// ## Compliance lives on the market
	//
	// Adding a market records everything that market registers with, in its
	// `compliance` object. Only **US `TEN_DLC`** registers with a regime — The
	// Campaign Registry — and it is the only market whose compliance carries `brand`
	// and `campaign`. Everywhere else compliance is documents, and many markets ask
	// for none at all.
	//
	// `GET` and `PATCH` on a market return and accept the same shape, so what comes
	// back can be sent back: an omitted key is left alone, and a key reported in
	// `requirements` is the path into the body that clears it.
	//
	// Call `GET /v3/compliance/requirements` first — it answers what a market demands
	// before you hold it, with a body you can fill in and post.
	Channels ChannelService
	// What a market demands, before you have it.
	//
	// Requirements vary enormously and change without notice. US `TEN_DLC` registers a
	// brand and a campaign with The Campaign Registry and asks a substantial set of
	// questions; an alphanumeric sender pre-registers with documents in one country
	// and needs nothing in another.
	//
	// This is the authoritative answer for whichever market you ask about, and it is
	// generated from the same declaration that validates the calls themselves — so it
	// cannot drift from what is actually enforced. The response includes the request
	// body to send, with every key that market wants already present and blank.
	//
	// What you supplied, as opposed to what is asked of you, is reported on the market
	// under **Channels**.
	Compliance ComplianceService
	// Who the current key is.
	//
	// `GET /v3/me` answers with the account the key authenticates as, which is the
	// quickest way to tell a live key from a test one, an organization key from a
	// sender profile's, and to confirm `x-profile-id` resolved to the profile you
	// meant.
	Me MeService
}

// DefaultClientOptions read from the environment (SENT_DM_API_KEY, SENT_BASE_URL).
// This should be used to initialize new clients.
func DefaultClientOptions() []option.RequestOption {
	defaults := []option.RequestOption{option.WithHTTPClient(defaultHTTPClient()), option.WithEnvironmentProduction()}
	if o, ok := os.LookupEnv("SENT_BASE_URL"); ok {
		defaults = append(defaults, option.WithBaseURL(o))
	}
	if o, ok := os.LookupEnv("SENT_DM_API_KEY"); ok {
		defaults = append(defaults, option.WithAPIKey(o))
	}
	if o, ok := os.LookupEnv("SENT_CUSTOM_HEADERS"); ok {
		for _, line := range strings.Split(o, "\n") {
			colon := strings.Index(line, ":")
			if colon >= 0 {
				defaults = append(defaults, option.WithHeader(strings.TrimSpace(line[:colon]), strings.TrimSpace(line[colon+1:])))
			}
		}
	}
	return defaults
}

// NewClient generates a new client with the default option read from the
// environment (SENT_DM_API_KEY, SENT_BASE_URL). The option passed in as arguments
// are applied after these default arguments, and all option will be passed down to
// the services and requests that this client makes.
func NewClient(opts ...option.RequestOption) (r Client) {
	opts = append(DefaultClientOptions(), opts...)

	r = Client{Options: opts}

	r.Webhooks = NewWebhookService(opts...)
	r.Users = NewUserService(opts...)
	r.Templates = NewTemplateService(opts...)
	r.Profiles = NewProfileService(opts...)
	r.SenderProfiles = NewSenderProfileService(opts...)
	r.Numbers = NewNumberService(opts...)
	r.Messages = NewMessageService(opts...)
	r.Contacts = NewContactService(opts...)
	r.Conversations = NewConversationService(opts...)
	r.Voice = NewVoiceService(opts...)
	r.Channels = NewChannelService(opts...)
	r.Compliance = NewComplianceService(opts...)
	r.Me = NewMeService(opts...)

	return
}

// Execute makes a request with the given context, method, URL, request params,
// response, and request options. This is useful for hitting undocumented endpoints
// while retaining the base URL, auth, retries, and other options from the client.
//
// If a byte slice or an [io.Reader] is supplied to params, it will be used as-is
// for the request body.
//
// The params is by default serialized into the body using [encoding/json]. If your
// type implements a MarshalJSON function, it will be used instead to serialize the
// request. If a URLQuery method is implemented, the returned [url.Values] will be
// used as query strings to the url.
//
// If your params struct uses [param.Field], you must provide either [MarshalJSON],
// [URLQuery], and/or [MarshalForm] functions. It is undefined behavior to use a
// struct uses [param.Field] without specifying how it is serialized.
//
// Any "…Params" object defined in this library can be used as the request
// argument. Note that 'path' arguments will not be forwarded into the url.
//
// The response body will be deserialized into the res variable, depending on its
// type:
//
//   - A pointer to a [*http.Response] is populated by the raw response.
//   - A pointer to a byte array will be populated with the contents of the request
//     body.
//   - A pointer to any other type uses this library's default JSON decoding, which
//     respects UnmarshalJSON if it is defined on the type.
//   - A nil value will not read the response body.
//
// For even greater flexibility, see [option.WithResponseInto] and
// [option.WithResponseBodyInto].
func (r *Client) Execute(ctx context.Context, method string, path string, params any, res any, opts ...option.RequestOption) error {
	opts = slices.Concat(r.Options, opts)
	return requestconfig.ExecuteNewRequest(ctx, method, path, params, res, opts...)
}

// Get makes a GET request with the given URL, params, and optionally deserializes
// to a response. See [Execute] documentation on the params and response.
func (r *Client) Get(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodGet, path, params, res, opts...)
}

// Post makes a POST request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Post(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPost, path, params, res, opts...)
}

// Put makes a PUT request with the given URL, params, and optionally deserializes
// to a response. See [Execute] documentation on the params and response.
func (r *Client) Put(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPut, path, params, res, opts...)
}

// Patch makes a PATCH request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Patch(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPatch, path, params, res, opts...)
}

// Delete makes a DELETE request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Delete(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodDelete, path, params, res, opts...)
}
