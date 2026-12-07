package quebecgovernance

import (
	"cmp"
	"context"
	"fmt"
	"html"
	"slices"
	"strings"
	"time"
)

// Locale is the language of the privacy policy.
type Locale string

const (
	En Locale = "en"
	Fr Locale = "fr"
)

type texts struct {
	title, updatedAt, business, businessText, address, contact, personInCharge, policies, processing,
	purpose, data, sensitive, persons, recipients, outsideQuebec, retention, none, profiling, rights,
	rightsIntro, rightsRequest, rightsContact, complaint string
	rightsList []string
	roles      map[string]string
}

var en = texts{
	title:          "Privacy policy",
	updatedAt:      "Last updated on :date.",
	business:       "Who is responsible for your information",
	businessText:   ":name is responsible for protecting the personal information described in this policy.",
	address:        "Address",
	contact:        "Contact",
	personInCharge: "Person in charge of the protection of personal information",
	policies:       "Our governance policies and practices:",
	processing:     "How we use your information",
	purpose:        "Purpose",
	data:           "Information",
	sensitive:      "sensitive",
	persons:        "Whose information",
	recipients:     "Shared with",
	outsideQuebec:  "Communicated outside Quebec",
	retention:      "How long we keep it",
	none:           "No processing activities registered yet.",
	profiling:      "We use technology that can identify, locate or profile you. It is off by default; you can activate it.",
	rights:         "Your rights",
	rightsIntro:    "Under the Act respecting the protection of personal information in the private sector, you have the right to:",
	rightsList: []string{
		"Access your personal information (s. 27)",
		"Receive the computerized information you provided in a structured, commonly used technological format (s. 27)",
		"Have inaccurate, incomplete or equivocal information rectified, and outdated or unjustified information deleted (s. 28)",
		"Have the dissemination of your information stopped or a hyperlink de-indexed (s. 28.1)",
		"Be informed of a decision based exclusively on automated processing, and of the information, reasons and factors behind it (s. 12.1)",
		"Withdraw your consent at any time (s. 9.1)",
	},
	rightsRequest: "Make a request",
	rightsContact: "To exercise your rights, contact the person in charge of the protection of personal information. We answer in writing within 30 days.",
	complaint:     "If you disagree with our answer, you can apply to the",
	roles:         map[string]string{"service_provider": "service provider", "third_party": "third party", "public_body": "public body"},
}

var fr = texts{
	title:          "Politique de confidentialité",
	updatedAt:      "Dernière mise à jour le :date.",
	business:       "Qui est responsable de vos renseignements",
	businessText:   ":name est responsable de la protection des renseignements personnels décrits dans cette politique.",
	address:        "Adresse",
	contact:        "Contact",
	personInCharge: "Responsable de la protection des renseignements personnels",
	policies:       "Nos politiques et pratiques de gouvernance :",
	processing:     "Comment nous utilisons vos renseignements",
	purpose:        "Fin",
	data:           "Renseignements",
	sensitive:      "sensible",
	persons:        "Personnes concernées",
	recipients:     "Communiqués à",
	outsideQuebec:  "Communiqués à l'extérieur du Québec",
	retention:      "Durée de conservation",
	none:           "Aucune activité de traitement enregistrée pour l'instant.",
	profiling:      "Nous utilisons une technologie permettant de vous identifier, de vous localiser ou d'effectuer un profilage. Elle est désactivée par défaut; vous pouvez l'activer.",
	rights:         "Vos droits",
	rightsIntro:    "En vertu de la Loi sur la protection des renseignements personnels dans le secteur privé, vous avez le droit :",
	rightsList: []string{
		"d'accéder à vos renseignements personnels (art. 27);",
		"de recevoir les renseignements informatisés que vous avez fournis dans un format technologique structuré et couramment utilisé (art. 27);",
		"de faire rectifier un renseignement inexact, incomplet ou équivoque, et de faire supprimer un renseignement périmé ou non justifié (art. 28);",
		"de faire cesser la diffusion de vos renseignements ou de faire désindexer un hyperlien (art. 28.1);",
		"d'être informé d'une décision fondée exclusivement sur un traitement automatisé, ainsi que des renseignements, raisons et facteurs qui la sous-tendent (art. 12.1);",
		"de retirer votre consentement en tout temps (art. 9.1).",
	},
	rightsRequest: "Faire une demande",
	rightsContact: "Pour exercer vos droits, communiquez avec le responsable de la protection des renseignements personnels. Nous répondons par écrit dans les 30 jours.",
	complaint:     "Si vous êtes en désaccord avec notre réponse, vous pouvez vous adresser à la",
	roles:         map[string]string{"service_provider": "fournisseur de services", "third_party": "tiers", "public_body": "organisme public"},
}

func textsOf(locale Locale) *texts {
	if locale == Fr {
		return &fr
	}
	return &en
}

var e = html.EscapeString

