// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package sentdm_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/sentdm/sent-dm-go"
	"github.com/sentdm/sent-dm-go/internal/testutil"
	"github.com/sentdm/sent-dm-go/option"
	"github.com/sentdm/sent-dm-go/packages/param"
)

func TestSenderProfileNewWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := sentdm.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.SenderProfiles.New(context.TODO(), sentdm.SenderProfileNewParams{
		AgentTemplateID: param.Null[string](),
		Billing: sentdm.SenderProfileBillingRequestParam{
			Inherit: sentdm.Bool(true),
		},
		Channels: sentdm.SenderProfileChannelsParam{
			Rcs: sentdm.SenderProfileRcsParam{
				AgentUseCase:               sentdm.String("P"),
				BannerURL:                  sentdm.String("https://"),
				BillingCategory:            sentdm.String("billing_category"),
				BrandColor:                 sentdm.String("#e1cb97"),
				BrandEmail:                 sentdm.String("P"),
				BrandName:                  sentdm.String("P"),
				BrandPhoneNumber:           sentdm.String("P"),
				BriefCompanyDescription:    sentdm.String("P"),
				CompanyEin:                 sentdm.String("P"),
				ContactNameAndTitle:        sentdm.String("P"),
				CustomerSupportEmail:       sentdm.String("P"),
				CustomerSupportPhoneNumber: sentdm.String("P"),
				Description:                sentdm.String("P"),
				DisplayName:                sentdm.String("P"),
				EntityType:                 sentdm.String("P"),
				HelpMessage:                sentdm.String("P"),
				HostingRegion:              sentdm.String("hosting_region"),
				LogoURL:                    sentdm.String("https://"),
				OfficialAddress: sentdm.RcsAddressParam{
					City:       sentdm.String("city"),
					Country:    sentdm.String("country"),
					PostalCode: sentdm.String("postal_code"),
					State:      sentdm.String("state"),
					Street:     sentdm.String("street"),
				},
				OptInProcessDescription: sentdm.String("P"),
				OptInScreenshotURL:      sentdm.String("opt_in_screenshot_url"),
				PrivacyPolicyURL:        sentdm.String("https://"),
				SampleMessages:          []string{"string"},
				StartMessage:            sentdm.String("P"),
				StopMessage:             sentdm.String("P"),
				TermsAndConditionsURL:   sentdm.String("https://"),
				WebsiteURL:              sentdm.String("https://"),
			},
			SMS: sentdm.SenderProfileSMSParam{
				Country:    "US",
				AreaCodes:  []string{"string"},
				NumberType: sentdm.String("TEN_DLC"),
				Numbers: []sentdm.SMSNumberRequestParam{{
					AreaCode: sentdm.String("area_code"),
					Quantity: sentdm.Int(1),
				}},
				SenderValue: sentdm.String("sender_value"),
			},
			Whatsapp: sentdm.SenderProfileWhatsappParam{
				PhoneNumberID: sentdm.String("x"),
				WabaID:        sentdm.String("P"),
			},
		},
		Compliance: sentdm.MarketComplianceParam{
			Brand: sentdm.MarketComplianceBrandParam{
				BusinessName:      sentdm.String("xxx"),
				City:              sentdm.String("city"),
				ContactEmail:      sentdm.String("dev@stainless.com"),
				ContactName:       sentdm.String("contact_name"),
				ContactPhone:      sentdm.String("contact_phone"),
				Country:           sentdm.String("country"),
				EinIssuingCountry: sentdm.String("ein_issuing_country"),
				EntityType:        "PRIVATE_PROFIT",
				Inherit:           sentdm.Bool(true),
				LegalName:         sentdm.String("legal_name"),
				PostalCode:        sentdm.String("postal_code"),
				State:             sentdm.String("state"),
				Street:            sentdm.String("street"),
				TaxID:             sentdm.String("xx"),
				TaxIDType:         sentdm.String("tax_id_type"),
				Website:           sentdm.String("website"),
			},
			Campaign: sentdm.MarketComplianceCampaignParam{
				Description:            sentdm.String("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"),
				HelpKeywords:           sentdm.String("help_keywords"),
				HelpMessage:            sentdm.String("xxxxxxxxxxxxxxxxxxxx"),
				Inherit:                sentdm.Bool(true),
				MessageFlow:            sentdm.String("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"),
				OptInKeywords:          sentdm.String("opt_in_keywords"),
				OptInMessage:           sentdm.String("xxxxxxxxxxxxxxxxxxxx"),
				OptOutKeywords:         sentdm.String("opt_out_keywords"),
				OptOutMessage:          sentdm.String("xxxxxxxxxxxxxxxxxxxx"),
				PrivacyPolicyLink:      sentdm.String("privacy_policy_link"),
				TermsAndConditionsLink: sentdm.String("terms_and_conditions_link"),
				UseCases: []sentdm.MarketComplianceCampaignUseCaseParam{{
					SampleMessages: []any{map[string]any{}},
					UseCase:        "MARKETING",
				}},
				Volume: sentdm.String("volume"),
			},
		},
		Description:    param.Null[string](),
		Name:           sentdm.String("Example Retail"),
		Notifications:  param.Null[string](),
		Sandbox:        sentdm.Bool(false),
		ShortName:      sentdm.String("Example"),
		IdempotencyKey: sentdm.String("req_abc123_retry1"),
	})
	if err != nil {
		var apierr *sentdm.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSenderProfileGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := sentdm.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.SenderProfiles.Get(context.TODO(), "770e8400-e29b-41d4-a716-446655440002")
	if err != nil {
		var apierr *sentdm.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSenderProfileUpdateWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := sentdm.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.SenderProfiles.Update(
		context.TODO(),
		"770e8400-e29b-41d4-a716-446655440002",
		sentdm.SenderProfileUpdateParams{
			Description:    param.Null[string](),
			Name:           sentdm.String("Example Retail Renamed"),
			Notifications:  sentdm.String("ORGANIZATION"),
			Sandbox:        sentdm.Bool(false),
			ShortName:      sentdm.String("EXMPL"),
			IdempotencyKey: sentdm.String("req_abc123_retry1"),
		},
	)
	if err != nil {
		var apierr *sentdm.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSenderProfileListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := sentdm.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.SenderProfiles.List(context.TODO(), sentdm.SenderProfileListParams{
		Page:     sentdm.Int(1),
		PageSize: sentdm.Int(1),
	})
	if err != nil {
		var apierr *sentdm.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSenderProfileDeleteWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := sentdm.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	err := client.SenderProfiles.Delete(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		sentdm.SenderProfileDeleteParams{
			MutationRequest: sentdm.MutationRequestParam{
				Sandbox: sentdm.Bool(false),
			},
		},
	)
	if err != nil {
		var apierr *sentdm.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
