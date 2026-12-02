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
