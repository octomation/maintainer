package contribute

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"go.octolab.org/toolset/maintainer/internal/config"
)

func TestLocalFlags(t *testing.T) {
	for _, args := range [][]string{{"--apply"}, {"--check"}, {"--forecast", "4"}, {"--include-ahead", "abc"}} {
		cmd := Push(&config.Tool{})
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(append([]string{"--local", "--day", first + ":6", "-m", "one", "a"}, args...))
		require.ErrorContains(t, cmd.Execute(), "--local")
	}
	for _, args := range [][]string{{}, {"-m", "one"}, {"a"}} {
		cmd := Push(&config.Tool{})
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(append([]string{"--local", "--day", first + ":6"}, args...))
		require.ErrorContains(t, cmd.Execute(), "--local")
	}
}

func TestLocalGroup(t *testing.T) {
	s, f, o := fixture(t)
	ctx := t.Context()
	base := gitOK(t, "rev-parse", "HEAD")
	require.NoError(t, os.WriteFile("remote.git/hooks/post-receive", []byte("#!/bin/sh\ncat >>updates\n"), 0700))
	o.apply = false
	f.values[first] = 23
	o.limits[first] = 25
	o.Message = "docs: explain setup\n\n# details\nKeep this.\n\nOne more paragraph."
	forecast := simulated(s, f)
	require.NoError(t, forecast.run(ctx, "push", options{limits: o.limits, forecast: 4}))
	preview := simulated(s, f)
	require.NoError(t, preview.run(ctx, "push", o))
	require.Equal(t, "preview", preview.result.Action)
	require.Equal(t, base, gitOK(t, "rev-parse", "HEAD"))
	require.Equal(t, gitOK(t, "rev-parse", "HEAD^{tree}"), gitOK(t, "write-tree"))
	require.Equal(t, forecast.result.Forecast[0].Format(time.RFC3339), preview.result.Stamp)
	o.local = true
	head := base
	for i := range 4 {
		o.Message = fmt.Sprintf("change %d\n\n# details\nKeep this.\n\nOne more paragraph.", i+1)
		require.NoError(t, os.WriteFile("a", []byte(o.Message), 0600))
		r := simulated(s, f)
		require.NoError(t, r.run(ctx, "push", o))
		require.Equal(t, "committed locally", r.result.Action)
		require.Equal(t, head, gitOK(t, "rev-parse", "HEAD^"))
		head = r.result.LocalSHA
		require.Equal(t, o.Message+"\n", gitOK(t, "log", "-1", "--format=%B"))
		require.True(t, utcMatch(gitOK(t, "log", "-1", "--format=%aI"), forecast.result.Forecast[i]))
		require.Equal(t, head, gitOK(t, "rev-parse", "HEAD"))
		require.Equal(t, []string{first, first, second, second}[i], r.result.Stamp[:10])
		require.Equal(t, base, gitOK(t, "--git-dir=remote.git", "rev-parse", "main"))
		require.NoFileExists(t, "remote.git/updates")
		require.NoFileExists(t, s.path(stateName("id")))
		require.Nil(t, r.result.Pending)
	}
	require.Equal(t, "4", gitOK(t, "rev-list", "--count", base+"..HEAD"))
	send := options{apply: true, limits: o.limits, ahead: base}
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", send), "include-ahead")
	require.NoFileExists(t, "remote.git/updates")
	send.ahead = head
	f.reads = 0
	r := simulated(s, f)
	sleep := r.wait
	polls := 0
	r.wait = func(ctx context.Context, d time.Duration) error {
		polls++
		f.values[first] = 25
		f.values[second] = 5
		if polls == 2 {
			f.values[second] = 6
		}
		return sleep(ctx, d)
	}
	require.NoError(t, r.run(ctx, "push", send))
	require.Equal(t, 2, polls)
	require.Equal(t, 5+polls, f.reads)
	require.Equal(t, "confirmed", r.result.Action)
	require.Equal(t, head, gitOK(t, "--git-dir=remote.git", "rev-parse", "main"))
	updates, e := os.ReadFile("remote.git/updates")
	require.NoError(t, e)
	require.Equal(t, base+" "+head+" refs/heads/main\n", string(updates))
	st, e := s.get("id")
	require.NoError(t, e)
	require.Nil(t, st.Pending)
	for k, want := range f.values {
		require.Equal(t, want, st.Dates[k].Profile)
	}
}

