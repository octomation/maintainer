package contribute

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/gofrs/flock"
)

type receipt struct {
	Viewer, Repository, Repo, Branch, Parent, SHA string
	Days                                          vector
	Sent                                          time.Time
	Attempts                                      int
}
type confirmed struct {
	Profile      int
	Repositories map[string]int
	At           time.Time
}
type state struct {
	Viewer  string
	Pending *receipt
	Dates   map[string]confirmed
}

type store struct {
	root string
	// Tests inject a device failure between the write and the atomic rename.
	syncFile func(*os.File) error
}

func localStore() (store, error) {
	home, e := os.UserHomeDir()
	if e != nil {
		return store{}, e
	}
	s := store{root: filepath.Join(home, ".local", "state", "maintainer", "contribute")}
	return s, nil
}
func openStore() (store, error) {
	s, e := localStore()
	if e != nil {
		return s, e
	}
	if e = os.MkdirAll(s.root, 0700); e != nil {
		return s, e
	}
	st, e := os.Lstat(s.root)
	if e != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return s, errors.New("need private contribution state directory")
	}
	return s, nil
}

func (s store) path(name string) string { return filepath.Join(s.root, name) }

func (s store) save(name string, v any) error {
	data, e := json.Marshal(v)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(s.root, ".push-tmp-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	if e == nil {
		if s.syncFile != nil {
			e = s.syncFile(f)
		} else {
			e = f.Sync()
		}
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	if e = os.Rename(f.Name(), s.path(name)); e != nil {
		return e
	}
	dir, e := os.Open(s.root)
	if e != nil {
		return e
	}
	defer dir.Close()
	return dir.Sync()
}

func (s store) load(name string, v any) error {
	b, e := os.ReadFile(s.path(name))
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}

func fingerprint(v any) string       { b, _ := json.Marshal(v); return fmt.Sprintf("%x", sha256.Sum256(b)) }
func stateName(viewer string) string { return "push-" + fingerprint(viewer) + ".json" }

func (s store) get(viewer string) (state, error) {
	var st state
	e := s.load(stateName(viewer), &st)
	if os.IsNotExist(e) {
		return state{Viewer: viewer, Dates: map[string]confirmed{}}, nil
	}
	if e != nil || st.Viewer != viewer || st.Dates == nil {
		return st, errors.New("invalid contribution state, inspect the saved file")
	}
	if p := st.Pending; p != nil {
		if p.Attempts < 0 || p.Attempts > len(backoff) || p.Viewer != viewer || p.SHA == "" || p.Repository == "" || len(p.Days) == 0 || p.Sent.IsZero() {
			return st, errors.New("incomplete push receipt")
		}
		for k, v := range p.Days {
			if dayOf(k).IsZero() || v.Delta <= 0 || v.Expected != v.Before.add(v.Delta) || v.Expected.Profile > v.Ceiling {
				return st, errors.New("invalid daily forecast")
			}
		}
	}
	return st, nil
}

var errBusy = errors.New("another local publication or cleanup holds the lock, retry after it finishes")

func (s store) locked(work func() error) error {
	lock := flock.New(s.path("lock"))
	ok, e := lock.TryLock()
	if e != nil {
		return e
	}
	if !ok {
		return errBusy
	}
	defer func() { _ = lock.Unlock() }()
	return work()
}

var temp = regexp.MustCompile(`^\.push-tmp-[0-9]+$`)
var owned = regexp.MustCompile(`^push-[0-9a-f]{64}\.json$`)

func (s store) sweep(ctx context.Context, now time.Time) error {
	info, e := os.Lstat(s.root)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("unsafe contribution directory")
	}
	return s.locked(func() error {
		files, err := os.ReadDir(s.root)
		if err != nil {
			return err
		}
		cutoff := now.Add(-24 * time.Hour)
		for _, f := range files {
			if err = ctx.Err(); err != nil {
				return err
			}
			info, err := f.Info()
			if err != nil {
				return err
			}
			expired := !info.ModTime().After(cutoff)
			if expired && info.Mode().IsRegular() && temp.MatchString(f.Name()) {
				if err = os.Remove(s.path(f.Name())); err != nil {
					return err
				}
				continue
			}
			if !owned.MatchString(f.Name()) || !f.Type().IsRegular() {
				continue
			}
			var st state
			if e = s.load(f.Name(), &st); e != nil || st.Viewer == "" || stateName(st.Viewer) != f.Name() {
				continue
			}
			if _, e = s.get(st.Viewer); e != nil {
				continue
			}
			changed := expired && len(st.Dates) == 0 && st.Pending == nil
			if st.Pending != nil && !st.Pending.Sent.After(cutoff) {
				st.Pending = nil
				changed = true
			}
			for k, v := range st.Dates {
				if !v.At.After(cutoff) {
					delete(st.Dates, k)
					changed = true
				}
			}
			if !changed {
				continue
			}
			if st.Pending == nil && len(st.Dates) == 0 {
				err = os.Remove(s.path(f.Name()))
			} else {
				err = s.save(f.Name(), st)
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// Maintain runs only after all HTTP listeners have entered their accept loops.
func Maintain(ctx context.Context, report func(error)) {
	s, e := localStore()
	if e != nil {
		report(e)
		return
	}
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := s.sweep(ctx, time.Now()); err != nil && !errors.Is(err, errBusy) && ctx.Err() == nil {
			report(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
