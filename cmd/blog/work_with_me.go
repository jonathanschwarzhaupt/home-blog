package main

import (
	"net/http"

	"github.com/jonathanschwarzhaupt/home-blog/ui/templ/pages/blog"
)

// workWithMe renders the freelance page. Static content, like experience.
func (app *application) workWithMe(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, blog.WorkWithMe())
}