func TestLocalStops(t *testing.T) {
	for _, kind := range []string{"busy", "pending", "hook", "sign", "unsigned", "moved", "capacity"} {
		t.Run(kind, func(t *testing.T) {
			s, f, o := fixture(t)
			ctx := t.Context()
			o.apply = false
			o.local = true
			base := gitOK(t, "rev-parse", "HEAD")
			expected := ""
			switch kind {
			case "busy":
				require.NoError(t, s.locked(func() error { require.ErrorIs(t, simulated(s, f).run(ctx, "push", o), errBusy); return nil }))
				require.Equal(t, base, gitOK(t, "rev-parse", "HEAD"))
				return
			case "pending":
				p := receipt{Viewer: "id", Repo: "example/other", Branch: "main", SHA: "unverified", Sent: dayOf("2026-01-01"), Days: vector{first: {Delta: 1, Ceiling: 6, Expected: 1}}}
				require.NoError(t, s.save(stateName("id"), state{Viewer: "id", Dates: map[string]confirmed{}, Pending: &p}))
				expected = "uncertain"
			case "hook":
				require.NoError(t, os.WriteFile(".git/hooks/pre-commit", []byte("#!/bin/sh\nexit 1\n"), 0700))
				expected = "git commit"
			case "sign":
				gitOK(t, "config", "commit.gpgsign", "true")
				gitOK(t, "config", "gpg.program", "false")
				expected = "git commit"
			default:
				require.NoError(t, simulated(s, f).run(ctx, "push", o))
				head := gitOK(t, "rev-parse", "HEAD")
				o = options{limits: o.limits, apply: true, ahead: head}
				switch kind {
				case "unsigned":
					gitOK(t, "config", "commit.gpgsign", "true")
					expected = "signature"
				case "moved":
					gitOK(t, "--git-dir=remote.git", "symbolic-ref", "HEAD", "refs/heads/other")
					gitOK(t, "--git-dir=remote.git", "update-ref", "refs/heads/other", base)
					expected = "default branch"
				case "capacity":
					// A different repository used both available slots while we ran CI.
					f.values[first] = 6
					require.NoError(t, s.save(stateName("id"), state{Viewer: "id", Dates: map[string]confirmed{first: {Profile: 6}}}))
					expected = "exceeds"
				}
			}
			head, index := gitOK(t, "rev-parse", "HEAD"), gitOK(t, "write-tree")
			require.ErrorContains(t, simulated(s, f).run(ctx, "push", o), expected)
			require.Equal(t, head, gitOK(t, "rev-parse", "HEAD"))
			require.Equal(t, index, gitOK(t, "write-tree"))
			require.Equal(t, base, gitOK(t, "--git-dir=remote.git", "rev-parse", "main"))
		})
	}
}

func TestLostGroupResponse(t *testing.T) {
	s, f, o := fixture(t)
	ctx := t.Context()
	o.apply = false
	o.local = true
	for _, path := range []string{"a", "b"} {
		o.Paths = []string{path}
		o.Message = "add " + path
		require.NoError(t, simulated(s, f).run(ctx, "push", o))
	}
	head := gitOK(t, "rev-parse", "HEAD")
	require.NoError(t, os.WriteFile(".git/hooks/pre-push", []byte("#!/bin/sh\necho call >> attempts\n"), 0700))
	script, e := os.ReadFile("git")
	require.NoError(t, e)
	require.NoError(t, os.WriteFile("git", []byte(strings.Replace(string(script), `exec git "$@"`, `if [ "$3" = push ]; then git "$@"; exit 1; fi
exec git "$@"`, 1)), 0700))
	send := options{apply: true, limits: o.limits, ahead: head}
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", send), "outcome unknown")
	require.Equal(t, head, gitOK(t, "--git-dir=remote.git", "rev-parse", "main"))
	f.values[first] = 5
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", send), "5 polls")
	f.values[first] = 6
	require.NoError(t, simulated(s, f).run(ctx, "push", options{check: true}))
	attempts, e := os.ReadFile("attempts")
	require.NoError(t, e)
	require.Equal(t, "call\n", string(attempts))
}

func TestLocalSignedRange(t *testing.T) {
	if _, err := exec.LookPath("ssh-keygen"); err != nil {
		t.Skip("SSH signing requires ssh-keygen")
	}
	s, f, o := fixture(t)
	ctx := t.Context()
	dir := t.TempDir()
	key := filepath.Join(dir, "test-key")
	t.Setenv("SSH_AUTH_SOCK", "")
	require.NoError(t, exec.CommandContext(ctx, "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key).Run())
	pub, e := os.ReadFile(key + ".pub")
	require.NoError(t, e)
	signers := filepath.Join(dir, "allowed")
	require.NoError(t, os.WriteFile(signers, append([]byte("test@example.invalid "), pub...), 0600))
	gitOK(t, "config", "gpg.format", "ssh")
	gitOK(t, "config", "user.signingkey", key)
	gitOK(t, "config", "gpg.ssh.allowedSignersFile", signers)
	gitOK(t, "config", "commit.gpgsign", "true")
	o.apply = false
	o.local = true
	for _, p := range []string{"a", "b"} {
		o.Paths = []string{p}
		o.Message = "add " + p
		require.NoError(t, simulated(s, f).run(ctx, "push", o))
	}
	head := gitOK(t, "rev-parse", "HEAD")
	send := options{apply: true, ahead: head, limits: o.limits}
	require.NoError(t, os.WriteFile(signers, nil, 0600))
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", send), gitOK(t, "rev-parse", "HEAD^"))
	require.NoError(t, os.WriteFile(signers, append([]byte("test@example.invalid "), pub...), 0600))
	r := simulated(s, f)
	r.wait = func(context.Context, time.Duration) error { f.values[first] = 6; return nil }
	require.NoError(t, r.run(ctx, "push", send))
	require.Equal(t, "confirmed", r.result.Action)
}
