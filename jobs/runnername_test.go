package jobs

import (
	"strings"
	"testing"
)

// RunnerNameOK takes what checkEnroll and a sign-in take, and nothing else.
func TestRunnerNameOK(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{
		"mac":                                  true,
		"Lakshay's MacBook Air":                true,
		"Mac ✓ 日本":                             true,
		strings.Repeat("n", MaxRunnerName):     true,
		"":                                     false,
		strings.Repeat("n", MaxRunnerName+1):   false,
		strings.Repeat("日", MaxRunnerName/3+1): false, // 129 bytes, 43 runes
		"a\nb":                                 false,
		"a\rb":                                 false,
		"a\tb":                                 false,
		"a\x00b":                               false,
		"a\x7fb":                               false,
	} {
		if got := RunnerNameOK(name); got != want {
			t.Errorf("RunnerNameOK(%q) = %v, want %v", name, got, want)
		}
		// The same answer control gives an enroll that sends it, for a name
		// with no control character (checkName is a sign-in's own check).
		if checkName(name) {
			s := &Server{}
			refused := s.checkEnroll(EnrollRequest{Name: name, Protocol: ProtocolVersion}) != ""
			if refused == want {
				t.Errorf("enroll of %q: refused %v, but RunnerNameOK says %v", name, refused, want)
			}
		}
	}
}
