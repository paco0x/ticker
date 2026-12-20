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

func TestMenuEdges(t *testing.T) {
	r := mygo.Rectangle{X: -120, Y: 4, Width: 100, Height: 22}
	d := mygo.Display{Bounds: mygo.Rectangle{X: -1440, Width: 1440, Height: 960}, WorkArea: mygo.Rectangle{X: -1440, Y: 32, Width: 1440, Height: 900}}
	for _, y := range []int{0, 1, 18, 29, 31, 32} {
		if !inBar(mygo.Point{X: -60, Y: y}, r, d) {
			t.Fatal(y)
		}
	}
	if inBar(mygo.Point{X: -10, Y: 16}, r, d) || inBar(mygo.Point{X: -60, Y: 36}, r, d) {
		t.Fatal()
	}
	b := panelRect(r, d.WorkArea, 100, panelWidth)
	if b.X+b.Width > 0 || b.Height != 132+16*28 {
		t.Fatal(b)
	}
}
