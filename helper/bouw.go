//go:build ignore

// Bouwt de downloads van F1 Koppeling: F1-Koppeling-Mac.zip en F1-Koppeling-Windows.zip.
// Draaien vanuit de map helper: go run bouw.go
// Het versienummer komt uit main.go. Alleen Go is nodig; bouwen kan op elke computer.
package main

import (
	"archive/zip"
	"bytes"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Go 1.26 is de laatste versie die macOS 12 ondersteunt (de Mac van Luuk). Go haalt hem zelf op.
// Hoort bij LSMinimumSystemVersion hieronder; universeel() controleert dat.
const goVersie, minMacOS = "go1.26.12", 12

const plist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>F1 Koppeling</string>
<key>CFBundleDisplayName</key><string>F1 Koppeling</string>
<key>CFBundleIdentifier</key><string>io.github.unlucky89lj.f1koppeling</string>
<key>CFBundleVersion</key><string>VERSIE</string>
<key>CFBundleShortVersionString</key><string>VERSIE</string>
<key>CFBundleExecutable</key><string>F1Koppeling</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>LSMinimumSystemVersion</key><string>12.0</string>
<key>LSUIElement</key><true/>
</dict></plist>`

type bestand struct {
	naam   string // eindigt op / bij een map
	inhoud []byte
	mode   os.FileMode
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func bouw(tmp, goos, arch, ldflags string) []byte {
	uit := filepath.Join(tmp, goos+"-"+arch)
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", ldflags, "-o", uit, "main.go", "f1.go", "radio.go")
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+arch, "CGO_ENABLED=0", "GOTOOLCHAIN="+goVersie)
	cmd.Stderr = os.Stderr
	check(cmd.Run())
	b, err := os.ReadFile(uit)
	check(err)
	return b
}

func minimaleMacOS(b []byte) uint32 {
	f, err := macho.NewFile(bytes.NewReader(b))
	check(err)
	for _, l := range f.Loads {
		if r := l.Raw(); f.ByteOrder.Uint32(r) == 0x32 { // LC_BUILD_VERSION
			return f.ByteOrder.Uint32(r[12:]) >> 16
		}
	}
	return 0
}

// Eén programma voor Intel en Apple Silicon: een Mach-O fat header met daarachter beide versies,
// elk uitgelijnd op 16 kB (2^14), zoals macOS verlangt.
func universeel(intel, arm []byte) []byte {
	const macho64, uitlijning = 0xfeedfacf, 1 << 14
	var kop, inhoud bytes.Buffer
	binary.Write(&kop, binary.BigEndian, []uint32{0xcafebabe, 2})
	plek := uitlijning
	for _, b := range [][]byte{intel, arm} {
		if binary.LittleEndian.Uint32(b) != macho64 {
			log.Fatal("geen 64-bits Mac-programma")
		}
		if v := minimaleMacOS(b); v != minMacOS {
			log.Fatalf("dit Mac-programma vraagt macOS %d, verwacht was %d", v, minMacOS)
		}
		cpu, sub := binary.LittleEndian.Uint32(b[4:]), binary.LittleEndian.Uint32(b[8:])
		binary.Write(&kop, binary.BigEndian, []uint32{cpu, sub, uint32(plek), uint32(len(b)), 14})
		inhoud.Write(b)
		inhoud.Write(make([]byte, -len(b)&(uitlijning-1)))
		plek = uitlijning + inhoud.Len()
	}
	kop.Write(make([]byte, uitlijning-kop.Len()))
	return append(kop.Bytes(), inhoud.Bytes()...)
}

func inpakken(naam string, bestanden ...bestand) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, b := range bestanden {
		h := &zip.FileHeader{Name: b.naam, Method: zip.Deflate, Modified: time.Now()}
		h.SetMode(b.mode)
		w, err := z.CreateHeader(h)
		check(err)
		_, err = w.Write(b.inhoud)
		check(err)
	}
	check(z.Close())
	check(os.WriteFile(naam, buf.Bytes(), 0o644))
	fmt.Printf("%s: %.1f MB\n", naam, float64(buf.Len())/1e6)
}

func main() {
	log.SetFlags(0)
	bron, err := os.ReadFile("main.go")
	check(err)
	m := regexp.MustCompile(`"version":"([\d.]+)"`).FindSubmatch(bron)
	if m == nil {
		log.Fatal("geen versienummer gevonden in main.go")
	}
	versie := string(m[1])
	radio, err := os.ReadFile("radio.go")
	check(err)
	if !bytes.Contains(radio, []byte(`"F1Koppeling/`+versie+`"`)) {
		log.Fatalf("radio.go noemt een andere versie dan main.go (%s)", versie)
	}

	tmp, err := os.MkdirTemp("", "f1koppeling")
	check(err)
	defer os.RemoveAll(tmp)
	mac := universeel(bouw(tmp, "darwin", "amd64", "-s -w"), bouw(tmp, "darwin", "arm64", "-s -w"))
	windows := bouw(tmp, "windows", "amd64", "-s -w -H=windowsgui")

	const app = "F1 Koppeling.app/"
	inpakken("F1-Koppeling-Mac.zip",
		bestand{app, nil, os.ModeDir | 0o755},
		bestand{app + "Contents/", nil, os.ModeDir | 0o755},
		bestand{app + "Contents/MacOS/", nil, os.ModeDir | 0o755},
		bestand{app + "Contents/Info.plist", []byte(strings.ReplaceAll(plist, "VERSIE", versie)), 0o644},
		bestand{app + "Contents/MacOS/F1Koppeling", mac, 0o755})
	inpakken("F1-Koppeling-Windows.zip", bestand{"F1-Koppeling.exe", windows, 0o755})
	fmt.Println("F1 Koppeling", versie, "gebouwd.")
}
