package main

import (
	"context"
	"net/http"
	"time"

	"github.com/jonathanschwarzhaupt/home-blog/internal/markdown"
	"github.com/jonathanschwarzhaupt/home-blog/internal/models"
	"github.com/jonathanschwarzhaupt/home-blog/ui/templ/pages/admin"
	"github.com/jonathanschwarzhaupt/home-blog/ui/templ/pages/blog"
)

// postPreview renders the note editor's form as the published note would
// look, without saving anything. The editor's Preview button posts here
// into a new tab (formaction/formtarget), so the editor keeps its state.
// The post has no slug, which is how PostView knows it is a preview.
func (app *application) postPreview(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	var form admin.PostForm
	if err := app.formDecoder.Decode(&form, r.PostForm); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	publishedAt := time.Now()
	if parsed, ok := parseOptionalDate(form.PublishedAt); ok && parsed.Valid {
		publishedAt = parsed.Time
	}

	post := models.Post{
		Title:       form.Title,
		Body:        form.Body,
		SoWhat:      form.SoWhat,
		Tags:        splitTags(form.Tags),
		PublishedAt: publishedAt,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var projects []models.Project
	if len(form.ProjectIDs) > 0 {
		dbProjects, err := app.db.GetProjectsByIDs(ctx, form.ProjectIDs)
		if err != nil {
			app.serverError(w, r, models.WrapDBError(err))
			return
		}
		projects = projectsFromDatabase(dbProjects)
	}

	bodyHTML, err := markdown.Render(post.Body)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	app.render(w, r, http.StatusOK, blog.PostView(post, projects, bodyHTML))
}
