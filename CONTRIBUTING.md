# Mitmachen

Fehler und Ideen bitte als
[Issue](https://github.com/bastel-code-org/go-movetoapplications/issues) melden. Wenn
das Verschieben nicht klappt, helfen die macOS-Version, der Ort, von dem die
App gestartet wurde (z. B. Downloads), und das verwendete Framework (z. B.
Wails).

## Pull Requests

1. Änderung mit Test (`movetoapplications_test.go`)
2. `gofmt -w .` und `go vet ./...`
3. `go test ./...` muss ohne Fehler durchlaufen

Das Paket kommt ohne Abhängigkeiten aus und unterstützt Go ab Version 1.21.
Unter Windows und Linux muss es sich weiterhin bauen lassen, auch wenn es dort
nichts tut. Neue Dialogtexte bitte immer auf Deutsch und Englisch ergänzen.

Beiträge stehen unter der Lizenz des Projekts (MIT).
