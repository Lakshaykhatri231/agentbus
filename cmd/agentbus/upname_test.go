package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/staysup/agentbus/jobs"
)

// agentbus up takes -name, as agentbus runner does, for its built-in
// runner; server runs no runner and takes none. A name control would refuse
// (empty is left out: the host name) exits 2 as the program starts, in up
// and in runner alike, rather than failing in the built-in runner's log.
func TestNameFlag(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	long := strings.Repeat("n", jobs.MaxRunnerName)
	for _, c := range []struct {
		name string
		args []string
		want string // the config's runner name; "" with ok false
		ok   bool
	}{
		{"up with a name", []string{"up", "-name", "Lakshay's Mac"}, "Lakshay's Mac", true},
		{"up with a name in any script", []string{"up", "-name", "Mac ✓ 日本"}, "Mac ✓ 日本", true},
		{"up with the longest name", []string{"up", "-name", long}, long, true},
		{"up with no name", []string{"up"}, "", true},
		{"up with -name empty", []string{"up", "-name", ""}, "", true},
		{"up with a name one byte too long", []string{"up", "-name", long + "n"}, "", false},
		{"up with a newline", []string{"up", "-name", "my\nmac"}, "", false},
		{"up with a tab", []string{"up", "-name", "my\tmac"}, "", false},
		{"up with DEL", []string{"up", "-name", "my\x7fmac"}, "", false},
		{"up with a name not in UTF-8", []string{"up", "-name", strings.Repeat("\xff", 43)}, "", false},
		{"runner with a name", []string{"runner", "-server", "http://127.0.0.1:1", "-name", "box"}, "box", true},
		{"runner with a newline", []string{"runner", "-server", "http://127.0.0.1:1", "-name", "a\nb"}, "", false},
		{"runner with a name too long", []string{"runner", "-server", "http://127.0.0.1:1", "-name", long + "n"}, "", false},
		// A name is one argument, whatever it looks like (builtinArgs).
		{"up with a name like a flag", []string{"up", "-name", "-server"}, "-server", true},
		{"up with a name like a retired flag", []string{"up", "-name", "-enroll-token-file"}, "-enroll-token-file", true},
		{"up with a name like a retired flag, with =", []string{"up", "-name=--enroll-token-file=x"}, "--enroll-token-file=x", true},
		{"runner with a name like a flag", []string{"runner", "-server", "http://127.0.0.1:1", "-name", "-folder"}, "-folder", true},
	} {
		var b bytes.Buffer
		cfg, ok := parse(c.args, home, &b)
		if ok != c.ok {
			t.Errorf("%s: ok %v (%q), want %v", c.name, ok, b.String(), c.ok)
			continue
		}
		if !ok {
			if !strings.Contains(b.String(), "-name must be 1 to 128 bytes of UTF-8 with no control characters") {
				t.Errorf("%s: said %q", c.name, b.String())
			}
			continue
		}
		if cfg.runnerName != c.want {
			t.Errorf("%s: runner name %q, want %q", c.name, cfg.runnerName, c.want)
		}
		// up's built-in runner starts with that name: its command line
		// (builtinArgs), read as the runner reads its own (found in review
		// on #813: -name -enroll-token-file, as two arguments, stopped it).
		if c.args[0] != "up" {
			continue
		}
		var rb bytes.Buffer
		cfg.home = t.TempDir() // up's data folder, which the runner hides
		rc := cfg.builtinConfig(t.TempDir(), "http://127.0.0.1:1", "", "")
		got, ok := parse(builtinArgs(rc), home, &rb)
		if !ok || got.runnerName != c.want || got.mode != modeRunner {
			t.Errorf("%s: the built-in runner's command line %q: ok %v, name %q (%q), want %q",
				c.name, builtinArgs(rc), ok, got.runnerName, rb.String(), c.want)
		}
	}
	// agentbus join reads its runner's flags the same way, before it asks
	// control anything.
	var j bytes.Buffer
	env := func(k string) string {
		if k == runnerHomeEnv {
			return t.TempDir()
		}
		return ""
	}
	if code := run([]string{"join", "http://127.0.0.1:1", "-name", "a\nb"}, env, &j, &j); code != 2 ||
		!strings.Contains(j.String(), "-name must be 1 to 128 bytes of UTF-8 with no control characters") {
		t.Errorf("join with a newline in -name: exit %d, %q", code, j.String())
	}
	var b bytes.Buffer
	if _, ok := parse([]string{"server", "-name", "x"}, home, &b); ok || !strings.Contains(b.String(), "not defined: -name") {
		t.Errorf("server took -name: %v %q", ok, b.String())
	}
	// up's built-in runner gets up's name (builtinConfig keeps it, and
	// spawnRunner hands it on as -name).
	cfg, _ := parse([]string{"up", "-name", "Lakshay's Mac"}, home, &b)
	if rc := cfg.builtinConfig(t.TempDir(), "http://127.0.0.1:1", "", ""); rc.runnerName != "Lakshay's Mac" {
		t.Errorf("the built-in runner's name is %q", rc.runnerName)
	}
}
