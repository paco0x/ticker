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
		showcasePrices(a)
		a.cfg.TranslucentPanel = true
		a.mount()
		go func() {
			time.Sleep(500 * time.Millisecond)
			for i := 0; i < 6; i++ {
				mygo.RunOnMain(func() {
					if i == 2 || i == 4 {
						a.setTranslucentPanel(i == 4)
					}
					b := statusFont(a.cfg.Appearance)
					if b == 0 {
						panic("status button missing")
					}
					b.Send(objc.RegisterName("performClick:"), uintptr(0))
				})
				time.Sleep(250 * time.Millisecond)
				mygo.RunOnMain(func() {
					if i%2 == 0 {
						view := objc.ID(a.win.NativeHandle()).Send(objc.RegisterName("contentView"))
						if hasPanelMaterial(view) != a.cfg.TranslucentPanel {
							panic("unexpected panel material")
						}
					}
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
			mygo.RunOnMain(func() { a.preferenceTab.Set(appearanceTab); a.open() })
			time.Sleep(650 * time.Millisecond)
			mygo.RunOnMain(func() {
				if !a.prefs.IsVisible() {
					panic("settings")
				}
				if !a.previewPanel() {
					panic("preview failed")
				}
			})
			time.Sleep(350 * time.Millisecond)
			mygo.RunOnMain(func() {
				if !a.win.IsVisible() || !a.prefs.IsVisible() {
					panic("missing preview")
				}
				a.win.Hide()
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
	b := panelRect(r, d.WorkArea, 1200, panelWidth)
	if b.X+b.Width > 0 || b.Height != 810 {
		t.Fatal(b)
	}
}

func hasPanelMaterial(view objc.ID) bool {
	sel := objc.RegisterName
	for _, name := range []string{"NSGlassEffectView", "NSVisualEffectView"} {
		if cls := objc.GetClass(name); cls != 0 && view.Send(sel("isKindOfClass:"), cls) != 0 {
			if name == "NSGlassEffectView" && view.Send(sel("style")) != 1 {
				panic("expected clear glass")
			}
			return true
		}
	}
	children := view.Send(sel("subviews"))
	for i, n := uintptr(0), uintptr(children.Send(sel("count"))); i < n; i++ {
		if hasPanelMaterial(children.Send(sel("objectAtIndex:"), i)) {
			return true
		}
	}
	return false
}
