package main

import (
	"context"
	"net/http"
	"time"

	"github.com/jonathanschwarzhaupt/home-blog/ui/templ/pages/blog"
)

// experience renders the CV-style timeline. Its content lives in code
// (ui/templ/pages/blog/site_copy.go), not the database: it changes a few
// times a year, and git is the edit history it needs. Only the skills come
// from the database, the same ones About shows.
func (app *application) experience(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	skills, ok := app.listSkillsOrServerError(ctx, w, r)
	if !ok {
		return
	}

	app.render(w, r, http.StatusOK, blog.Experience(blog.GroupSkills(skills)))
}
