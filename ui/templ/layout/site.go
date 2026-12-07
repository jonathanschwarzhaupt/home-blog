package layout

import (
	"strconv"
	"time"
)

// copyrightYear is the footer's year, read at render time so it never goes
// stale across a New Year without a deploy.
func copyrightYear() string {
	return strconv.Itoa(time.Now().Year())
}

// siteName ends every page title except Home's, which is the name alone.
const siteName = "Jonathan Schwarzhaupt"

// defaultDescription is the meta description of pages without their own.
const defaultDescription = "Jonathan Schwarzhaupt is a founding engineer in Munich who builds data-driven applications that go beyond the report, close to the people who use them."

func pageTitle(title string) string {
	if title == "" || title == siteName {
		return siteName
	}
	return title + " | " + siteName
}

func pageDescription(description string) string {
	if description == "" {
		return defaultDescription
	}
	return description
}
