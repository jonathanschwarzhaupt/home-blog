package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/jonathanschwarzhaupt/home-blog/internal/assert"
	"github.com/jonathanschwarzhaupt/home-blog/internal/database"
	"github.com/jonathanschwarzhaupt/home-blog/internal/database/mocks"
)

func TestProjectDelete_Valid(t *testing.T) {
	var gotID int64
	var gotSlug string

	mockDB := &mocks.MockQuerier{
		GetProjectBySlugFunc: func(ctx context.Context, slug string) (database.Project, error) {
			gotSlug = slug
			return database.Project{ID: 42, Slug: slug}, nil
		},
		DeleteProjectFunc: func(ctx context.Context, id int64) (int64, error) {
			gotID = id
			return 1, nil
		},
	}

	app := newTestApplicationWithDB(mockDB)

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	client := ts.Client()
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	rs, err := client.Post(ts.URL+"/projects/homelab/delete", "application/x-www-form-urlencoded", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	assert.Equal(t, rs.StatusCode, http.StatusSeeOther)
	assert.Equal(t, rs.Header.Get("Location"), "/admin")
	assert.Equal(t, gotSlug, "homelab")
	assert.Equal(t, gotID, int64(42))
}

func TestProjectDelete_NotFound_WhenProjectDoesNotExist(t *testing.T) {
	deleteCallCount := 0

	mockDB := &mocks.MockQuerier{
		GetProjectBySlugFunc: func(ctx context.Context, slug string) (database.Project, error) {
			return database.Project{}, pgx.ErrNoRows
		},
		DeleteProjectFunc: func(ctx context.Context, id int64) (int64, error) {
			deleteCallCount++
			return 0, nil
		},
	}

	app := newTestApplicationWithDB(mockDB)

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	rs, err := http.Post(ts.URL+"/projects/does-not-exist/delete", "application/x-www-form-urlencoded", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	assert.Equal(t, rs.StatusCode, http.StatusNotFound)
	assert.Equal(t, deleteCallCount, 0)
}

func TestProjectDelete_NotFound_WhenAlreadyDeletedConcurrently(t *testing.T) {
	mockDB := &mocks.MockQuerier{
		GetProjectBySlugFunc: func(ctx context.Context, slug string) (database.Project, error) {
			return database.Project{ID: 42, Slug: slug}, nil
		},
		DeleteProjectFunc: func(ctx context.Context, id int64) (int64, error) {
			// Someone else already deleted this row between our
			// GetProjectBySlug and this DeleteProject — zero rows affected,
			// no error.
			return 0, nil
		},
	}

	app := newTestApplicationWithDB(mockDB)

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	rs, err := http.Post(ts.URL+"/projects/homelab/delete", "application/x-www-form-urlencoded", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	assert.Equal(t, rs.StatusCode, http.StatusNotFound)
}

// TestProjectDelete_DoesNotDeletePosts documents the contract this feature
// exists to guarantee: deleting a project never calls anything that deletes
// posts. post_projects rows for the project cascade-delete at the database
// level (ON DELETE CASCADE on post_projects.project_id) — DeleteProject only
// ever targets the projects table.
func TestProjectDelete_DoesNotDeletePosts(t *testing.T) {
	deletePostCalled := false

	mockDB := &mocks.MockQuerier{
		GetProjectBySlugFunc: func(ctx context.Context, slug string) (database.Project, error) {
			return database.Project{ID: 42, Slug: slug}, nil
		},
		DeleteProjectFunc: func(ctx context.Context, id int64) (int64, error) {
			return 1, nil
		},
		DeletePostFunc: func(ctx context.Context, id int64) (int64, error) {
			deletePostCalled = true
			return 1, nil
		},
	}

	app := newTestApplicationWithDB(mockDB)

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	client := ts.Client()
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	rs, err := client.Post(ts.URL+"/projects/homelab/delete", "application/x-www-form-urlencoded", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	assert.Equal(t, rs.StatusCode, http.StatusSeeOther)
	assert.False(t, deletePostCalled)
}

// TestProjectDelete_FromProjectPage follows the project page's Delete form:
// the rendered form must POST to the delete route, and that route must
// delete the project.
func TestProjectDelete_FromProjectPage(t *testing.T) {
	var gotID int64

	mockDB := &mocks.MockQuerier{
		GetProjectBySlugFunc: func(ctx context.Context, slug string) (database.Project, error) {
			return database.Project{ID: 42, Name: "Home Plumbing", Slug: slug}, nil
		},
		ListPostsByProjectSlugFunc: func(ctx context.Context, slug string) ([]database.Post, error) {
			return []database.Post{}, nil
		},
		DeleteProjectFunc: func(ctx context.Context, id int64) (int64, error) {
			gotID = id
			return 1, nil
		},
	}

	app := newTestApplicationWithDB(mockDB)

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	client := ts.Client()
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	rs, err := client.Get(ts.URL + "/projects/home-plumbing")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(rs.Body)
	rs.Body.Close()
	if err != nil {
		t.Fatal(err)
	}

	form := regexp.MustCompile(`<form method="([^"]+)" action="([^"]+)" data-confirm=`).FindStringSubmatch(string(body))
	if form == nil {
		t.Fatal("no data-confirm form on the project page")
	}
	assert.Equal(t, form[1], "POST")
	assert.Equal(t, form[2], "/projects/home-plumbing/delete")

	rs, err = client.Post(ts.URL+form[2], "application/x-www-form-urlencoded", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	assert.Equal(t, rs.StatusCode, http.StatusSeeOther)
	assert.Equal(t, gotID, int64(42))
}

// TestSiteJS_SubmitsConfirmedForms pins the hand-off between eigen.js and
// site.js. eigen.js catches the click on a data-confirm element, stops it,
// asks in its own dialog, and on yes only dispatches eigen:confirmed — so
// unless site.js submits the form on that event, Delete asks and then does
// nothing.
func TestSiteJS_SubmitsConfirmedForms(t *testing.T) {
	app := newTestApplication()

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	rs, err := http.Get(ts.URL + "/static/js/site.js")
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	body, err := io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, rs.StatusCode, http.StatusOK)
	assert.StringContains(t, string(body), `addEventListener("eigen:confirmed"`)
	assert.StringContains(t, string(body), `.submit()`)
}
