package blog

// The copy for the pages that aren't backed by the database: the me card,
// Experience and Work with me. It changes a few times a year, so it lives
// here, and git is its edit history. Work with me is still placeholder
// text from the Paper designs, and stays hidden until BLOG_FREELANCE is on.

const (
	// Headline is the one sentence the site leads with, on Home and on the
	// author card under every Note.
	Headline = "I build data and AI products close to the business, where I can see the impact."
	homeRole = "Data engineer turned founding engineer"
	homeBio  = "Mostly data-driven applications that go a step further than the Power BI report. On the side I break things in my homelab and write down what I learn."
)

// fact is one row of the Now / Before / Next list on Home and About.
// tip, when set, explains the label on hover (Eigen UI's data-tip).
type fact struct {
	label string
	tip   string
	lead  string // bold first word(s) of the value, may be empty
	value string
}

var facts = []fact{
	{label: "Now", value: "Founding engineer at MediPulse, building up data and AI for medical practices"},
	{label: "Before", value: "Senior data engineer at OMMAX, a digital consultancy"},
	{label: "Next", lead: "Eigen", value: ", a small data platform on one server you own. Planned for 2027."},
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
	return r.company + ", " + r.context
}

type highlight struct {
	name   string
	detail string
	stack  string
}

var roles = []role{
	{
		period:  "2026 – now",
		current: true,
		title:   "Founding engineer",
		company: "MediPulse",
		context: "healthtech",
		teaser:  "Building up the data function for ML and AI in a startup that already runs on data, for about 300 medical practices.",
		highlights: []highlight{
			{name: "Categorising bank transactions", detail: "An ML model that sorts each practice's bank transactions into categories. Live with customers.", stack: "ML, Python"},
			{name: "A data API in the existing backend", detail: "I own the backend code and integration that slot the new data function into the existing domain-driven, event-driven architecture.", stack: "Go, DDD, AWS"},
			{name: "Cash flow forecasting", detail: "Forecasts from a practice's income and spending, so it can see a tight month coming. In progress.", stack: "Forecasting"},
		},
	},
	{
		period:  "2023 – 2026",
		title:   "Senior data engineer",
		company: "OMMAX",
		context: "digital consultancy",
		teaser:  "Built and ran data platforms for clinic groups, plus the internal reporting the partners steer the firm with.",
		highlights: []highlight{
			{name: "Data platform for a beauty clinic chain", detail: "Led a six-figure project and a team of four. The dashboards save three person-days a month, and the client now sets its targets with them.", stack: "Power BI, Python"},
			{name: "Internal reporting for the partners", detail: "Profitability, margins and utilisation for about 300 employees. The partners use it for reviews, strategy and investor reporting.", stack: "Airflow, Redshift, Tableau"},
			{name: "Reporting for 35+ dermatology clinics", detail: "Ran the group's production data platform on Azure for over two years, and coached their team until they could run it themselves.", stack: "Azure Synapse"},
			{name: "An AI agent for due diligence", detail: "Built with the transaction advisory team, from the first problem to roll-out. Saves 10+ consultant hours per project.", stack: "AI agents"},
			{name: "The Small Data Chapter", detail: "Started an internal group for small, open-source tools, because most of our clients didn't need a distributed warehouse.", stack: "DuckDB"},
		},
	},
	{
		period:  "2021 – 2022",
		title:   "Analytics intern",
		company: "OMMAX",
		context: "during my master's",
		teaser:  "Built the firm's first KPI benchmark in Tableau. 200+ people a month were using it.",
		highlights: []highlight{
			{name: "The firm's first KPI benchmark", detail: "Project and KPI data from 350+ anonymised companies, presented to the C-level and used by 200+ people a month.", stack: "Tableau"},
			{name: "The sale of a German food startup", detail: "Competitor and digital KPI analysis across Europe for a company with about €60m in revenue.", stack: "Due diligence"},
		},
	},
}

var education = struct {
	period, degree, detail string
}{
	period: "2016 – 2022",
	degree: "M.Sc. International Management, then M.Sc. Business Analytics, Esade",
	detail: "Before that, a B.Sc. in International Management in Hamburg, with a term at Boston University. The analytics master is where I found out I liked the technical side a lot more than expected.",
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

const aboutLede = "Business degree, then data engineering at a consultancy, now founding engineer at a startup. No CS degree, lots of learning on the go."
