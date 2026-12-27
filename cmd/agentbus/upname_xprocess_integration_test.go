//go:build integration

package main

import (
	"encoding/json"
	"os"
	"testing"
)

// runnersListed is every runner GET /api/v0/runners lists.
func (x *xproc) runnersListed() []xRunner {
	x.t.Helper()
	code, b := x.get("/api/v0/runners")
	if code != 200 {
		x.t.Fatalf("GET /api/v0/runners: %d %s", code, b)
	}
	var list struct {
		Runners []xRunner `json:"runners"`
	}
	if err := json.Unmarshal(b, &list); err != nil {
		x.t.Fatalf("GET /api/v0/runners: %v", err)
	}
	return list.Runners
}

// agentbus up -name names its built-in machine, as agentbus runner -name
// names a runner, across up and its runner's own process: the name is the
// one the runner registers with, so a later start with another -name, or
// none, keeps it, and it stays one machine.
func TestUpNameNamesItsMachine(t *testing.T) {
	t.Parallel() // its own up, runner and data folder
	bin := agentbusBinary(t)
	home := t.TempDir()
	env := append(ownEnv(t).Environ(), "AGENTBUS_HOME="+home)
	const named = "Lakshay's Mac ✓"
	var up *upProc
	t.Cleanup(func() { waitRunnerGone(t, home, up.listens()) })
	up = startUp(t, bin, "up", "", env, "-name", named)
	x := &xproc{t: t, bin: bin, serverHome: home, base: "http://" + up.addr, tok: readToken(t, home)}
	waitFor(t, "the built-in runner is online as "+named, func() bool {
		r, ok := x.runnerNamed(named)
		return ok && r.Online
	})

	for _, again := range [][]string{{"-name", "another name"}, nil} {
		addr := up.addr
		up.stop(t)
		waitRunnerGone(t, home, addr)
		up = startUp(t, bin, "up", addr, env, again...)
		waitFor(t, "the runner is back online", func() bool {
			r, ok := x.runnerNamed(named)
			return ok && r.Online
		})
		if rs := x.runnersListed(); len(rs) != 1 || rs[0].Name != named {
			t.Fatalf("up started again with %v: runners %+v, want one, %s", again, rs, named)
		}
	}
}

// Without -name, up's machine is named after the host name, as before.
func TestUpNameDefaultsToTheHostName(t *testing.T) {
	t.Parallel() // its own up, runner and data folder
	host, err := os.Hostname()
	if err != nil || host == "" {
		t.Skipf("no host name: %v", err)
	}
	bin := agentbusBinary(t)
	home := t.TempDir()
	env := append(ownEnv(t).Environ(), "AGENTBUS_HOME="+home)
	var up *upProc
	t.Cleanup(func() { waitRunnerGone(t, home, up.listens()) })
	up = startUp(t, bin, "up", "", env)
	x := &xproc{t: t, bin: bin, serverHome: home, base: "http://" + up.addr, tok: readToken(t, home)}
	waitFor(t, "the built-in runner is online as "+host, func() bool {
		r, ok := x.runnerNamed(host)
		return ok && r.Online
	})
}
