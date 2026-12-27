package util

import (
	"fmt"
	"time"
)

// Plural saves a report from saying "1 works".
//
// Only the regular nouns, which is all the ones that are counted here:
// adventures, works, seats, parts, players. An irregular one would want a
// second argument and there is not one to want it.
func Plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}

	return fmt.Sprintf("%d %ss", n, noun)
}

func HumanBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}

func HumanDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}

	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}

	if d < time.Hour {
		return fmt.Sprintf("%.1fm", d.Minutes())
	}

	if d < 24*time.Hour {
		return fmt.Sprintf("%.1fh", d.Hours())
	}

	return fmt.Sprintf("%.1fd", d.Hours()/24)
}
