package blog

import (
	"strconv"
	"strings"
	"time"

	"github.com/jonathanschwarzhaupt/home-blog/internal/models"
)

// FormatPostDate renders a Post's PublishedAt as an ISO date: the
// machine-readable datetime on every <time>, and the value admin forms use.
func FormatPostDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// FormatShortDate is the date at the end of a note row: "Nov 28" within
// the current year, "Nov 28, 2025" before it.
func FormatShortDate(t time.Time) string {
	if t.Year() == time.Now().Year() {
		return t.Format("Jan 2")
	}
	return t.Format("Jan 2, 2006")
}

// FormatLongDate is the date under a Note's title: "Nov 28, 2026".
func FormatLongDate(t time.Time) string {
	return t.Format("Jan 2, 2006")
}

// readingTime estimates minutes to read a markdown body at 220 words a
// minute, never less than one.
func readingTime(body string) string {
	minutes := len(strings.Fields(body)) / 220
	if minutes < 1 {
		minutes = 1
	}
	return strconv.Itoa(minutes) + " min"
}

// monthGroup is a run of Posts published in the same month, for the Notes
// index. Posts keep the order they came in, so newest-first input gives
// newest-first groups.
type monthGroup struct {
	label string // "November 2026"
	posts []models.Post
}

func groupByMonth(posts []models.Post) []monthGroup {
	var groups []monthGroup
	for _, p := range posts {
		label := p.PublishedAt.Format("January 2006")
		if len(groups) == 0 || groups[len(groups)-1].label != label {
			groups = append(groups, monthGroup{label: label})
		}
		groups[len(groups)-1].posts = append(groups[len(groups)-1].posts, p)
	}
	return groups
}
