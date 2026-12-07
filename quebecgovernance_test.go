package quebecgovernance_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-privacy"
	"github.com/jeffersongoncalves/laravel-go-quebec"
	"github.com/jeffersongoncalves/laravel-go-quebec-governance"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func newApp(t *testing.T, title string, policies bool) (*laraveltest.Client, context.Context, *quebecgovernance.Package) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{
			quebec.New(func(cfg *privacy.Config) {
				cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
					quebec.Describe(privacy.Field{Column: "email"}, quebec.Details{OutsideQuebec: true}),
					quebec.Describe(privacy.Field{Column: "health_notes"}, quebec.Details{Category: quebec.Sensitive, Profiling: true}),
				}}}
			}),
			quebecgovernance.New(func(cfg *quebecgovernance.Config) {
				if policies {
					cfg.Policies = []quebecgovernance.Policy{{Name: "Keeping and destruction", URL: "/policies/keeping"}}
				}
			}),
		},
	}, laraveltest.Env(map[string]string{
		"APP_KEY":                       "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"APP_NAME":                      "Acme",
		"QUEBEC_BUSINESS_ADDRESS":       "1 rue Principale, Montréal",
		"QUEBEC_PERSON_IN_CHARGE_NAME":  "Bia",
		"QUEBEC_PERSON_IN_CHARGE_TITLE": title,
		"QUEBEC_PERSON_IN_CHARGE_EMAIL": "privacy@acme.test",
		"DATABASE_URL":                  "sqlite::memory:",
	}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	return client, ctx, quebecgovernance.From(ctx)
}

func contains(t *testing.T, html string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("policy misses %q", want)
		}
	}
}

func TestExportsFindsGapsAndRendersThePolicy(t *testing.T) {
	client, ctx, governance := newApp(t, "Privacy Officer", true)

	empty := must(governance.PrivacyPolicy(ctx, quebecgovernance.En, ""))
	contains(t, empty, "No processing activities registered yet.")
	if strings.Contains(empty, "profile you") {
		t.Error("no profiling column yet")
	}
	if gaps := must(governance.Gaps(ctx)); len(gaps) != 0 {
		t.Errorf("gaps = %v", gaps)
	}

	must(governance.Add(ctx, quebecgovernance.Activity{
		Name: "Newsletter", Purpose: "Send <news>", Persons: []string{"Subscribers"}, Models: []string{"Customer"},
		Recipients:    []quebecgovernance.Recipient{{Name: "Mailchimp", Role: "service_provider"}},
		OutsideQuebec: []quebecgovernance.Place{{Place: "United States"}},
		Retention:     "Until you unsubscribe",
	}))

	export := must(governance.Export(ctx))
	if export.Business.Name != "Acme" || export.PersonInCharge.Title != "Privacy Officer" || export.Policies[0].URL != "/policies/keeping" {
		t.Errorf("export = %+v", export)
	}
	rows := export.Activities[0].PersonalData
	if !rows[0].OutsideQuebec || rows[0].Category != "personal" || rows[1].Category != "sensitive" || !rows[1].Profiling {
		t.Errorf("personal data = %+v", rows)
	}
	if gaps := must(governance.Gaps(ctx)); !slices.Equal(gaps, []string{"Newsletter: assess privacy factors before communicating to United States (s. 17)."}) {
		t.Errorf("gaps = %v", gaps)
	}
	client.Command("quebec:governance").AssertSuccessful().
		AssertOutputContains("Newsletter | customers.email, customers.health_notes | Mailchimp | United States | Until you unsubscribe")
	client.Command("quebec:governance --json").AssertSuccessful().AssertOutputContains(`"outside_quebec": true`)

	contains(t, must(governance.PrivacyPolicy(ctx, quebecgovernance.En, "/privacy/requests")),
		"Acme is responsible for protecting", "Address: 1 rue Principale, Montréal",
		"<span>Bia</span><span>, Privacy Officer</span>", `href="mailto:privacy@acme.test"`,
		`<a href="/policies/keeping">Keeping and destruction</a>`, "Send &lt;news&gt;",
		"email, health notes (sensitive)", "Mailchimp (service provider)", "<dd>United States</dd>",
		"identify, locate or profile you", `href="/privacy/requests"`,
		`<a href="https://www.cai.gouv.qc.ca">Commission d&#39;accès à l&#39;information du Québec</a>.`)

	contains(t, must(governance.PrivacyPolicy(ctx, quebecgovernance.Fr, "")),
		"Mailchimp (fournisseur de services)", "health notes (sensible)", "Nous répondons par écrit dans les 30 jours.")
}

func TestMissingPersonInChargeAndPoliciesAreGaps(t *testing.T) {
	_, ctx, governance := newApp(t, "", false)
	if gaps := must(governance.Gaps(ctx)); len(gaps) != 2 {
		t.Errorf("gaps = %v", gaps)
	}
	if !strings.Contains(governance.PersonInChargeHTML(quebecgovernance.En, ""), "privacy@acme.test") {
		t.Error("the email alone is shown")
	}
}
