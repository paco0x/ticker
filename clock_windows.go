package main

import (
	"fmt"
	"html"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// DesktopWindowXamlSource hosts the same Windows.UI.Xaml caption style
// as SystemTray's TimeInnerTextBlock and DateInnerTextBlock. All calls
// stay on MyGo's STA thread, including shutdown.
var (
	combase      = windows.NewLazySystemDLL("combase.dll")
	newString    = combase.NewProc("WindowsCreateString")
	deleteString = combase.NewProc("WindowsDeleteString")
	activate     = combase.NewProc("RoActivateInstance")
	getFactory   = combase.NewProc("RoGetActivationFactory")
)

type xamlObject struct{ vtbl *[8]uintptr }

func (o *xamlObject) release() {
	if o != nil {
		syscall.SyscallN(o.vtbl[2], uintptr(unsafe.Pointer(o)))
	}
}
func (o *xamlObject) query(id string) *xamlObject {
	iid, err := windows.GUIDFromString(id)
	if err != nil {
		return nil
	}
	var v *xamlObject
	syscall.SyscallN(o.vtbl[0], uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&v)))
	return v
}
func hstring(s string) uintptr {
	b, err := windows.UTF16FromString(s)
	if err != nil {
		return 0
	}
	var h uintptr
	newString.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)-1), uintptr(unsafe.Pointer(&h)))
	return h
}

type clockHost struct {
	source, reader *xamlObject
	hwnd           uintptr
	markup         string
	width, height  int
}

func xamlFactory(class, id string) *xamlObject {
	name := hstring("Windows.UI.Xaml." + class)
	defer deleteString.Call(name)
	iid, err := windows.GUIDFromString(id)
	if err != nil {
		return nil
	}
	var factory *xamlObject
	getFactory.Call(name, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&factory)))
	return factory
}

// IXamlSourceTransparency on Window.Current controls the islands on this thread.
func transparentClock() bool {
	f := xamlFactory("Window", "{93328409-4EA1-4AFA-83DC-0C4E73E88BB1}")
	if f == nil {
		return false
	}
	defer f.release()
	var current *xamlObject
	syscall.SyscallN(f.vtbl[6], uintptr(unsafe.Pointer(f)), uintptr(unsafe.Pointer(&current)))
	if current == nil {
		return false
	}
	defer current.release()
	t := current.query("{06636C29-5A17-458D-8EA2-2422D997A922}")
	if t == nil {
		return false
	}
	defer t.release()
	hr, _, _ := syscall.SyscallN(t.vtbl[7], uintptr(unsafe.Pointer(t)), 1)
	return int32(hr) >= 0
}

func openClock(parent uintptr) *clockHost {
	if v, err := windows.RtlGetVersion(), activate.Find(); err != nil || v.BuildNumber < 18362 {
		return nil
	}
	name := hstring("Windows.UI.Xaml.Hosting.DesktopWindowXamlSource")
	defer deleteString.Call(name)
	var obj *xamlObject
	activate.Call(name, uintptr(unsafe.Pointer(&obj)))
	if obj == nil {
		return nil
	}
	defer obj.release()
	native := obj.query("{3CBCF1BF-2F76-4E9C-96AB-E84B37972554}")
	if native == nil {
		return nil
	}
	defer native.release()
	if !transparentClock() {
		return nil
	}
	h := &clockHost{source: obj.query("{D585BFE1-00FF-51BE-BA1D-A1329956EA0A}")}
	if h.source == nil {
		return nil
	}
	// IDesktopWindowXamlSourceNative::AttachToWindow, get_WindowHandle.
	hr, _, _ := syscall.SyscallN(native.vtbl[3], uintptr(unsafe.Pointer(native)), parent)
	if int32(hr) < 0 {
		h.close()
		return nil
	}
	var child uintptr
	syscall.SyscallN(native.vtbl[4], uintptr(unsafe.Pointer(native)), uintptr(unsafe.Pointer(&child)))
	h.hwnd = child
	h.reader = xamlFactory("Markup.XamlReader", "{9891C6BD-534F-4955-B85A-8A8DC0DCA602}")
	if child == 0 || h.reader == nil {
		h.close()
		return nil
	}
	// Let the existing MyGo surface handle clicks and context menus.
	user32.NewProc("EnableWindow").Call(child, 0)
	return h
}
func (h *clockHost) close() {
	if h == nil {
		return
	}
	if c := h.source.query("{30D5A829-7FA4-4026-83BB-D75BAE4EA99E}"); c != nil {
		syscall.SyscallN(c.vtbl[6], uintptr(unsafe.Pointer(c))) // IClosable.Close
		c.release()
	}
	h.source.release()
	h.reader.release()
}

