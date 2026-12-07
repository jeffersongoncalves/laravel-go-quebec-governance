![Laravel Go Quebec Governance](banners/laravel-go-quebec-governance.png)

# Laravel Go Quebec Governance

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-quebec-governance?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-quebec-governance/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-quebec-governance/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-quebec-governance/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-quebec-governance?style=flat-square)](LICENSE.md)

Quebec Law 25 governance for [Laravel for Go](https://go.laravel.com): the business, the person in charge of the protection of personal information (s. 3.1), your governance policies and practices (s. 3.2) and each processing activity, joined with the personal information declared on the [laravel-go-quebec](https://github.com/jeffersongoncalves/laravel-go-quebec) models it processes. `Gaps` lists what the governance duties still miss, `quebec:governance` prints it all, and `PrivacyPolicy` renders a privacy policy in English or French.

Go port of [jeffersongoncalves/laravel-quebec-governance](https://github.com/jeffersongoncalves/laravel-quebec-governance).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.
>
> This module gives you tooling. It does not make you compliant on its own. Your privacy policy needs legal review.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-quebec-governance
```

```go
import "github.com/jeffersongoncalves/laravel-go-quebec-governance"

laravel.Options{
	Packages: []laravel.Package{
		quebec.New(func(cfg *privacy.Config) { cfg.Models = ... }),
		quebecgovernance.New(func(cfg *quebecgovernance.Config) { // migration + quebec:governance
			cfg.Policies = []quebecgovernance.Policy{
				{Name: "Roles and responsibilities of personnel", URL: "/policies/roles"},
				{Name: "Keeping and destruction", URL: "/policies/keeping"},
				{Name: "Complaint process", URL: "/policies/complaints"},
			}
		}),
	},
}
```

| Env | Default | |
|---|---|---|
| `QUEBEC_BUSINESS_NAME` | `APP_NAME` | The business, as in the privacy policy |
| `QUEBEC_BUSINESS_ADDRESS`, `QUEBEC_BUSINESS_CONTACT` | | |
| `QUEBEC_PERSON_IN_CHARGE_NAME`, `_TITLE`, `_EMAIL`, `_PHONE` | | The person in charge (s. 3.1): by default the person with the highest authority; publish their title and contact |

## Usage

```go
governance := quebecgovernance.From(r)

governance.Add(r, quebecgovernance.Activity{
	Name: "Newsletter", Purpose: "Send our news",
	Persons:       []string{"Subscribers"},
	Models:        []string{"Customer"}, // declared columns join the export
	Recipients:    []quebecgovernance.Recipient{{Name: "Mailchimp", Role: "service_provider"}},
	OutsideQuebec: []quebecgovernance.Place{{Place: "United States", PIA: true}}, // s. 17
	Retention:     "Until you unsubscribe",
})

governance.Export(r)  // business, person in charge, policies, activities
governance.Gaps(r)    // ["Newsletter: assess privacy factors before communicating to ..."]

html, err := governance.PrivacyPolicy(r, quebecgovernance.Fr, "/privacy/requests") // <article class="quebec-privacy-policy">
contact := governance.PersonInChargeHTML(quebecgovernance.En, "")                   // <address class="quebec-person-in-charge">
```

Recipient roles: `service_provider`, `third_party`, `public_body`. The policy mentions the profiling technology (s. 8.1) when a column is declared with `Profiling`, flags `sensitive` columns, lists the rights (ss. 9.1, 12.1, 27 to 28.1) and points to the Commission d'accès à l'information. Serve it from a route (`web.HTML(html)` or inside your layout).

```bash
your-app quebec:governance          # activities and gaps
your-app quebec:governance --json
```

Errors come back as `error` (query errors). Differences from the PHP package: the policies are set in `Config` instead of a config file, and the policy is built HTML (escaped) instead of Blade components.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
