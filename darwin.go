//go:build darwin

package movetoapplications

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func home() string {
	h, _ := os.UserHomeDir()
	return h
}

func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	return exe, nil
}

// Check prüft, ob die laufende App verschoben werden sollte.
func Check() (Info, error) {
	exe, err := executable()
	if err != nil {
		return Info{}, err
	}
	return check(exe, home(), dirWritable)
}

// trashItem legt einen Pfad in den Papierkorb (bei Namensgleichheit mit Uhrzeit).
func trashItem(p string) error {
	trash := filepath.Join(home(), ".Trash")
	os.MkdirAll(trash, 0o700)
	dst := filepath.Join(trash, filepath.Base(p))
	if _, err := os.Stat(dst); err == nil {
		ext := filepath.Ext(dst)
		dst = strings.TrimSuffix(dst, ext) + " " + time.Now().Format("15-04-05") + ext
	}
	if err := os.Rename(p, dst); err == nil {
		return nil
	}
	return os.RemoveAll(p)
}

// Move kopiert die App in den Programme-Ordner und plant den Neustart der
// Kopie. Danach muss sich die App selbst beenden (z. B. app.Quit()); erst
// dann wird das Original in den Papierkorb gelegt und die Kopie gestartet.
func Move(opts ...Options) error {
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	info, err := Check()
	if err != nil {
		return err
	}
	if info.Development {
		return fmt.Errorf("movetoapplications: Entwicklungsversion wird nicht verschoben")
	}
	if err := os.MkdirAll(info.TargetDir, 0o755); err != nil {
		return err
	}
	// ältere Version am Ziel ersetzen
	if _, err := os.Stat(info.Destination); err == nil {
		if err := trashItem(info.Destination); err != nil {
			return fmt.Errorf("movetoapplications: %s lässt sich nicht ersetzen: %w", info.Destination, err)
		}
	}
	// ditto erhält Signatur, Rechte und erweiterte Attribute
	if out, err := exec.Command("/usr/bin/ditto", info.Bundle, info.Destination).CombinedOutput(); err != nil {
		return fmt.Errorf("movetoapplications: Kopieren fehlgeschlagen: %v %s", err, out)
	}
	// Download-Quarantäne entfernen, sonst versetzt macOS die Kopie erneut
	exec.Command("/usr/bin/xattr", "-dr", "com.apple.quarantine", info.Destination).Run()

	original := info.Bundle
	if info.Translocated {
		original = findOriginal(filepath.Base(info.Bundle), home())
	}
	script := filepath.Join(os.TempDir(), fmt.Sprintf("movetoapplications-%d.sh", os.Getpid()))
	sh := relaunchScript(os.Getpid(), original, info.Destination, filepath.Join(home(), ".Trash"), script, opt)
	if err := os.WriteFile(script, []byte(sh), 0o755); err != nil {
		return err
	}
	cmd := exec.Command("/bin/sh", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // überlebt das Beenden der App
	return cmd.Start()
}

// ---------------------------------------------------------------- „Nicht mehr fragen“

func bundleID(bundle string) string {
	out, err := exec.Command("/usr/bin/defaults", "read", filepath.Join(bundle, "Contents", "Info"), "CFBundleIdentifier").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

const suppressKey = "moveToApplicationsSuppressAlert"

func defaultsDomain() string {
	if info, err := Check(); err == nil {
		if id := bundleID(info.Bundle); id != "" {
			return id
		}
	}
	return "de.bastel-code.movetoapplications"
}

// Suppressed meldet, ob der Nutzer „Nicht mehr fragen“ gewählt hat
// (gespeichert in den UserDefaults der App).
func Suppressed() bool {
	out, err := exec.Command("/usr/bin/defaults", "read", defaultsDomain(), suppressKey).Output()
	return err == nil && strings.TrimSpace(string(out)) == "1"
}

// SetSuppressed speichert bzw. löscht „Nicht mehr fragen“.
func SetSuppressed(on bool) error {
	if on {
		return exec.Command("/usr/bin/defaults", "write", defaultsDomain(), suppressKey, "-bool", "true").Run()
	}
	return exec.Command("/usr/bin/defaults", "delete", defaultsDomain(), suppressKey).Run()
}

// ---------------------------------------------------------------- eingebauter Dialog

func iconPath(bundle string) string {
	res := filepath.Join(bundle, "Contents", "Resources")
	if out, err := exec.Command("/usr/bin/defaults", "read", filepath.Join(bundle, "Contents", "Info"), "CFBundleIconFile").Output(); err == nil {
		name := strings.TrimSpace(string(out))
		if !strings.HasSuffix(name, ".icns") {
			name += ".icns"
		}
		if _, err := os.Stat(filepath.Join(res, name)); err == nil {
			return filepath.Join(res, name)
		}
	}
	if m, _ := filepath.Glob(filepath.Join(res, "*.icns")); len(m) > 0 {
		return m[0]
	}
	return ""
}

func asq(s string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

// AskAndMove zeigt – falls nötig und nicht abgeschaltet – einen Systemdialog
// („Verschieben“ / „Später“ / „Nicht mehr fragen“) und verschiebt bei
// Zustimmung. Bei moved == true muss die App sich danach beenden (quit wird,
// falls angegeben, selbst aufgerufen). lang: "de", "en" oder "" (automatisch).
func AskAndMove(lang string, quit func()) (moved bool, err error) {
	info, err := Check()
	if err != nil || !info.NeedsMove || Suppressed() {
		return false, err
	}
	t := texts(lang)
	app := strings.TrimSuffix(filepath.Base(info.Bundle), ".app")
	where := t.system
	if info.TargetDir != "/Applications" {
		where = t.user
	}
	msg := fmt.Sprintf(t.message, app, info.FromLabel, where)
	script := fmt.Sprintf(`activate
set r to display dialog %s with title %s buttons {%s, %s, %s} default button %s`,
		asq(msg), asq(fmt.Sprintf(t.title, where)), asq(t.never), asq(t.later), asq(t.move), asq(t.move))
	if ic := iconPath(info.Bundle); ic != "" {
		script += " with icon POSIX file " + asq(ic)
	}
	script += "\nreturn button returned of r"
	out, err := exec.Command("/usr/bin/osascript", "-e", script).Output()
	if err != nil {
		return false, nil // Dialog geschlossen
	}
	switch strings.TrimSpace(string(out)) {
	case t.never:
		return false, SetSuppressed(true)
	case t.move:
		if err := Move(); err != nil {
			return false, err
		}
		if quit != nil {
			go func() {
				time.Sleep(200 * time.Millisecond)
				quit()
			}()
		}
		return true, nil
	}
	return false, nil
}

func systemLang() string {
	out, _ := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
	s := strings.ToLower(string(out))
	if i := strings.IndexAny(s, "abcdefghijklmnopqrstuvwxyz"); i >= 0 && strings.HasPrefix(s[i:], "de") {
		return "de"
	}
	return "en"
}
