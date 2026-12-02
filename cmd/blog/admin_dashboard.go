package main

import (
	"context"
	"net/http"
	"time"

	"github.com/jonathanschwarzhaupt/home-blog/internal/models"
	"github.com/jonathanschwarzhaupt/home-blog/ui/templ/pages/admin"
)

// recentPostCount is how many of the newest notes the dashboard lists.
const recentPostCount = 5

func (app *application) adminDashboard(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	data, err := app.dashboardData(ctx)
	if err != nil {
		app.serverError(w, r, models.WrapDBError(err))
		return
	}

	flash := app.sessionManager.PopString(r.Context(), "flash")
	app.render(w, r, http.StatusOK, admin.Dashboard(data, flash))
}

// dashboardData gathers what the dashboard summarises: the newest notes
// and the state of each thing Curate links to. Several small queries; fine
// for a page only I load.
func (app *application) dashboardData(ctx context.Context) (admin.DashboardData, error) {
	var data admin.DashboardData

	posts, err := app.db.ListPosts(ctx)
	if err != nil {
		return data, err
	}
	data.PostCount = len(posts)
	data.RecentPosts = postsFromDatabase(posts[:min(recentPostCount, len(posts))])

	featuredPosts, err := app.db.ListFeaturedPosts(ctx)
	if err != nil {
		return data, err
	}
	featuredProjects, err := app.db.ListFeaturedProjects(ctx)
	if err != nil {
		return data, err
	}
	data.FeaturedPosts, data.FeaturedProjects = len(featuredPosts), len(featuredProjects)

	projects, err := app.db.ListProjectsByOrder(ctx)
	if err != nil {
		return data, err
	}
	data.ProjectsInOrder = projectsFromDatabase(projects)

	revisions, err := app.db.ListAboutRevisions(ctx)
	if err != nil {
		return data, err
	}
	data.AboutRevisions = len(revisions)
	if len(revisions) > 0 {
		data.AboutSavedAt = revisions[0].CreatedAt.Time
	}

	skills, err := app.db.ListSkillsByOrder(ctx)
	if err != nil {
		return data, err
	}
	categories := make(map[string]bool)
	for _, s := range skills {
		categories[s.Category] = true
	}
	data.Skills, data.SkillGroups = len(skills), len(categories)

	return data, nil
}
