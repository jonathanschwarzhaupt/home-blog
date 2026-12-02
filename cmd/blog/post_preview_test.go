package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/jonathanschwarzhaupt/home-blog/internal/assert"
	"github.com/jonathanschwarzhaupt/home-blog/internal/database"
	"github.com/jonathanschwarzhaupt/home-blog/internal/database/mocks"
)

func TestPostPreview_RendersTheFormAsTheNoteWithoutSaving(t *testing.T) {
	mockDB := &mocks.MockQuerier{
		GetProjectsByIDsFunc: func(ctx context.Context, ids []int64) ([]database.Project, error) {
			return []database.Project{{ID: 3, Name: "Homelab", Slug: "homelab"}}, nil
		},
		// No Insert/Update funcs: a call to either would panic the test.
	}

	app := newTestApplicationWithDB(mockDB)

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	form := url.Values{}
	form.Set("title", "Draft title")
	form.Set("so_what", "Why it matters")
	form.Set("body", "## A heading\n\nSome *emphasis*.")
	form.Set("tags", "go, homelab")
	form.Add("project_ids", "3")

	rs, err := ts.Client().PostForm(ts.URL+"/admin/preview", form)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	body, err := io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}

	html := string(body)
	assert.Equal(t, rs.StatusCode, http.StatusOK)
	assert.StringContains(t, html, "Draft title")
	assert.StringContains(t, html, "Why it matters")
	assert.StringContains(t, html, "<em>emphasis</em>")
	assert.StringContains(t, html, "Project: Homelab")
	assert.StringContains(t, html, "Preview · not saved")
}

func TestPostPreview_NotFoundInPublicMode(t *testing.T) {
	app := newTestPublicApplicationWithDB(nil)

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	rs, err := ts.Client().PostForm(ts.URL+"/admin/preview", url.Values{"title": {"x"}})
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	assert.NotEqual(t, rs.StatusCode, http.StatusOK)
}
