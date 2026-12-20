package main

import (
	"fmt"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
	"os"
	"testing"
	"time"
)

// Opt-in smoke test with synthetic data. It never reads the user's preferences or credentials.
func TestMain(m *testing.M) {
	if os.Getenv("TICKER_NATIVE") != "1" {
		os.Exit(m.Run())
	}
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.WhenReady(func() {
		a := sample()
		a.keys.keys = []account{{"Demo", "test-only-key"}}
		a.mount()
		go func() {
			time.Sleep(500 * time.Millisecond)
			for i := 0; i < 4; i++ {
				mygo.RunOnMain(func() {
					b := statusFont(a.cfg.Appearance)
					if b == 0 {
						panic("status button missing")
					}
					b.Send(objc.RegisterName("performClick:"), uintptr(0))
				})
				time.Sleep(250 * time.Millisecond)
				mygo.RunOnMain(func() {
					d := a.panelDisplay
					fmt.Println("click", i+1, a.win.IsVisible(), a.win.Bounds())
					if a.win.Bounds().Y > d.WorkArea.Y+12 {
						panic("misplaced panel")
					}
					if a.win.IsVisible() != (i%2 == 0) {
						panic("toggle")
					}
				})
			}
			mygo.RunOnMain(a.open)
			time.Sleep(650 * time.Millisecond)
			mygo.RunOnMain(func() {
				if !a.prefs.IsVisible() {
					panic("settings")
				}
				a.prefs.Hide()
				mygo.App.Quit()
			})
		}()
	})
	if e := mygo.App.Run(); e != nil {
		panic(e)
	}
}
