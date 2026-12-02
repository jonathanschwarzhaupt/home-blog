package blog

// The copy for the pages that aren't backed by the database: the me card,
// Experience and Work with me. It changes a few times a year, so it lives
// here, and git is its edit history. Most of it is still placeholder text
// from the Paper designs.

const (
	// Headline is the one sentence the site leads with, on Home and on the
	// author card under every Note.
	Headline = "I build the data function at fast-growing healthtech companies."
	homeRole = "Data engineer · Munich"
	homeBio  = "Pipelines, a warehouse and reporting your team can trust, kept simple enough to run."
)

// fact is one row of the Now / Before / Eigenbau list on Home and About.
// tip, when set, explains the label on hover (Eigen UI's data-tip).
type fact struct {
	label string
	tip   string
	lead  string // bold first word(s) of the value, may be empty
	value string
}

var facts = []fact{
	{label: "Now", value: "Data and platform engineering at a healthtech SaaS"},
	{label: "Before", value: "DevOps engineer, business degree"},
	{label: "Eigenbau", tip: "German: self-built", lead: "Eigen", value: ", a data platform that runs on one server you own. I write up every step."},
}

// role is one position on the Experience page; the newest comes first.
// highlights are the pieces of work inside the role worth naming. They are
// not Projects (the domain term for a curated collection of Posts).
type role struct {
	period     string
	current    bool
	title      string
	company    string
	context    string // extra words after the company on Experience
	teaser     string // one line for the Home timeline
	highlights []highlight
}

// companyLine is the company, plus its context when there is one.
func (r role) companyLine() string {
	if r.context == "" {
		return r.company
	}
	return r.company + " · " + r.context
}

type highlight struct {
	name    string
	detail  string
	stack   string
	outcome string
}

var roles = []role{
	{
		period:  "2024 – now",
		current: true,
		title:   "Data & platform engineer",
		company: "Healthtech SaaS",
		context: "first data hire",
		teaser:  "Built the data function from zero: warehouse, pipelines and the reporting leadership runs the company on.",
		highlights: []highlight{
			{name: "Company metrics everyone agrees on", detail: "One modelled MRR in dbt with tests and owners. The board deck pulls from it.", stack: "dbt · Postgres", outcome: "3 → 1 MRR"},
			{name: "Clinical data pipeline with consent built in", detail: "Pseudonymised at the edge, every consent flag respected.", stack: "Python · Airbyte", outcome: "Monthly → daily"},
		},
	},
	{
		period:  "2022 – 2024",
		title:   "Platform engineer",
		company: "Healthtech SaaS",
		teaser:  "Moved the product onto Kubernetes and gave every team a path to production in a day.",
		highlights: []highlight{
			{name: "From VMs to Kubernetes, no maintenance window", detail: "Every service onto managed Kubernetes with GitOps, one at a time.", stack: "Kubernetes · Argo CD", outcome: "2 wks → 1 day"},
			{name: "Observability the on-call actually reads", detail: "Alerts cut to the ones that mean a customer is affected.", stack: "Grafana · SLOs", outcome: "−80% pages"},
		},
	},
	{
		period:  "2020 – 2022",
		title:   "DevOps engineer",
		company: "Consultancy",
		context: "insurance, retail",
		teaser:  "CI/CD, cloud migrations and on-call for clients in insurance and retail.",
		highlights: []highlight{
			{name: "Insurance core system to the cloud", detail: "A twenty-year-old policy system to AWS, with a regulator watching.", stack: "AWS · GitLab CI", outcome: "0 rollbacks"},
		},
	},
}

var education = struct {
	period, degree, detail string
}{
	period: "2016 – 2020",
	degree: "B.Sc. Business Administration",
	detail: "Where the interest in the numbers that run a company started.",
}

// offer is one card on Work with me. name is the Eigen word for it.
type offer struct {
	name     string
	duration string
	title    string
	body     string
	pricing  string
}

var offers = []offer{
	{name: "Eigenwert", duration: "2 weeks", title: "Data readiness review", body: "I look at your systems, your questions and your team. You get a written plan: what to build first, what to buy, what to skip, and who to hire.", pricing: "Fixed price"},
	{name: "Eigenbau", duration: "8–12 weeks", title: "First data platform", body: "Ingestion, a modelled warehouse and the five dashboards that matter, with consent handled. Built with your team and handed over, documented.", pricing: "Weekly rate"},
	{name: "Eigenleistung", duration: "1–3 days", title: "Team training", body: "SQL, modelling and owning metrics, taught on your own data so it sticks. For analysts, product managers and the engineers who will run it.", pricing: "Per day"},
}

// offerTeasers are the short rows in the Work with me card that closes Home.
var offerTeasers = []struct{ title, body string }{
	{title: "Data readiness review", body: "Two weeks. What you have, what to build first, what to skip."},
	{title: "First data platform", body: "Pipelines, warehouse and reporting, handed over to your team."},
	{title: "Team training", body: "SQL, modelling and owning data, taught on your own numbers."},
}

const availability = "Taking two projects for spring 2027."

var steps = []struct{ title, body string }{
	{title: "A 30-minute call", body: "You describe where data hurts. I tell you honestly if I am the right person."},
	{title: "A one-page proposal", body: "Scope, price and what done looks like. No retainers."},
	{title: "Work in the open", body: "Weekly notes in your Slack, and everything handed over at the end."},
}

const aboutLede = "Business degree, then servers, then data. Now the person a company hires when it decides data deserves a team."
