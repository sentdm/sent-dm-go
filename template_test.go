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

func TestTemplateNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Templates.New(context.TODO(), sentdm.TemplateNewParams{
		AutoCreateForSp: sentdm.Bool(false),
		Category:        sentdm.String("MARKETING"),
		CreationSource:  param.Null[string](),
		Definition: sentdm.TemplateDefinitionParam{
			Body: sentdm.TemplateBodyParam{
				Mms: sentdm.TemplateMmsBodyContentParam{
					TemplateBodyContentParam: sentdm.TemplateBodyContentParam{
						Template: sentdm.String("template"),
						Type:     sentdm.String("type"),
						Variables: []sentdm.TemplateVariableParam{{
							Name: "x",
							Props: sentdm.TemplateVariablePropsParam{
								Alt:          sentdm.String("alt"),
								MediaType:    sentdm.String("x"),
								Regex:        sentdm.String("regex"),
								Sample:       sentdm.String("x"),
								ShortURL:     sentdm.String("shortUrl"),
								URL:          sentdm.String("x"),
								VariableType: sentdm.String("x"),
							},
							Type: "x",
							ID:   sentdm.Int(0),
						}},
					},
					Template: sentdm.String("template"),
					Media: []sentdm.TemplateMediaItemParam{{
						MediaType: sentdm.String("mediaType"),
						URL:       sentdm.String("https://example.com"),
					}},
					Subject: sentdm.String("subject"),
				},
				MultiChannel: sentdm.TemplateBodyMultiChannelParam{
					TemplateBodyContentParam: sentdm.TemplateBodyContentParam{
						Template: sentdm.String("Hello {{0:variable}}! Welcome to {{1:variable}}. We are glad to have you on board."),
						Type:     sentdm.String("text"),
						Variables: []sentdm.TemplateVariableParam{{
							Name: "name",
							Props: sentdm.TemplateVariablePropsParam{
								Alt:          sentdm.String("alt"),
								MediaType:    sentdm.String("x"),
								Regex:        sentdm.String("regex"),
								Sample:       sentdm.String("John"),
								ShortURL:     sentdm.String("shortUrl"),
								URL:          sentdm.String("x"),
								VariableType: sentdm.String("text"),
							},
							Type: "variable",
							ID:   sentdm.Int(0),
						}, {
							Name: "company",
							Props: sentdm.TemplateVariablePropsParam{
								Alt:          sentdm.String("alt"),
								MediaType:    sentdm.String("x"),
								Regex:        sentdm.String("regex"),
								Sample:       sentdm.String("SentDM"),
								ShortURL:     sentdm.String("shortUrl"),
								URL:          sentdm.String("x"),
								VariableType: sentdm.String("text"),
							},
							Type: "variable",
							ID:   sentdm.Int(1),
						}},
					},
					Template: "Hello {{0:variable}}! Welcome to {{1:variable}}. We are glad to have you on board.",
				},
				Rcs: sentdm.TemplateBodyRcsParam{
					TemplateBodyContentParam: sentdm.TemplateBodyContentParam{
						Template: sentdm.String("x"),
						Type:     sentdm.String("type"),
						Variables: []sentdm.TemplateVariableParam{{
							Name: "x",
							Props: sentdm.TemplateVariablePropsParam{
								Alt:          sentdm.String("alt"),
								MediaType:    sentdm.String("x"),
								Regex:        sentdm.String("regex"),
								Sample:       sentdm.String("x"),
								ShortURL:     sentdm.String("shortUrl"),
								URL:          sentdm.String("x"),
								VariableType: sentdm.String("x"),
							},
							Type: "x",
							ID:   sentdm.Int(0),
						}},
					},
					Template: "x",
				},
				SMS: sentdm.TemplateBodySMSParam{
					TemplateBodyContentParam: sentdm.TemplateBodyContentParam{
						Template: sentdm.String("x"),
						Type:     sentdm.String("type"),
						Variables: []sentdm.TemplateVariableParam{{
							Name: "x",
							Props: sentdm.TemplateVariablePropsParam{
								Alt:          sentdm.String("alt"),
								MediaType:    sentdm.String("x"),
								Regex:        sentdm.String("regex"),
								Sample:       sentdm.String("x"),
								ShortURL:     sentdm.String("shortUrl"),
								URL:          sentdm.String("x"),
								VariableType: sentdm.String("x"),
							},
							Type: "x",
							ID:   sentdm.Int(0),
						}},
					},
					Template: "x",
				},
				Whatsapp: sentdm.TemplateBodyWhatsappParam{
					TemplateBodyContentParam: sentdm.TemplateBodyContentParam{
						Template: sentdm.String("x"),
						Type:     sentdm.String("type"),
						Variables: []sentdm.TemplateVariableParam{{
							Name: "x",
							Props: sentdm.TemplateVariablePropsParam{
								Alt:          sentdm.String("alt"),
								MediaType:    sentdm.String("x"),
								Regex:        sentdm.String("regex"),
								Sample:       sentdm.String("x"),
								ShortURL:     sentdm.String("shortUrl"),
								URL:          sentdm.String("x"),
								VariableType: sentdm.String("x"),
							},
							Type: "x",
							ID:   sentdm.Int(0),
						}},
					},
					Template: "x",
				},
			},
			AuthenticationConfig: sentdm.AuthenticationConfigParam{
				AddSecurityRecommendation: sentdm.Bool(true),
				CodeExpirationMinutes:     sentdm.Int(0),
			},
			Buttons: []sentdm.TemplateButtonParam{{
				Props: sentdm.TemplateButtonPropsParam{
					ActiveFor:      sentdm.Int(1),
					AutofillText:   sentdm.String("autofillText"),
					CountryCode:    sentdm.String("x"),
					OfferCode:      sentdm.String("x"),
					OtpType:        sentdm.String("otpType"),
					PackageName:    sentdm.String("packageName"),
					PhoneNumber:    sentdm.String("x"),
					QuickReplyType: sentdm.String("x"),
					SignatureHash:  sentdm.String("signatureHash"),
					Text:           sentdm.String("text"),
					URL:            sentdm.String("https://"),
					URLType:        sentdm.String("x"),
					Variables: []sentdm.TemplateVariableParam{{
						Name: "x",
						Props: sentdm.TemplateVariablePropsParam{
							Alt:          sentdm.String("alt"),
							MediaType:    sentdm.String("x"),
							Regex:        sentdm.String("regex"),
							Sample:       sentdm.String("x"),
							ShortURL:     sentdm.String("shortUrl"),
							URL:          sentdm.String("x"),
							VariableType: sentdm.String("x"),
						},
						Type: "x",
						ID:   sentdm.Int(0),
					}},
				},
				Type: "x",
				ID:   sentdm.Int(0),
			}},
			DefinitionVersion: sentdm.String("1.0"),
			Footer: sentdm.TemplateFooterParam{
				Template: "P",
				Type:     sentdm.String("type"),
				Variables: []sentdm.TemplateVariableParam{{
					Name: "x",
					Props: sentdm.TemplateVariablePropsParam{
						Alt:          sentdm.String("alt"),
						MediaType:    sentdm.String("x"),
						Regex:        sentdm.String("regex"),
						Sample:       sentdm.String("x"),
						ShortURL:     sentdm.String("shortUrl"),
						URL:          sentdm.String("x"),
						VariableType: sentdm.String("x"),
					},
					Type: "x",
					ID:   sentdm.Int(0),
				}},
			},
			Header: sentdm.TemplateHeaderParam{
				ExampleURL: sentdm.String("https://example.com"),
				Location: sentdm.TemplateHeaderLocationParam{
					Address:   "x",
					Latitude:  "x",
					Longitude: "x",
					Name:      "x",
				},
				StaticResource: sentdm.Bool(true),
				Template:       sentdm.String("template"),
				Type:           sentdm.String("type"),
				Variables: []sentdm.TemplateVariableParam{{
					Name: "x",
					Props: sentdm.TemplateVariablePropsParam{
						Alt:          sentdm.String("alt"),
						MediaType:    sentdm.String("x"),
						Regex:        sentdm.String("regex"),
						Sample:       sentdm.String("x"),
						ShortURL:     sentdm.String("shortUrl"),
						URL:          sentdm.String("x"),
						VariableType: sentdm.String("x"),
					},
					Type: "x",
					ID:   sentdm.Int(0),
				}},
			},
		},
		Language:        sentdm.String("en_US"),
		Name:            sentdm.String("Welcome Message"),
		Sandbox:         sentdm.Bool(false),
		SubmitForReview: sentdm.Bool(false),
		IdempotencyKey:  sentdm.String("req_abc123_retry1"),
		XProfileID:      sentdm.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
	})
	if err != nil {
		var apierr *sentdm.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTemplateGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Templates.Get(
		context.TODO(),
		"7ba7b820-9dad-11d1-80b4-00c04fd430c8",
		sentdm.TemplateGetParams{
			XProfileID: sentdm.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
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

func TestTemplateUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Templates.Update(
		context.TODO(),
		"7ba7b820-9dad-11d1-80b4-00c04fd430c8",
		sentdm.TemplateUpdateParams{
			Category: sentdm.String("MARKETING"),
			Definition: sentdm.TemplateDefinitionParam{
				Body: sentdm.TemplateBodyParam{
					Mms: sentdm.TemplateMmsBodyContentParam{
						TemplateBodyContentParam: sentdm.TemplateBodyContentParam{
							Template: sentdm.String("template"),
							Type:     sentdm.String("type"),
							Variables: []sentdm.TemplateVariableParam{{
								Name: "x",
								Props: sentdm.TemplateVariablePropsParam{
									Alt:          sentdm.String("alt"),
									MediaType:    sentdm.String("x"),
									Regex:        sentdm.String("regex"),
									Sample:       sentdm.String("x"),
									ShortURL:     sentdm.String("shortUrl"),
									URL:          sentdm.String("x"),
									VariableType: sentdm.String("x"),
								},
								Type: "x",
								ID:   sentdm.Int(0),
							}},
						},
						Template: sentdm.String("template"),
						Media: []sentdm.TemplateMediaItemParam{{
							MediaType: sentdm.String("mediaType"),
							URL:       sentdm.String("https://example.com"),
						}},
						Subject: sentdm.String("subject"),
					},
					MultiChannel: sentdm.TemplateBodyMultiChannelParam{
						TemplateBodyContentParam: sentdm.TemplateBodyContentParam{
							Template: sentdm.String("x"),
							Type:     sentdm.String("type"),
							Variables: []sentdm.TemplateVariableParam{{
								Name: "x",
								Props: sentdm.TemplateVariablePropsParam{
									Alt:          sentdm.String("alt"),
									MediaType:    sentdm.String("x"),
									Regex:        sentdm.String("regex"),
									Sample:       sentdm.String("x"),
									ShortURL:     sentdm.String("shortUrl"),
									URL:          sentdm.String("x"),
									VariableType: sentdm.String("x"),
								},
								Type: "x",
								ID:   sentdm.Int(0),
							}},
						},
						Template: "x",
					},
					Rcs: sentdm.TemplateBodyRcsParam{
						TemplateBodyContentParam: sentdm.TemplateBodyContentParam{
							Template: sentdm.String("x"),
							Type:     sentdm.String("type"),
							Variables: []sentdm.TemplateVariableParam{{
								Name: "x",
								Props: sentdm.TemplateVariablePropsParam{
									Alt:          sentdm.String("alt"),
									MediaType:    sentdm.String("x"),
									Regex:        sentdm.String("regex"),
									Sample:       sentdm.String("x"),
									ShortURL:     sentdm.String("shortUrl"),
									URL:          sentdm.String("x"),
									VariableType: sentdm.String("x"),
								},
								Type: "x",
								ID:   sentdm.Int(0),
							}},
						},
						Template: "x",
					},
					SMS: sentdm.TemplateBodySMSParam{
						TemplateBodyContentParam: sentdm.TemplateBodyContentParam{
							Template: sentdm.String("x"),
							Type:     sentdm.String("type"),
							Variables: []sentdm.TemplateVariableParam{{
								Name: "x",
								Props: sentdm.TemplateVariablePropsParam{
									Alt:          sentdm.String("alt"),
									MediaType:    sentdm.String("x"),
									Regex:        sentdm.String("regex"),
									Sample:       sentdm.String("x"),
									ShortURL:     sentdm.String("shortUrl"),
									URL:          sentdm.String("x"),
									VariableType: sentdm.String("x"),
								},
								Type: "x",
								ID:   sentdm.Int(0),
							}},
						},
						Template: "x",
					},
					Whatsapp: sentdm.TemplateBodyWhatsappParam{
						TemplateBodyContentParam: sentdm.TemplateBodyContentParam{
							Template: sentdm.String("x"),
							Type:     sentdm.String("type"),
							Variables: []sentdm.TemplateVariableParam{{
								Name: "x",
								Props: sentdm.TemplateVariablePropsParam{
									Alt:          sentdm.String("alt"),
									MediaType:    sentdm.String("x"),
									Regex:        sentdm.String("regex"),
									Sample:       sentdm.String("x"),
									ShortURL:     sentdm.String("shortUrl"),
									URL:          sentdm.String("x"),
									VariableType: sentdm.String("x"),
								},
								Type: "x",
								ID:   sentdm.Int(0),
							}},
						},
						Template: "x",
					},
				},
				AuthenticationConfig: sentdm.AuthenticationConfigParam{
					AddSecurityRecommendation: sentdm.Bool(true),
					CodeExpirationMinutes:     sentdm.Int(0),
				},
				Buttons: []sentdm.TemplateButtonParam{{
					Props: sentdm.TemplateButtonPropsParam{
						ActiveFor:      sentdm.Int(1),
						AutofillText:   sentdm.String("autofillText"),
						CountryCode:    sentdm.String("x"),
						OfferCode:      sentdm.String("x"),
						OtpType:        sentdm.String("otpType"),
						PackageName:    sentdm.String("packageName"),
						PhoneNumber:    sentdm.String("x"),
						QuickReplyType: sentdm.String("x"),
						SignatureHash:  sentdm.String("signatureHash"),
						Text:           sentdm.String("text"),
						URL:            sentdm.String("https://"),
						URLType:        sentdm.String("x"),
						Variables: []sentdm.TemplateVariableParam{{
							Name: "x",
							Props: sentdm.TemplateVariablePropsParam{
								Alt:          sentdm.String("alt"),
								MediaType:    sentdm.String("x"),
								Regex:        sentdm.String("regex"),
								Sample:       sentdm.String("x"),
								ShortURL:     sentdm.String("shortUrl"),
								URL:          sentdm.String("x"),
								VariableType: sentdm.String("x"),
							},
							Type: "x",
							ID:   sentdm.Int(0),
						}},
					},
					Type: "x",
					ID:   sentdm.Int(0),
				}},
				DefinitionVersion: sentdm.String("definitionVersion"),
				Footer: sentdm.TemplateFooterParam{
					Template: "P",
					Type:     sentdm.String("type"),
					Variables: []sentdm.TemplateVariableParam{{
						Name: "x",
						Props: sentdm.TemplateVariablePropsParam{
							Alt:          sentdm.String("alt"),
							MediaType:    sentdm.String("x"),
							Regex:        sentdm.String("regex"),
							Sample:       sentdm.String("x"),
							ShortURL:     sentdm.String("shortUrl"),
							URL:          sentdm.String("x"),
							VariableType: sentdm.String("x"),
						},
						Type: "x",
						ID:   sentdm.Int(0),
					}},
				},
				Header: sentdm.TemplateHeaderParam{
					ExampleURL: sentdm.String("https://example.com"),
					Location: sentdm.TemplateHeaderLocationParam{
						Address:   "x",
						Latitude:  "x",
						Longitude: "x",
						Name:      "x",
					},
					StaticResource: sentdm.Bool(true),
					Template:       sentdm.String("template"),
					Type:           sentdm.String("type"),
					Variables: []sentdm.TemplateVariableParam{{
						Name: "x",
						Props: sentdm.TemplateVariablePropsParam{
							Alt:          sentdm.String("alt"),
							MediaType:    sentdm.String("x"),
							Regex:        sentdm.String("regex"),
							Sample:       sentdm.String("x"),
							ShortURL:     sentdm.String("shortUrl"),
							URL:          sentdm.String("x"),
							VariableType: sentdm.String("x"),
						},
						Type: "x",
						ID:   sentdm.Int(0),
					}},
				},
			},
			Language:        param.Null[string](),
			Name:            sentdm.String("Updated Welcome Message"),
			Sandbox:         sentdm.Bool(false),
			SubmitForReview: sentdm.Bool(false),
			IdempotencyKey:  sentdm.String("req_abc123_retry1"),
			XProfileID:      sentdm.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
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

func TestTemplateListWithOptionalParams(t *testing.T) {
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
	_, err := client.Templates.List(context.TODO(), sentdm.TemplateListParams{
		Category:            sentdm.String("category"),
		IsWelcomePlayground: sentdm.Bool(true),
		Page:                sentdm.Int(1),
		PageSize:            sentdm.Int(1),
		Search:              sentdm.String("search"),
		Status:              sentdm.String("status"),
		XProfileID:          sentdm.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
	})
	if err != nil {
		var apierr *sentdm.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTemplateDeleteWithOptionalParams(t *testing.T) {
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
	err := client.Templates.Delete(
		context.TODO(),
		"7ba7b820-9dad-11d1-80b4-00c04fd430c8",
		sentdm.TemplateDeleteParams{
			DeleteFromMeta: sentdm.Bool(false),
			Sandbox:        sentdm.Bool(false),
			XProfileID:     sentdm.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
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
