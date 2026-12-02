package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jonathanschwarzhaupt/home-blog/internal/database"
	"github.com/jonathanschwarzhaupt/home-blog/internal/models"
	"github.com/jonathanschwarzhaupt/home-blog/ui/templ/pages/admin"
)

func (app *application) projectEdit(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	dbProject, err := app.db.GetProjectBySlug(ctx, slug)
	if err != nil {
		err = models.WrapDBError(err)
		if errors.Is(err, models.ErrNoRecord) {
			app.notFound(w)
			return
		}
		app.serverError(w, r, err)
		return
	}

	form := admin.ProjectEditForm{
		Description: dbProject.Description,
		OrderKey:    formatOrderKey(dbProject.OrderKey),
		CreatedAt:   dbProject.CreatedAt.Time.Format("2006-01-02"),
	}

	flash := app.sessionManager.PopString(r.Context(), "flash")
	app.renderProjectEdit(ctx, w, r, http.StatusOK, form, dbProject, flash)
}

// renderProjectEdit renders the editor with what it shows besides the form:
// the project's siblings in order (for Position) and its note count (for
// Delete's warning).
func (app *application) renderProjectEdit(ctx context.Context, w http.ResponseWriter, r *http.Request, status int, form admin.ProjectEditForm, dbProject database.Project, flash string) {
	siblings, ok := app.listProjectsByOrderOrServerError(ctx, w, r)
	if !ok {
		return
	}
	posts, err := app.db.ListPostsByProjectSlug(ctx, dbProject.Slug)
	if err != nil {
		app.serverError(w, r, models.WrapDBError(err))
		return
	}
	app.render(w, r, status, admin.ProjectEdit(form, models.ProjectFromDatabase(dbProject), siblings, len(posts), flash))
}

// movedOrderKey is the order key that moves the project at index i of
// keys (sorted, lowest first) one place up or down: halfway between the
// two neighbours it lands between, or one past the end. ok is false when
// it is already first (up) or last (down).
func movedOrderKey(keys []float64, i int, up bool) (key float64, ok bool) {
	switch {
	case up && i <= 0, !up && i >= len(keys)-1:
		return 0, false
	case up && i == 1:
		return keys[0] - 1, true
	case up:
		return (keys[i-2] + keys[i-1]) / 2, true
	case i == len(keys)-2:
		return keys[i+1] + 1, true
	default:
		return (keys[i+1] + keys[i+2]) / 2, true
	}
}

func (app *application) projectUpdate(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	if err := r.ParseForm(); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	var form admin.ProjectEditForm
	if err := app.formDecoder.Decode(&form, r.PostForm); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	orderKey, ok := parseOrderKey(form.OrderKey)
	form.CheckField(ok, "order_key", "Must be a number")

	createdAt, ok := parseOptionalDate(form.CreatedAt)
	form.CheckField(ok, "created_at", "Must be a valid date")
	form.CheckField(form.CreatedAt != "", "created_at", "This field cannot be blank")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Look up the project by the URL's slug to get both its authoritative ID
	// (never trust a client-submitted id) and its Name for re-rendering the
	// form on a validation failure — same reasoning as postUpdate.
	dbProject, err := app.db.GetProjectBySlug(ctx, slug)
	if err != nil {
		err = models.WrapDBError(err)
		if errors.Is(err, models.ErrNoRecord) {
			app.notFound(w)
			return
		}
		app.serverError(w, r, err)
		return
	}

	if !form.Valid() {
		app.renderProjectEdit(ctx, w, r, http.StatusUnprocessableEntity, form, dbProject, "")
		return
	}

	// Move up/down are submit buttons in the same form: save the other
	// fields too, with the order key that puts it one place over.
	flash := "Project updated"
	if form.Move == "up" || form.Move == "down" {
		siblings, ok := app.listProjectsByOrderOrServerError(ctx, w, r)
		if !ok {
			return
		}
		keys := make([]float64, len(siblings))
		index := -1
		for i, p := range siblings {
			keys[i] = p.OrderKey
			if p.ID == dbProject.ID {
				index = i
			}
		}
		if moved, ok := movedOrderKey(keys, index, form.Move == "up"); ok {
			orderKey = moved
			flash = "Moved " + form.Move
		}
	}

	_, err = app.db.UpdateProject(ctx, database.UpdateProjectParams{
		Description: form.Description,
		OrderKey:    orderKey,
		CreatedAt:   createdAt,
		ID:          dbProject.ID,
	})
	if err != nil {
		app.serverError(w, r, models.WrapDBError(err))
		return
	}

	app.sessionManager.Put(r.Context(), "flash", flash)
	http.Redirect(w, r, "/projects/"+slug+"/edit", http.StatusSeeOther)
}
