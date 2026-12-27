package pixlogger

import "testing"

func TestSanitizeStringTreatsValuesLiterally(t *testing.T) {
	if got := sanitizeString("token+value", []string{"token+value"}); got != "*" {
		t.Fatalf("got %q", got)
	}
}
