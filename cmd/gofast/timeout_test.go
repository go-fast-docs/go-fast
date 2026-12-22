package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// endInTime makes certain, for one test, that a limit of a nanosecond has
// passed when the reading of a file begins: startFile gets the context once
// it is done. Else a timer ends it, later than the limit where the clock
// moves in steps (Windows) or the machine is busy, and a small file is read
// before that.
func endInTime(t *testing.T) {
	old := withTimeout
	withTimeout = func(ctx context.Context, limit time.Duration) (context.Context, context.CancelFunc) {
		ctx, cancel := old(ctx, limit)
		if limit <= time.Nanosecond {
			<-ctx.Done()
		}
		return ctx, cancel
	}
	t.Cleanup(func() { withTimeout = old })
}

// -timeout: a file that takes longer fails with a line that names it and
// the limit, and writes nothing; the next is read; a member of an archive
// is a file; 0 is no limit.
func TestTimeout(t *testing.T) {
	endInTime(t)
	dir := t.TempDir()
	page, rtf, archive := filepath.Join(dir, "a.html"), filepath.Join(dir, "b.rtf"), filepath.Join(dir, "c.zip")
	for path, text := range map[string]string{page: "<p>one</p>", rtf: `{\rtf1 two\par}`} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeZip(t, archive, [2]string{"in/d.html", "<p>three</p>"}, [2]string{"e.csv", "four,five\n"})
	names := []string{page, rtf, archive + "/in/d.html", archive + "/e.csv"}
	const message = "not read within 1ns, the longest one file may take (-timeout)"
	for _, jobs := range []string{"1", "4"} {
		for _, format := range []string{"json", "markdown", "html", "text"} {
			want := ""
			for _, name := range names {
				want += name + ": " + message + "\n"
			}
			out, errs, code := runCmd(t, "", "-quiet", "-j", jobs, "-timeout", "1ns", "-format", format, page, rtf, archive)
			if out != "" || errs != want || code != 1 {
				t.Errorf("-j %s, %s: status %d\nstandard output %q\nstandard error %q\nwant %q", jobs, format, code, out, errs, want)
			}
			whole, errs, code := runCmd(t, "", "-quiet", "-j", jobs, "-format", format, page, rtf, archive)
			if whole == "" || errs != "" || code != 0 {
				t.Fatalf("%s with the default: status %d, %d bytes, %q", format, code, len(whole), errs)
			}
			if out, errs, code := runCmd(t, "", "-quiet", "-j", jobs, "-timeout", "0", "-format", format, page, rtf, archive); out != whole || errs != "" || code != 0 {
				t.Errorf("%s with no limit: status %d, %q, not the output with the default", format, code, errs)
			}
		}
	}
	// Standard input, and the error of -envelope.
	out, _, code := runCmd(t, "<p>one</p>", "-timeout", "1ns", "-envelope", "-")
	if want := `{"path":"-","error":{"kind":"limit_exceeded","message":"` + message + `"}}` + "\n"; out != want || code != 1 {
		t.Errorf("-envelope: status %d, %q, want %q", code, out, want)
	}
	if out, errs, code := runCmd(t, "", "-timeout", "-1s", page); code != 2 || out != "" || !strings.Contains(errs, "-timeout") {
		t.Errorf("a limit below 0: status %d, %q", code, errs)
	}
}

// The error of a file is the time limit's when the limit passed, even if
// the reading returned no error, and else the one the reading gave.
func TestStartFile(t *testing.T) {
	other := errors.New("another")
	if ctx, done := startFile(t.Context(), 0, 0); ctx != t.Context() || done(nil) != nil || done(other) != other {
		t.Error("no limit changes the context or the error")
	}
	_, done := startFile(t.Context(), time.Hour, 0)
	if err := done(other); err != other {
		t.Errorf("within the limit: %v", err)
	}
	_, done = startFile(t.Context(), time.Hour, 0)
	if err := done(fmt.Errorf("a part: %w", context.DeadlineExceeded)); !errors.Is(err, gofastcore.ErrLimitExceeded) || !strings.Contains(err.Error(), "1h0m0s") {
		t.Errorf("past the limit, before the context says so: %v", err)
	}
	ctx, done := startFile(t.Context(), time.Nanosecond, 0)
	<-ctx.Done()
	if err := done(nil); !errors.Is(err, gofastcore.ErrLimitExceeded) || !strings.Contains(err.Error(), "1ns") {
		t.Errorf("past the limit: %v", err)
	}
	// What unpacking took is part of the time.
	ctx, done = startFile(t.Context(), time.Hour, time.Hour)
	if err := done(nil); ctx.Err() == nil || !errors.Is(err, gofastcore.ErrLimitExceeded) || !strings.Contains(err.Error(), "1h0m0s") {
		t.Errorf("used up by the unpacking: %v", err)
	}
	stopped, stop := context.WithCancel(t.Context())
	ctx, done = startFile(stopped, time.Hour, 0)
	stop()
	if err := done(ctx.Err()); err != context.Canceled {
		t.Errorf("interrupted: %v", err)
	}
}
