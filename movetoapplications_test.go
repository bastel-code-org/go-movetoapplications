package movetoapplications

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBundleFromExecutable(t *testing.T) {
	b, err := bundleFromExecutable("/Users/t/Downloads/Taktfinder.app/Contents/MacOS/Taktfinder")
	if err != nil || b != "/Users/t/Downloads/Taktfinder.app" {
		t.Fatal(b, err)
	}
	if _, err := bundleFromExecutable("/usr/local/bin/taktfinder"); err != ErrNotBundle {
		t.Fatal("kein Bundle erwartet")
	}
}

func TestCheck(t *testing.T) {
	home := "/Users/t"
	yes := func(string) bool { return true }
	no := func(string) bool { return false }
	cases := []struct {
		exe                string
		writable           func(string) bool
		needs, transl, dev bool
		target, from       string
	}{
		{"/Users/t/Downloads/A.app/Contents/MacOS/A", yes, true, false, false, "/Applications", "~/Downloads"},
		{"/Users/t/Downloads/A.app/Contents/MacOS/A", no, true, false, false, "/Users/t/Applications", "~/Downloads"},
		{"/Applications/A.app/Contents/MacOS/A", yes, false, false, false, "/Applications", "/Applications"},
		{"/Users/t/Applications/A.app/Contents/MacOS/A", yes, false, false, false, "/Applications", "~/Applications"},
		{"/private/var/folders/x/T/AppTranslocation/123/d/A.app/Contents/MacOS/A", yes, true, true, false, "/Applications", "~/Downloads"},
		{"/Users/t/dev/bin/a.dev.app/Contents/MacOS/a", yes, false, false, true, "/Applications", "~/dev/bin"},
	}
	for _, c := range cases {
		in, err := check(c.exe, home, c.writable)
		if err != nil {
			t.Fatal(err)
		}
		if in.NeedsMove != c.needs || in.Translocated != c.transl || in.Development != c.dev || in.TargetDir != c.target || in.FromLabel != c.from {
			t.Errorf("%s: %+v", c.exe, in)
		}
	}
}

func TestRelaunchScript(t *testing.T) {
	home := t.TempDir()
	trash := filepath.Join(home, ".Trash")
	os.MkdirAll(filepath.Join(trash, "Mein Programm.app"), 0o755)      // Namenskonflikt
	original := filepath.Join(home, "Down'loads", "Mein Programm.app") // Leerzeichen und Apostroph
	os.MkdirAll(filepath.Join(original, "Contents"), 0o755)
	self := filepath.Join(home, "s.sh")
	sh := relaunchScript(999999, original, "/Applications/Mein Programm.app", trash, self, Options{NoRelaunch: true})
	if err := os.WriteFile(self, []byte(sh), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("/bin/sh", self).CombinedOutput(); err != nil {
		t.Fatal(err, string(out), sh)
	}
	if _, err := os.Stat(original); err == nil {
		t.Fatal("Original nicht entfernt")
	}
	m, _ := filepath.Glob(filepath.Join(trash, "Mein Programm *.app"))
	if len(m) != 1 {
		t.Fatal("nicht im Papierkorb:", m)
	}
	if _, err := os.Stat(self); err == nil {
		t.Fatal("Skript hat sich nicht gelöscht")
	}
	if strings.Contains(sh, "/usr/bin/open") {
		t.Fatal("NoRelaunch ignoriert")
	}
}

func TestKeepOriginal(t *testing.T) {
	sh := relaunchScript(1, "/x/A.app", "/Applications/A.app", "/t", "/s", Options{KeepOriginal: true})
	if strings.Contains(sh, "mv ") || !strings.Contains(sh, "/usr/bin/open '/Applications/A.app'") {
		t.Fatal(sh)
	}
}

func TestTexts(t *testing.T) {
	for _, l := range []string{"de", "en"} {
		x := texts(l)
		if x.move == "" || strings.Count(x.message, "%s") != 3 || strings.Count(x.title, "%s") != 1 {
			t.Fatal(l, x)
		}
	}
}
