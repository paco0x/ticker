// Command winbuild produces Windows GUI executables with a per-monitor DPI
// manifest on either macOS or Windows. Run from the repository root.
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"debug/pe"
	"fmt"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func main() {
	if len(os.Args) != 3 || !regexp.MustCompile("^[0-9]+[.][0-9]+[.][0-9]+$").MatchString(os.Args[1]) {
		log.Fatal("usage: go run ./cmd/winbuild x.y.z amd64|arm64")
	}
	v, arch := os.Args[1], os.Args[2]
	if arch != "amd64" && arch != "arm64" {
		log.Fatal("unsupported architecture")
	}
	key, e := os.ReadFile("update.pub")
	check(e)
	target := "windows-" + arch
	const pkg = "github.com/egoist/mygo."
	flags := "-H=windowsgui -X " + pkg + "production=1 -X " + pkg + "packageName=Ticker -X " + pkg + "packageIdentifier=local.paco.CoinTicker -X " + pkg + "packageVersion=" + v +
		" -X " + pkg + "packageUpdateTarget=" + target + " -X " + pkg + "packageUpdateKey=" + strings.TrimSpace(string(key)) + " -X " + pkg + "packageUpdateFeed=https://github.com/paco0x/ticker/releases/latest/download/update-" + target + ".json"
	dir := filepath.Join("dist", target)
	check(os.MkdirAll(dir, 0755))
	obj := "resource_" + target + ".syso"
	obj = strings.ReplaceAll(obj, "-", "_")
	f, e := os.OpenFile(obj, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	check(e)
	defer os.Remove(obj)
	var rs winres.ResourceSet
	img, e := os.Open("Assets/Ticker.png")
	check(e)
	decoded, e := png.Decode(img)
	check(e)
	img.Close()
	icon, e := winres.NewIconFromResizedImage(decoded, nil)
	check(e)
	check(rs.SetIcon(winres.ID(1), icon))
	var vi version.Info
	n, e := fmt.Sscanf(v, "%d.%d.%d", &vi.FileVersion[0], &vi.FileVersion[1], &vi.FileVersion[2])
	check(e)
	if n != 3 {
		panic(v)
	}
	vi.ProductVersion = vi.FileVersion
	for k, val := range map[string]string{"ProductName": "Ticker", "ProductVersion": v, "FileDescription": "Ticker", "FileVersion": v, "OriginalFilename": "Ticker.exe", "MyGoIdentifier": "local.paco.CoinTicker"} {
		check(vi.Set(0x409, k, val))
	}
	rs.SetVersionInfo(vi)
	rs.SetManifest(winres.AppManifest{DPIAwareness: winres.DPIPerMonitorV2, Compatibility: winres.Win10AndAbove, LongPathAware: true, UseCommonControlsV6: true})
	// Unpackaged XAML Islands require maxversiontested in the compatibility block.
	manifest := string(rs.Get(winres.RT_MANIFEST, winres.ID(1), winres.LCIDDefault))
	manifest = strings.Replace(manifest, "<application>", `<application><maxversiontested Id="10.0.26100.0"/>`, 1)
	check(rs.Set(winres.RT_MANIFEST, winres.ID(1), winres.LCIDDefault, []byte(manifest)))
	check(rs.WriteObject(f, winres.Arch(arch)))
	check(f.Close())
	path := filepath.Join(dir, "Ticker.exe")
	cmd := exec.Command("go", "build", "-trimpath", "-tags", "mygo_updates", "-ldflags", flags, "-o", path, ".")
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH="+arch, "CGO_ENABLED=0")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	check(cmd.Run())
	bin, e := pe.Open(path)
	check(e)
	machine := map[string]uint16{"amd64": pe.IMAGE_FILE_MACHINE_AMD64, "arm64": pe.IMAGE_FILE_MACHINE_ARM64}[arch]
	if bin.Machine != machine || bin.Section(".rsrc") == nil || bin.OptionalHeader.(*pe.OptionalHeader64).Subsystem != pe.IMAGE_SUBSYSTEM_WINDOWS_GUI {
		panic("unexpected PE binary")
	}
	bin.Close()
	b, e := os.ReadFile(path)
	check(e)
	base := "dist/Ticker-" + v + "-" + target
	z, e := os.Create(base + ".zip")
	check(e)
	zw := zip.NewWriter(z)
	entry, e := zw.Create("Ticker/Ticker.exe")
	check(e)
	_, e = entry.Write(b)
	check(e)
	check(zw.Close())
	check(z.Close())
	t, e := os.Create(base + ".tar.gz")
	check(e)
	gz := gzip.NewWriter(t)
	tw := tar.NewWriter(gz)
	check(tw.WriteHeader(&tar.Header{Name: "Ticker.exe", Size: int64(len(b)), Mode: 0755}))
	_, e = tw.Write(b)
	check(e)
	check(tw.Close())
	check(gz.Close())
	check(t.Close())
	fmt.Println("Verified", target, v, len(b), "bytes")
}
