// Package movetoapplications bietet macOS-Apps in Go an, sich beim ersten Start
// in den Programme-Ordner zu verschieben – das Gegenstück zum Swift-Paket
// MoveToApplications von Bastel & Code.
//
// Typischer Ablauf (z. B. in einer Wails-App):
//
//	info, _ := movetoapplications.Check()
//	if info.NeedsMove && !movetoapplications.Suppressed() {
//	    // eigene Rückfrage zeigen – oder AskAndMove() für den eingebauten Dialog
//	    if err := movetoapplications.Move(); err == nil {
//	        app.Quit() // Kopie startet, sobald diese App beendet ist
//	    }
//	}
//
// Unter Windows und Linux meldet Check nie etwas und Move liefert ErrUnsupported.
//
// Created by Torsten Hofmann – © Bastel & Code
package movetoapplications

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrUnsupported wird außerhalb von macOS zurückgegeben.
var ErrUnsupported = errors.New("movetoapplications: nur unter macOS verfügbar")

// ErrNotBundle: das Programm läuft nicht aus einem .app-Paket (z. B. go run).
var ErrNotBundle = errors.New("movetoapplications: Programm läuft nicht aus einem .app-Paket")

// Info beschreibt den aktuellen Ort der App und das Ziel.
type Info struct {
	Bundle       string // aktueller Pfad des .app-Pakets
	NeedsMove    bool   // liegt nicht in /Applications oder ~/Applications
	Translocated bool   // macOS startet die App aus einer versteckten Kopie (App Translocation)
	Development  bool   // Entwicklungsversion (*.dev.app) – wird nie verschoben
	TargetDir    string // /Applications oder ~/Applications
	Destination  string // vollständiger Zielpfad
	FromLabel    string // lesbarer Herkunftsort, z. B. "~/Downloads"
}

// Options steuern Move.
type Options struct {
	KeepOriginal bool // Original nicht in den Papierkorb legen
	NoRelaunch   bool // Kopie nach dem Beenden nicht starten
}

// ---------------------------------------------------------------- reine Logik (plattformunabhängig, testbar)

// bundleFromExecutable leitet aus …/Name.app/Contents/MacOS/Name den .app-Pfad ab.
func bundleFromExecutable(exe string) (string, error) {
	b := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if !strings.HasSuffix(strings.ToLower(b), ".app") || filepath.Base(filepath.Dir(exe)) != "MacOS" {
		return "", ErrNotBundle
	}
	return b, nil
}

func applicationsDirs(home string) (system, user string) {
	return "/Applications", filepath.Join(home, "Applications")
}

func isInApplications(bundle, home string) bool {
	sys, user := applicationsDirs(home)
	return strings.HasPrefix(bundle, sys+"/") || strings.HasPrefix(bundle, user+"/")
}

func isTranslocated(bundle string) bool {
	return strings.Contains(bundle, "/AppTranslocation/")
}

func isDevelopment(bundle string) bool {
	return strings.HasSuffix(strings.ToLower(bundle), ".dev.app")
}

// targetDir: /Applications, wenn beschreibbar, sonst ~/Applications.
func targetDir(home string, writable func(string) bool) string {
	sys, user := applicationsDirs(home)
	if writable(sys) {
		return sys
	}
	return user
}

func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".movetoapplications-")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}

func fromLabel(bundle, home string, translocated bool) string {
	if translocated {
		return "~/Downloads"
	}
	d := filepath.Dir(bundle)
	if home != "" && strings.HasPrefix(d, home) {
		return "~" + strings.TrimPrefix(d, home)
	}
	return d
}

// findOriginal sucht bei App Translocation das Original an den üblichen Orten.
func findOriginal(name, home string) string {
	for _, d := range []string{"Downloads", "Desktop", "Documents"} {
		c := filepath.Join(home, d, name)
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

func check(exe, home string, writable func(string) bool) (Info, error) {
	b, err := bundleFromExecutable(exe)
	if err != nil {
		return Info{}, err
	}
	in := Info{Bundle: b, Translocated: isTranslocated(b), Development: isDevelopment(b)}
	in.NeedsMove = !in.Development && !isInApplications(b, home)
	in.TargetDir = targetDir(home, writable)
	in.Destination = filepath.Join(in.TargetDir, filepath.Base(b))
	in.FromLabel = fromLabel(b, home, in.Translocated)
	return in, nil
}

// shq setzt einen Pfad sicher in einfache Anführungszeichen für /bin/sh.
func shq(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// relaunchScript wartet auf das Ende der laufenden App, räumt das Original in
// den Papierkorb und startet die Kopie.
func relaunchScript(pid int, original, dst, trash, self string, opt Options) string {
	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	fmt.Fprintf(&b, "while kill -0 %d 2>/dev/null; do sleep 0.3; done\n", pid)
	if original != "" && !opt.KeepOriginal && original != dst {
		fmt.Fprintf(&b, "T=%s; O=%s; N=$(basename \"$O\"); D=\"$T/$N\"\n", shq(trash), shq(original))
		b.WriteString("[ -e \"$D\" ] && D=\"$T/${N%.app} $(date +%H-%M-%S).app\"\n")
		b.WriteString("mkdir -p \"$T\"; mv \"$O\" \"$D\" 2>/dev/null || rm -rf \"$O\"\n")
	}
	if !opt.NoRelaunch {
		fmt.Fprintf(&b, "/usr/bin/open %s\n", shq(dst))
	}
	fmt.Fprintf(&b, "rm -f %s\n", shq(self))
	return b.String()
}
