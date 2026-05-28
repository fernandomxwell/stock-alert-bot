package numfmt

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/fernandomaxwell/stock-alert-bot/internal/domain"
)

// Price formats a price with thousands separator (Indonesian format: 9.500).
func Price(p float64) string {
	if math.IsNaN(p) || p == 0 {
		return "N/A"
	}
	s := strconv.FormatInt(int64(math.Round(p)), 10)
	n := len(s)
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (n-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

// Pct formats a percentage with sign.
func Pct(p float64) string {
	if p >= 0 {
		return fmt.Sprintf("+%.2f%%", p)
	}
	return fmt.Sprintf("%.2f%%", p)
}

// ChangeEmoji returns an emoji indicating price direction.
func ChangeEmoji(pct float64) string {
	if pct < 0 {
		return "📉"
	}
	return "📈"
}

// ScoreIcon returns an emoji icon based on signal score.
func ScoreIcon(score int) string {
	switch {
	case score >= domain.ScoreVeryStrong:
		return "🚨"
	case score >= domain.ScoreStrong:
		return "🔴"
	case score >= domain.ScoreModerate:
		return "🟠"
	case score >= domain.ScoreWatch:
		return "🟡"
	default:
		return "⚪"
	}
}
