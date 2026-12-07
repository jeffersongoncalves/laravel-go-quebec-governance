// Package quebecgovernance is Quebec Law 25 governance for Laravel for Go: the business, the person
// in charge of the protection of personal information (s. 3.1), the governance policies (s. 3.2)
// and each processing activity, joined with the personal information declared on the
// laravel-go-quebec models it processes. Gaps lists what the governance duties still miss,
// quebec:governance prints it all, and PrivacyPolicy renders a privacy policy in English or French.
package quebecgovernance

import (
	"cmp"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// Recipient is who the information is communicated to. Role: service_provider, third_party or
// public_body.
type Recipient struct {
	Name string `json:"name"`
	Role string `json:"role,omitempty"`
}

// Place is a communication outside Quebec, after a privacy impact assessment (PIA, s. 17).
type Place struct {
	Place string `json:"place"`
	PIA   bool   `json:"pia"`
}

// ProcessingActivity is a stored processing activity: what personal information it collects, why,
// who receives it, where it goes and how long it is kept.
type ProcessingActivity struct {
	ID   int64
	Name string
	// Purpose is set before collection and told to the person (s. 8).
	Purpose        string
	Persons        *db.JSON[[]string]
	DataCategories *db.JSON[[]string]
	Models         *db.JSON[[]string]
	Recipients     *db.JSON[[]Recipient]
	OutsideQuebec  *db.JSON[[]Place]
	Retention      *string
	// SecurityMeasures are reasonable given the sensitivity (s. 10).
	SecurityMeasures *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (ProcessingActivity) TableName() string { return "quebec_processing_activities" }

// Activity is a processing activity to register.
type Activity struct {
	Name, Purpose string
	// Persons are whose information: customers, employees, visitors...
	Persons []string
	// DataCategories are free text, beside the declared columns of Models.
	DataCategories []string
	// Models are privacy model names: their declared columns join the export.
	Models           []string
	Recipients       []Recipient
	OutsideQuebec    []Place
	Retention        string
	SecurityMeasures string
}

// Business is QUEBEC_BUSINESS_NAME (default APP_NAME), QUEBEC_BUSINESS_ADDRESS and
// QUEBEC_BUSINESS_CONTACT, as in the privacy policy.
type Business struct {
	Name    string `json:"name,omitempty"`
	Address string `json:"address,omitempty"`
	Contact string `json:"contact,omitempty"`
}

// PersonInCharge is the person in charge of the protection of personal information (s. 3.1):
// QUEBEC_PERSON_IN_CHARGE_NAME, _TITLE, _EMAIL and _PHONE. By default the person with the highest
// authority; the function can be delegated in writing.
type PersonInCharge struct {
	Name  string `json:"name,omitempty"`
	Title string `json:"title,omitempty"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
}

// Policy is a governance policy or practice (s. 3.2), published in clear and simple terms.
type Policy struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

// Authority is where persons can apply.
type Authority struct{ Name, URL string }

// Config is the business, the person in charge, the governance policies and the authority.
type Config struct {
	Business       Business
	PersonInCharge PersonInCharge
	// Policies: roles and responsibilities of personnel, keeping and destruction, complaints...
	Policies  []Policy
	Authority Authority
}

// Package registers the quebec_processing_activities migration and quebec:governance.
type Package struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars: add your policies there.
func New(configure ...func(cfg *Config)) *Package { return &Package{configure: configure} }

// Register reads QUEBEC_BUSINESS_* and QUEBEC_PERSON_IN_CHARGE_*, adds the migration, the command
// and the service.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		Business: Business{Name: env.String("QUEBEC_BUSINESS_NAME", app.Config().App.Name),
			Address: env.String("QUEBEC_BUSINESS_ADDRESS", ""), Contact: env.String("QUEBEC_BUSINESS_CONTACT", "")},
		PersonInCharge: PersonInCharge{Name: env.String("QUEBEC_PERSON_IN_CHARGE_NAME", ""),
			Title: env.String("QUEBEC_PERSON_IN_CHARGE_TITLE", ""), Email: env.String("QUEBEC_PERSON_IN_CHARGE_EMAIL", ""),
			Phone: env.String("QUEBEC_PERSON_IN_CHARGE_PHONE", "")},
		Authority: Authority{Name: "Commission d'accès à l'information du Québec", URL: "https://www.cai.gouv.qc.ca"},
	}
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config = cfg
	app.Services(p)
	app.Migrations(Migrations...)
	app.Commands(&GovernanceCommand{})
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

// PersonInCharge is the person in charge (s. 3.1).
func (p *Package) PersonInCharge() PersonInCharge { return p.config.PersonInCharge }

func jsonOf[T any](v T) *db.JSON[T] {
	j := db.NewJSON(v)
	return &j
}

func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Add registers a processing activity.
func (p *Package) Add(ctx context.Context, a Activity) (ProcessingActivity, error) {
	activity := ProcessingActivity{Name: a.Name, Purpose: a.Purpose, Persons: jsonOf(a.Persons),
		DataCategories: jsonOf(a.DataCategories), Models: jsonOf(a.Models), Recipients: jsonOf(a.Recipients),
		OutsideQuebec: jsonOf(a.OutsideQuebec), Retention: opt(a.Retention), SecurityMeasures: opt(a.SecurityMeasures)}
	err := model.Create(ctx, &activity)
	return activity, err
}

// PersonalData is one declared column an activity processes.
type PersonalData struct {
	Table  string `json:"table"`
	Column string `json:"column"`
	// Category is personal or sensitive.
	Category      string `json:"category"`
	Retention     string `json:"retention,omitempty"`
	OutsideQuebec bool   `json:"outside_quebec"`
	Profiling     bool   `json:"profiling"`
}

// Record is an activity of the export.
type Record struct {
	Name             string         `json:"name"`
	Purpose          string         `json:"purpose"`
	Persons          []string       `json:"persons"`
	DataCategories   []string       `json:"data_categories"`
	PersonalData     []PersonalData `json:"personal_data"`
	Recipients       []Recipient    `json:"recipients"`
	OutsideQuebec    []Place        `json:"outside_quebec"`
	Retention        string         `json:"retention,omitempty"`
	SecurityMeasures string         `json:"security_measures,omitempty"`
}

// Export is the business, the person in charge, the policies and the activities.
type Export struct {
	Business       Business       `json:"business"`
	PersonInCharge PersonInCharge `json:"person_in_charge"`
	Policies       []Policy       `json:"policies"`
	Activities     []Record       `json:"activities"`
	// UpdatedAt is the latest change of an activity (zero without activities).
	UpdatedAt time.Time `json:"-"`
}

func list[T any](j *db.JSON[[]T]) []T {
	if j == nil || j.V == nil {
		return []T{}
	}
	return j.V
}

func text(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Export returns the business, the person in charge, the policies, and each activity (by name)
// with the declared personal information of the models it processes.
func (p *Package) Export(ctx context.Context) (Export, error) {
	activities, err := model.Query[ProcessingActivity]().OrderBy("name").Get(ctx)
	if err != nil {
		return Export{}, err
	}
	inventory := privacy.From(ctx).Inventory()
	export := Export{Business: p.config.Business, PersonInCharge: p.config.PersonInCharge,
		Policies: append([]Policy{}, p.config.Policies...), Activities: []Record{}}
	for _, a := range activities {
		if a.UpdatedAt.After(export.UpdatedAt) {
			export.UpdatedAt = a.UpdatedAt
		}
		personal := []PersonalData{}
		for _, m := range list(a.Models) {
			for _, row := range inventory {
				if row["model"] == m {
					personal = append(personal, PersonalData{Table: row["table"], Column: row["column"],
						Category: cmp.Or(row["category"], "personal"), Retention: row["retention"],
						OutsideQuebec: row["outside_quebec"] == "true", Profiling: row["profiling"] == "true"})
				}
			}
		}
		export.Activities = append(export.Activities, Record{Name: a.Name, Purpose: a.Purpose, Persons: list(a.Persons),
			DataCategories: list(a.DataCategories), PersonalData: personal, Recipients: list(a.Recipients),
			OutsideQuebec: list(a.OutsideQuebec), Retention: text(a.Retention), SecurityMeasures: text(a.SecurityMeasures)})
	}
	return export, nil
}

// Gaps lists what the governance duties still miss, as human-readable lines.
func (p *Package) Gaps(ctx context.Context) ([]string, error) {
	gaps := []string{}
	if p.config.PersonInCharge.Title == "" || p.config.PersonInCharge.Email == "" {
		gaps = append(gaps, "Set the title and contact of the person in charge (s. 3.1): QUEBEC_PERSON_IN_CHARGE_TITLE and _EMAIL.")
	}
	if len(p.config.Policies) == 0 {
		gaps = append(gaps, "Publish your governance policies (s. 3.2): quebecgovernance.Config.Policies.")
	}
	activities, err := model.Query[ProcessingActivity]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, a := range activities {
		for _, place := range list(a.OutsideQuebec) {
			if !place.PIA {
				gaps = append(gaps, fmt.Sprintf("%s: assess privacy factors before communicating to %s (s. 17).", a.Name, place.Place))
			}
		}
	}
	return gaps, nil
}

func joined(values []string) string {
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, ", ")
}

// GovernanceCommand is quebec:governance [--json].
type GovernanceCommand struct{ json bool }

func (*GovernanceCommand) Name() string { return "quebec:governance" }
func (*GovernanceCommand) Description() string {
	return "Show the processing activities and the gaps against the Quebec Law 25 governance duties"
}
func (c *GovernanceCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.json, "json", false, "Print the full export as JSON")
}
func (c *GovernanceCommand) Run(ctx context.Context, out *console.Console) error {
	p := From(ctx)
	export, err := p.Export(ctx)
	if err != nil {
		return err
	}
	if c.json {
		b, err := json.MarshalIndent(export, "", "  ")
		if err != nil {
			return err
		}
		out.Line(string(b))
		return nil
	}
	out.Line("Activity | Personal information | Recipients | Outside Quebec | Retention")
	for _, a := range export.Activities {
		var columns, recipients, places []string
		for _, d := range a.PersonalData {
			columns = append(columns, d.Table+"."+d.Column)
		}
		for _, r := range a.Recipients {
			recipients = append(recipients, r.Name)
		}
		for _, pl := range a.OutsideQuebec {
			places = append(places, pl.Place)
		}
		out.Linef("%s | %s | %s | %s | %s", a.Name, joined(columns), joined(recipients), joined(places), cmp.Or(a.Retention, "-"))
	}
	gaps, err := p.Gaps(ctx)
	if err != nil {
		return err
	}
	for _, gap := range gaps {
		out.Warn(gap)
	}
	return nil
}

// Migrations creates quebec_processing_activities; Register adds it.
var Migrations = []db.Migration{{Name: "2026_12_07_999500_create_quebec_processing_activities_table", Run: func(ctx context.Context) error {
	return schema.Create(ctx, "quebec_processing_activities", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Text("purpose")
		t.JSON("persons").Nullable()
		t.JSON("data_categories").Nullable()
		// Privacy models processed by this activity: their declared columns join the export.
		t.JSON("models").Nullable()
		t.JSON("recipients").Nullable()
		t.JSON("outside_quebec").Nullable()
		t.String("retention").Nullable()
		t.Text("security_measures").Nullable()
		t.Timestamps()
	})
}}}