func address(t *texts, person PersonInCharge, label string) string {
	if person.Title == "" && person.Email == "" {
		return ""
	}
	var out strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&out, format, args...) }
	w(`<address class="quebec-person-in-charge">%s:`, e(cmp.Or(label, t.personInCharge)))
	if person.Name != "" {
		w(" <span>%s</span>", e(person.Name))
	}
	if person.Title != "" {
		comma := ""
		if person.Name != "" {
			comma = ", "
		}
		w("<span>%s%s</span>", comma, e(person.Title))
	}
	if person.Email != "" {
		w(` &middot; <a href="mailto:%[1]s">%[1]s</a>`, e(person.Email))
	}
	if person.Phone != "" {
		digits := strings.Map(func(r rune) rune {
			if r == '+' || (r >= '0' && r <= '9') {
				return r
			}
			return -1
		}, person.Phone)
		w(` &middot; <a href="tel:%s">%s</a>`, digits, e(person.Phone))
	}
	out.WriteString("</address>")
	return out.String()
}

// PersonInChargeHTML is the person in charge as an HTML <address class="quebec-person-in-charge">,
// empty while neither a title nor an email is set; label empty = the default one. Publish it on
// your website (s. 3.1).
func (p *Package) PersonInChargeHTML(locale Locale, label string) string {
	return address(textsOf(locale), p.config.PersonInCharge, label)
}

// PrivacyPolicy renders the privacy policy as an HTML <article class="quebec-privacy-policy">: the
// business and the person in charge, the governance policies, each activity, the profiling notice
// when a column is collected with profiling technology (s. 8.1), the rights (ss. 9.1, 12.1, 27 to
// 28.1) and the CAI. rightsURL links to where requests are made; empty, the person in charge is
// the contact.
func (p *Package) PrivacyPolicy(ctx context.Context, locale Locale, rightsURL string) (string, error) {
	t := textsOf(locale)
	export, err := p.Export(ctx)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&out, format, args...) }

	w(`<article class="quebec-privacy-policy"><h2>%s</h2>`, e(t.title))
	if !export.UpdatedAt.IsZero() {
		w("<p>%s</p>", e(strings.ReplaceAll(t.updatedAt, ":date", export.UpdatedAt.Format(time.DateOnly))))
	}

	w("<section><h3>%s</h3>", e(t.business))
	if name := export.Business.Name; name != "" {
		w("<p>%s</p>", e(strings.ReplaceAll(t.businessText, ":name", name)))
	}
	out.WriteString("<ul>")
	for _, item := range [][2]string{{t.address, export.Business.Address}, {t.contact, export.Business.Contact}} {
		if item[1] != "" {
			w("<li>%s: %s</li>", e(item[0]), e(item[1]))
		}
	}
	out.WriteString("</ul>")
	out.WriteString(address(t, export.PersonInCharge, ""))
	if len(export.Policies) > 0 {
		w("<p>%s</p><ul>", e(t.policies))
		for _, policy := range export.Policies {
			if policy.URL != "" {
				w(`<li><a href="%s">%s</a></li>`, e(policy.URL), e(policy.Name))
			} else {
				w("<li>%s</li>", e(policy.Name))
			}
		}
		out.WriteString("</ul>")
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3>", e(t.processing))
	if len(export.Activities) == 0 {
		w("<p>%s</p>", e(t.none))
	}
	entry := func(term, value string) { w("<dt>%s</dt><dd>%s</dd>", e(term), e(value)) }
	profiling := false
	for _, a := range export.Activities {
		w("<section><h4>%s</h4><dl>", e(a.Name))
		entry(t.purpose, a.Purpose)
		data := slices.Clone(a.DataCategories)
		for _, d := range a.PersonalData {
			profiling = profiling || d.Profiling
			column := strings.ReplaceAll(d.Column, "_", " ")
			if d.Category == "sensitive" {
				column += " (" + t.sensitive + ")"
			}
			if !slices.Contains(data, column) {
				data = append(data, column)
			}
		}
		if len(data) > 0 {
			entry(t.data, strings.Join(data, ", "))
		}
		if len(a.Persons) > 0 {
			entry(t.persons, strings.Join(a.Persons, ", "))
		}
		if len(a.Recipients) > 0 {
			var names []string
			for _, r := range a.Recipients {
				if r.Role == "" {
					names = append(names, r.Name)
				} else {
					names = append(names, r.Name+" ("+cmp.Or(t.roles[r.Role], r.Role)+")")
				}
			}
			entry(t.recipients, strings.Join(names, ", "))
		}
		if len(a.OutsideQuebec) > 0 {
			var places []string
			for _, pl := range a.OutsideQuebec {
				places = append(places, pl.Place)
			}
			entry(t.outsideQuebec, strings.Join(places, ", "))
		}
		if a.Retention != "" {
			entry(t.retention, a.Retention)
		}
		out.WriteString("</dl></section>")
	}
	if profiling {
		w("<p>%s</p>", e(t.profiling))
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3><p>%s</p><ul>", e(t.rights), e(t.rightsIntro))
	for _, right := range t.rightsList {
		w("<li>%s</li>", e(right))
	}
	out.WriteString("</ul>")
	if rightsURL != "" {
		w(`<p><a href="%s">%s</a></p>`, e(rightsURL), e(t.rightsRequest))
	} else {
		w("<p>%s</p>", e(t.rightsContact))
	}
	authority := p.config.Authority
	if authority.URL != "" {
		w(`<p>%s <a href="%s">%s</a>.</p>`, e(t.complaint), e(authority.URL), e(authority.Name))
	} else {
		w("<p>%s %s.</p>", e(t.complaint), e(authority.Name))
	}
	out.WriteString("</section></article>")
	return out.String(), nil
}