func clockMarkup(g priceGrid, ap appearance, dark bool) string {
	theme := "Light"
	if dark {
		theme = "Dark"
	}
	attrs := ` Foreground="#E4000000"`
	if dark {
		attrs = ` Foreground="#FFFFFFFF"`
	}
	if ap.Size != 12 {
		attrs += fmt.Sprintf(" FontSize=\"%d\"", ap.Size)
	}
	if ap.Bold {
		attrs += " FontWeight=\"Bold\""
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<StackPanel xmlns="http://schemas.microsoft.com/winfx/2006/xaml/presentation" Orientation="Horizontal" Spacing="12" RequestedTheme="%s" HorizontalAlignment="Right" VerticalAlignment="Center" Margin="0,0,1,2" IsHitTestVisible="False">`, theme)
	for col := 0; col < min(g.columns, len(g.cells)); col++ {
		b.WriteString(`<StackPanel Orientation="Horizontal" Spacing="4">`)
		for _, align := range []string{"Left", "Right"} {
			b.WriteString("<StackPanel>")
			for i := col; i < len(g.cells); i += g.columns {
				label, value, _ := strings.Cut(g.cells[i], " ")
				if align == "Right" {
					label = value
				}
				// Only literal Run content comes from the watchlist.
				fmt.Fprintf(&b, `<TextBlock Style="{StaticResource CaptionTextBlockStyle}" Typography.NumeralAlignment="Tabular" TextAlignment="%s"%s><Run>%s</Run></TextBlock>`, align, attrs, html.EscapeString(label))
			}
			b.WriteString("</StackPanel>")
		}
		b.WriteString("</StackPanel>")
	}
	b.WriteString("</StackPanel>")
	return b.String()
}

func (h *clockHost) update(markup string, width, height int) bool {
	if h == nil {
		return false
	}
	if markup == "" {
		if h.markup != "" {
			setPos.Call(h.hwnd, 0, 0, 0, 0, 0, 0x97)
			h.markup = ""
		}
		return false
	}
	if markup == h.markup && width == h.width && height == h.height {
		return true
	}
	if markup != h.markup {
		s := hstring(markup)
		defer deleteString.Call(s)
		var obj *xamlObject
		syscall.SyscallN(h.reader.vtbl[6], uintptr(unsafe.Pointer(h.reader)), s, uintptr(unsafe.Pointer(&obj))) // Load
		if obj == nil {
			return h.update("", 0, 0)
		}
		defer obj.release()
		elem := obj.query("{676D0BE9-B65C-41C6-BA40-58CF87F201C1}")
		if elem == nil {
			return h.update("", 0, 0)
		}
		defer elem.release()
		hr, _, _ := syscall.SyscallN(h.source.vtbl[7], uintptr(unsafe.Pointer(h.source)), uintptr(unsafe.Pointer(elem))) // put_Content
		if int32(hr) < 0 {
			return h.update("", 0, 0)
		}
	}
	ok, _, _ := setPos.Call(h.hwnd, 1, 0, 0, uintptr(width), uintptr(height), 0x50)
	if ok == 0 {
		return h.update("", 0, 0)
	}
	h.markup, h.width, h.height = markup, width, height
	return true
}
