package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/jonathanschwarzhaupt/home-blog/internal/assert"
	"github.com/jonathanschwarzhaupt/home-blog/internal/database"
	"github.com/jonathanschwarzhaupt/home-blog/internal/database/mocks"
)

// withDashboardQueries fills in the queries the admin dashboard summarises,
// on top of whatever m already sets: two posts, one featured of each, two
// projects, two About versions, three skills in two groups.
func withDashboardQueries(m *mocks.MockQuerier) *mocks.MockQuerier {
	saved := pgtype.Timestamptz{Time: time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC), Valid: true}
	m.ListPostsFunc = func(ctx context.Context) ([]database.Post, error) {
		return []database.Post{{ID: 2, Title: "Newest", Slug: "newest"}, {ID: 1, Title: "Older", Slug: "older"}}, nil
	}
	m.ListFeaturedPostsFunc = func(ctx context.Context) ([]database.Post, error) {
		return []database.Post{{ID: 2}}, nil
	}
	m.ListFeaturedProjectsFunc = func(ctx context.Context) ([]database.Project, error) {
		return []database.Project{{ID: 1}}, nil
	}
	m.ListProjectsByOrderFunc = func(ctx context.Context) ([]database.Project, error) {
		return []database.Project{{ID: 1, Name: "Eigen"}, {ID: 2, Name: "Homelab"}}, nil
	}
	m.ListAboutRevisionsFunc = func(ctx context.Context) ([]database.AboutRevision, error) {
		return []database.AboutRevision{{ID: 2, CreatedAt: saved}, {ID: 1, CreatedAt: saved}}, nil
	}
	m.ListSkillsByOrderFunc = func(ctx context.Context) ([]database.Skill, error) {
		return []database.Skill{{Category: "Data", Name: "dbt"}, {Category: "Data", Name: "SQL"}, {Category: "Ops", Name: "k8s"}}, nil
	}
	return m
}

func TestAdminDashboard_LinksToEveryAdminAction(t *testing.T) {
	app := newTestApplicationWithDB(withDashboardQueries(&mocks.MockQuerier{}))

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	rs, err := http.Get(ts.URL + "/admin")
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
	assert.StringContains(t, html, `href="/posts/new"`)
	assert.StringContains(t, html, `href="/projects/new"`)
	assert.StringContains(t, html, `href="/admin/featured"`)
	assert.StringContains(t, html, `href="/admin/stats"`)
	assert.StringContains(t, html, `href="/admin/order"`)
	assert.StringContains(t, html, `href="/admin/about/edit"`)
	assert.StringContains(t, html, `href="/admin/skills"`)
}

func TestAdminDashboard_SummarisesNotesAndCuration(t *testing.T) {
	app := newTestApplicationWithDB(withDashboardQueries(&mocks.MockQuerier{}))

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	rs, err := http.Get(ts.URL + "/admin")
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
	assert.StringContains(t, html, `href="/posts/newest/edit"`)
	assert.StringContains(t, html, "2 published")
	assert.StringContains(t, html, "1 note and 1 project")
	assert.StringContains(t, html, "Eigen first, then Homelab.")
	assert.StringContains(t, html, "1 earlier version to restore")
	assert.StringContains(t, html, "3 skills in 2 groups")
}

func TestAdminDashboard_NotFoundInPublicMode(t *testing.T) {
	app := newTestPublicApplicationWithDB(nil)

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	rs, err := http.Get(ts.URL + "/admin")
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	assert.Equal(t, rs.StatusCode, http.StatusNotFound)
}
