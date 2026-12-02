package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jonathanschwarzhaupt/home-blog/internal/assert"
	"github.com/jonathanschwarzhaupt/home-blog/internal/database/mocks"
)

func TestWorkWithMe_RendersOffersAndContact(t *testing.T) {
	app := newTestPublicApplicationWithDB(&mocks.MockQuerier{})

	ts := httptest.NewServer(app.routes())
	defer ts.Close()

	rs, err := http.Get(ts.URL + "/work-with-me")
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
	assert.StringContains(t, html, `<a href="/work-with-me" class="site-nav-link" aria-current="page">`)
	assert.StringContains(t, html, "Data readiness review")
	assert.StringContains(t, html, `data-copy="jonathan.schwarzhaupt@gmail.com"`)
}
