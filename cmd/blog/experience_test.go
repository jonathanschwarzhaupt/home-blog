package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jonathanschwarzhaupt/home-blog/internal/assert"
	"github.com/jonathanschwarzhaupt/home-blog/internal/database"
	"github.com/jonathanschwarzhaupt/home-blog/internal/database/mocks"
)

func TestExperience_RendersRolesAndSkillsFromDatabase(t *testing.T) {
	mockDB := &mocks.MockQuerier{
		ListSkillsByOrderFunc: func(ctx context.Context) ([]database.Skill, error) {
			return []database.Skill{
				{ID: 1, Category: "Data", Name: "dbt", OrderKey: 1},
				{ID: 2, Category: "Data", Name: "Postgres", OrderKey: 2},
			}, nil
		},
	}

	app := newTestPublicApplicationWithDB(mockDB)

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	rs, err := http.Get(ts.URL + "/experience")
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	body, err := io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, rs.StatusCode, http.StatusOK)

	html := string(body)
	assert.StringContains(t, html, `<a href="/experience" class="site-nav-link" aria-current="page">`)
	assert.StringContains(t, html, "Data &amp; platform engineer")
	assert.StringContains(t, html, "dbt, Postgres")
}

func TestExperience_SkillsErrorIsServerError(t *testing.T) {
	mockDB := &mocks.MockQuerier{
		ListSkillsByOrderFunc: func(ctx context.Context) ([]database.Skill, error) {
			return nil, errors.New("boom")
		},
	}

	app := newTestPublicApplicationWithDB(mockDB)

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	rs, err := http.Get(ts.URL + "/experience")
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	assert.Equal(t, rs.StatusCode, http.StatusInternalServerError)
}
