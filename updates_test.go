package main

import (
	"bytes"
	"context"
	"github.com/egoist/mygo"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fixtureFeed struct{ archive []byte }

func (f fixtureFeed) Manifest(context.Context, bool) (io.ReadCloser, error) {
	return os.Open("dist/update-darwin-universal.json")
}
func (f fixtureFeed) Open(context.Context, string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(f.archive)), nil
}

func TestUpdatesDisabled(t *testing.T) {
	a := newApp()
	a.cfg.DisableUpdates = true
	a.scheduleUpdates()
	if a.updateTimer != nil || a.busy["update"] {
		t.Fatal("started a disabled check")
	}
}

// Run only inside the disposable app made by test-update.sh.
func TestInstallFixture(t *testing.T) {
	root := os.Getenv("TICKER_UPDATE_FIXTURE")
	if root == "" {
		t.Skip()
	}
	exe, _ := os.Executable()
	if exe != filepath.Join(root, "Fixture.app/Contents/MacOS/probe") || !strings.HasPrefix(filepath.Base(root), "update-test.") {
		t.Fatal("unexpected update target")
	}
	if !mygo.Updater.Enabled() {
		t.Fatal("updater disabled")
	}
	ctx := context.Background()
	if os.Getenv("TICKER_LIVE_UPDATE") == "1" {
		up, e := mygo.Updater.Check(ctx)
		if e != nil || up == nil {
			t.Fatal(e)
		}
		if e = up.Install(ctx, nil); e != nil {
			t.Fatal(e)
		}
		return
	}
	b, e := os.ReadFile(os.Getenv("TICKER_FIXTURE_ARCHIVE"))
	if e != nil {
		t.Fatal(e)
	}
	mygo.Updater.SetSource(fixtureFeed{b})
	up, e := mygo.Updater.Check(ctx)
	if e != nil || up == nil {
		t.Fatal(e)
	}
	b[0] ^= 1
	if e = up.Install(ctx, nil); e == nil || !strings.Contains(e.Error(), "not signed") {
		t.Fatal("expected signature rejection", e)
	}
	b[0] ^= 1
	if e = up.Install(ctx, nil); e != nil {
		t.Fatal(e)
	}
	mygo.App.SetVersion(up.Version)
	if again, e := mygo.Updater.Check(ctx); again != nil || e != nil {
		t.Fatal("repeated update", e)
	}
}
