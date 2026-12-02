package blog

import (
	"strings"
	"testing"
	"time"

	"github.com/jonathanschwarzhaupt/home-blog/internal/assert"
	"github.com/jonathanschwarzhaupt/home-blog/internal/models"
)

func TestFormatPostDate_RendersISOFormat(t *testing.T) {
	got := FormatPostDate(time.Date(2026, time.January, 22, 15, 4, 5, 0, time.UTC))
	assert.Equal(t, got, "2026-01-22")
}

func TestFormatShortDate_DropsYearOnlyWithinCurrentYear(t *testing.T) {
	thisYear := time.Now().Year()
	assert.Equal(t, FormatShortDate(time.Date(thisYear, time.November, 28, 0, 0, 0, 0, time.UTC)), "Nov 28")
	assert.Equal(t, FormatShortDate(time.Date(2020, time.March, 4, 0, 0, 0, 0, time.UTC)), "Mar 4, 2020")
}

func TestReadingTime_RoundsDownWithAOneMinuteFloor(t *testing.T) {
	assert.Equal(t, readingTime("just a few words"), "1 min")
	assert.Equal(t, readingTime(strings.Repeat("word ", 660)), "3 min")
}

func TestGroupByMonth_KeepsInputOrderAndSplitsOnMonthChange(t *testing.T) {
	posts := []models.Post{
		{Title: "a", PublishedAt: time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC)},
		{Title: "b", PublishedAt: time.Date(2026, time.November, 2, 0, 0, 0, 0, time.UTC)},
		{Title: "c", PublishedAt: time.Date(2026, time.October, 30, 0, 0, 0, 0, time.UTC)},
	}

	groups := groupByMonth(posts)

	assert.Equal(t, len(groups), 2)
	assert.Equal(t, groups[0].label, "November 2026")
	assert.Equal(t, len(groups[0].posts), 2)
	assert.Equal(t, groups[1].label, "October 2026")
	assert.Equal(t, groups[1].posts[0].Title, "c")
}
