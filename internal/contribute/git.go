package contribute

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type checkout struct {
	Root, Origin, Repo, Branch, Author, Email string
	Signed                                    bool
}

var originPattern = regexp.MustCompile(`^(?:https://github\.com/|git@github\.com:|ssh://git@github\.com/)([\w.-]+/[\w.-]+)$`)

func git(ctx context.Context, env []string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--literal-pathspecs", "--no-replace-objects"}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

func read(ctx context.Context, args ...string) (string, error) { return git(ctx, nil, args...) }

func inspect(ctx context.Context) (checkout, error) {
	var c checkout
	for _, e := range os.Environ() {
		k, _, _ := strings.Cut(e, "=")
		if strings.HasPrefix(k, "GIT_") && k != "GIT_SSH_COMMAND" && k != "GIT_TERMINAL_PROMPT" && k != "GIT_ASKPASS" && k != "GIT_PAGER" {
			return c, fmt.Errorf("unset %s before publishing", k)
		}
	}
	var err error
	for dest, args := range map[*string][]string{
		&c.Root: {"rev-parse", "--show-toplevel"}, &c.Origin: {"remote", "get-url", "--all", "origin"},
		&c.Branch: {"symbolic-ref", "--short", "HEAD"}, &c.Author: {"config", "user.name"}, &c.Email: {"config", "user.email"},
	} {
		*dest, err = read(ctx, args...)
		if err != nil || *dest == "" {
			return c, errors.New("check repository, branch, author and origin")
		}
	}
	root, err := filepath.Abs(".")
	if err != nil {
		return c, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil || root != c.Root {
		return c, errors.New("run from the checkout root")
	}
	push, err := read(ctx, "remote", "get-url", "--push", "--all", "origin")
	match := originPattern.FindStringSubmatch(c.Origin)
	if err != nil || push != c.Origin || match == nil {
		return c, errors.New("expected one GitHub origin with identical push URL")
	}
	c.Repo = strings.TrimSuffix(match[1], ".git")
	signed, err := read(ctx, "config", "--type=bool", "--default=false", "commit.gpgSign")
	if err != nil {
		return c, err
	}
	c.Signed = signed == "true"
	mirror, e := read(ctx, "config", "--type=bool", "--default=false", "remote.origin.mirror")
	if e != nil || mirror == "true" {
		return c, errors.New("unsafe mirror remote")
	}
	for _, name := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-merge", "rebase-apply", "sequencer", "BISECT_LOG", "index.lock"} {
		path, e := read(ctx, "rev-parse", "--git-path", name)
		if e != nil {
			return c, e
		}
		if _, e = os.Lstat(path); !os.IsNotExist(e) {
			return c, errors.New("unfinished Git operation")
		}
	}
	return c, nil
}

func ready(ctx context.Context, c checkout, head string) error {
	actual, err := inspect(ctx)
	if err != nil {
		return err
	}
	if actual != c {
		return errors.New("checkout or author changed")
	}
	tip, err := read(ctx, "rev-parse", "HEAD")
	if err != nil || tip != head {
		return errors.New("HEAD changed")
	}
	_, err = read(ctx, "diff", "--cached", "--quiet", head, "--")
	if err != nil {
		return errors.New("index must match HEAD")
	}
	return nil
}

func remote(ctx context.Context, c checkout) (string, error) {
	ref := "refs/heads/" + c.Branch
	out, err := read(ctx, "ls-remote", "--exit-code", "--symref", "origin", "HEAD")
	if err != nil {
		return "", err
	}
	sym, target, _ := strings.Cut(out, "\n")
	sha, name, _ := strings.Cut(target, "\t")
	if sym != "ref: "+ref+"\tHEAD" || name != "HEAD" || sha == "" {
		return "", errors.New("checkout must match the remote default branch")
	}
	return sha, nil
}

func validMessage(s string) bool {
	if s == "" || !utf8.ValidString(s) || strings.TrimSpace(s) != s || hasCoauthor(s) {
		return false
	}
	for _, c := range s {
		if unicode.IsControl(c) && c != '\n' && c != '\t' {
			return false
		}
	}
	return true
}

var coauthor = regexp.MustCompile(`(?i)co-authored-by[ \t]*:`)

func hasCoauthor(s string) bool { return coauthor.MatchString(s) }

func tree(ctx context.Context, base string, change change) (string, error) {
	if len(change.Paths) == 0 || !validMessage(change.Message) {
		return "", errors.New("expected files and a valid sole-author message")
	}
	for _, path := range change.Paths {
		if !filepath.IsLocal(path) || filepath.Clean(path) != path || path == "." {
			return "", errors.New("expected relative file paths")
		}
		f, e := os.Lstat(path)
		if e == nil && f.IsDir() || e != nil && !os.IsNotExist(e) {
			return "", errors.New("expected individual files")
		}
	}
	dir, e := os.MkdirTemp("", "maintainer-index-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(dir)
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(dir, "index")}
	if _, e = git(ctx, env, "read-tree", base); e != nil {
		return "", e
	}
	if _, e = git(ctx, env, append([]string{"add", "-A", "--"}, change.Paths...)...); e != nil {
		return "", e
	}
	t, e := git(ctx, env, "write-tree")
	if e != nil {
		return "", e
	}
	if t == base {
		return "", errors.New("empty change")
	}
	return t, nil
}

func utcMatch(raw string, expected time.Time) bool {
	stamp, err := time.Parse(time.RFC3339, raw)
	_, offset := stamp.Zone()
	return err == nil && offset == 0 && stamp.Equal(expected)
}

func verify(ctx context.Context, c checkout, s step, parent, sha string) error {
	v, e := read(ctx, "show", "--no-show-signature", "-s", "--format=%P%x00%T%x00%an%x00%ae%x00%aI%x00%cI%x00%B", sha)
	f := strings.Split(v, "\x00")
	if e != nil || len(f) != 7 || f[0] != parent || f[1] != s.Tree || f[2] != c.Author || f[3] != c.Email || f[6] != s.Message+"\n" {
		return errors.New("unexpected commit content or parent")
	}
	for _, raw := range f[4:6] {
		if !utcMatch(raw, s.Stamp) {
			return errors.New("unexpected commit time")
		}
	}
	if c.Signed {
		if _, e = read(ctx, "verify-commit", sha); e != nil {
			return e
		}
	}
	return ready(ctx, c, sha)
}

type history struct {
	Head, Remote string
	Ahead        map[string]int
	After        time.Time
	remoteTime   time.Time
	last         map[string]time.Time
}

func inspectRange(ctx context.Context, c checkout) (history, error) {
	h := history{Ahead: map[string]int{}}
	var err error
	if h.Head, err = read(ctx, "rev-parse", "HEAD"); err != nil {
		return h, err
	}
	if err = ready(ctx, c, h.Head); err != nil {
		return h, err
	}
	if h.Remote, err = remote(ctx, c); err != nil {
		return h, fmt.Errorf("read remote %s: %w", c.Branch, err)
	}
	if h.Remote != h.Head {
		if _, err = read(ctx, "cat-file", "-e", h.Remote+"^{commit}"); err != nil {
			return h, errors.New("remote tip is unknown locally, fetch and inspect before retrying")
		}
		if _, err = read(ctx, "merge-base", "--is-ancestor", h.Remote, h.Head); err != nil {
			if _, err = read(ctx, "merge-base", "--is-ancestor", h.Head, h.Remote); err == nil {
				return h, errors.New("behind: integrate the remote tip first")
			}
			return h, errors.New("diverged or incomplete history: inspect both tips")
		}
	}
	raw, err := read(ctx, "show", "-s", "--format=%aI", h.Remote)
	if err != nil {
		return h, err
	}
	h.After, err = time.Parse(time.RFC3339, raw)
	if err != nil {
		return h, err
	}
	h.remoteTime = h.After.UTC()
	h.last = map[string]time.Time{h.remoteTime.Format(time.DateOnly): h.remoteTime}
	if h.Head != h.Remote {
		log, e := read(ctx, "log", "--reverse", "--format=%H%x00%P%x00%ae%x00%aI%x00%B%x00", h.Remote+".."+h.Head)
		if e != nil {
			return h, e
		}
		prev := h.Remote
		for log != "" {
			fields := strings.SplitN(log, "\x00", 6)
			if len(fields) != 6 {
				return h, errors.New("incomplete outgoing history")
			}
			sha := strings.TrimSpace(fields[0])
			stamp, e := time.Parse(time.RFC3339, fields[3])
			_, offset := stamp.Zone()
			if e != nil || offset != 0 || fields[1] != prev || !strings.EqualFold(fields[2], c.Email) || hasCoauthor(fields[4]) {
				return h, fmt.Errorf("cannot attribute ahead commit %s: need a single parent, one author matching Git user.email and UTC date", sha)
			}
			if c.Signed {
				if _, err := read(ctx, "verify-commit", sha); err != nil {
					return h, fmt.Errorf("cannot verify signature of outgoing commit %s: %w", sha, err)
				}
			}
			if !stamp.After(h.After) {
				return h, fmt.Errorf("%s: author time %s must be strictly after parent %s", sha, stamp, h.After)
			}
			h.After = stamp
			h.last[stamp.Format(time.DateOnly)] = stamp
			h.Ahead[stamp.Format(time.DateOnly)]++
			prev, log = sha, fields[5]
		}
		if prev != h.Head {
			return h, errors.New("history stopped before HEAD")
		}
	}
	h.After = h.After.UTC().Add(time.Second)
	return h, nil
}

func commit(ctx context.Context, c checkout, parent string, s step) (string, error) {
	if e := ready(ctx, c, parent); e != nil {
		return "", e
	}
	base, e := read(ctx, "rev-parse", parent+"^{tree}")
	if e != nil {
		return "", e
	}
	t, e := tree(ctx, base, s.change)
	if e != nil || t != s.Tree {
		return "", errors.New("files changed before commit")
	}
	if _, e = read(ctx, "read-tree", "-i", "-m", base, t); e != nil {
		return "", e
	}
	staged, e := read(ctx, "write-tree")
	if e != nil || staged != s.Tree {
		return "", errors.New("unexpected staging, inspect index")
	}
	stamp := s.Stamp.Format(time.RFC3339)
	_, e = git(ctx, []string{"GIT_AUTHOR_DATE=" + stamp, "GIT_COMMITTER_DATE=" + stamp}, "commit", "--cleanup=verbatim", "-m", s.Message)
	if e != nil {
		head, he := read(ctx, "rev-parse", "HEAD")
		idx, ie := read(ctx, "write-tree")
		if he == nil && ie == nil && head == parent && idx == t {
			_, undo := read(ctx, "read-tree", base)
			return "", errors.Join(e, undo)
		}
		return "", e
	}
	sha, e := read(ctx, "rev-parse", "HEAD")
	if e != nil {
		return "", e
	}
	return sha, verify(ctx, c, s, parent, sha)
}

func send(ctx context.Context, c checkout, parent, sha string) error {
	ref := "refs/heads/" + c.Branch
	if _, err := read(ctx, "merge-base", "--is-ancestor", parent, sha); err != nil {
		return errors.New("refusing a non-fast-forward push")
	}
	_, err := read(ctx, "push", "--no-follow-tags", "--recurse-submodules=no", "--force-with-lease="+ref+":"+parent, "origin", sha+":"+ref)
	return err
}
