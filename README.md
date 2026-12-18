# go-movetoapplications

[![Version](https://img.shields.io/github/v/tag/bastel-code-org/go-movetoapplications.svg?style=flat-square)](https://github.com/bastel-code-org/go-movetoapplications/tags)
[![Stars](https://img.shields.io/github/stars/bastel-code-org/go-movetoapplications.svg?style=flat-square)](https://github.com/bastel-code-org/go-movetoapplications/stargazers)
[![License](https://img.shields.io/github/license/bastel-code-org/go-movetoapplications.svg?style=flat-square)](https://github.com/bastel-code-org/go-movetoapplications/blob/main/LICENSE)


Bietet macOS-Apps in **Go** an, sich beim Start in den Programme-Ordner zu verschieben –
das Gegenstück zum Swift-Paket [MoveToApplications](https://github.com/bastel-code-org/MoveToApplications).

Ohne Abhängigkeiten, unabhängig vom Oberflächen-Framework (Wails 2/3, Fyne, eigene Lösungen).
Unter Windows und Linux macht es nichts, man kann es also ohne Build-Tags überall einbinden.

© Bastel & Code – Torsten Hofmann · MIT-Lizenz

## Einbinden

```bash
go get github.com/bastel-code-org/go-movetoapplications@latest
```

## Variante 1: eingebauter Dialog (eine Zeile)

```go
import "github.com/bastel-code-org/go-movetoapplications"

// z. B. kurz nach dem Start, wenn das Fenster steht:
movetoapplications.AskAndMove("", func() { app.Quit() })
```

Zeigt – nur wenn nötig – einen macOS-Dialog mit dem App-Symbol:
**Verschieben** · **Später** · **Nicht mehr fragen** (Deutsch oder Englisch je nach Systemsprache,
fest mit `"de"`/`"en"`).

## Variante 2: eigene Rückfrage in der App-Oberfläche

```go
info, _ := movetoapplications.Check()
if info.NeedsMove && !movetoapplications.Suppressed() {
    // eigenen Dialog zeigen, z. B. im Wails-Frontend:
    // „<App> läuft aus info.FromLabel. In den Programme-Ordner verschieben?“
}

// bei „Verschieben“:
if err := movetoapplications.Move(); err == nil {
    app.Quit() // erst nach dem Beenden wird umgezogen und neu gestartet
}

// bei „Nicht mehr fragen“:
movetoapplications.SetSuppressed(true)
```

## Was passiert

| Schritt | Verhalten |
|---|---|
| Prüfung | Fragt nur, wenn die App **nicht** in `/Applications` oder `~/Applications` liegt. Entwicklungsversionen (`*.dev.app`) und `go run` werden ignoriert. |
| Ziel | `/Applications`, wenn beschreibbar, sonst `~/Applications`. Eine ältere Version am Ziel kommt in den Papierkorb. |
| Kopieren | mit `ditto` – Signatur, Rechte und Liquid-Glass-Icon (`Assets.car`) bleiben erhalten. Danach wird die Download-Quarantäne entfernt. |
| Neustart | Ein kleines Hilfsskript wartet, bis die App beendet ist, legt das Original in den Papierkorb (bei Namensgleichheit mit Uhrzeit) und startet die Kopie. |
| App Translocation | Startet macOS die App aus einer versteckten Kopie, wird das Original in Downloads, Schreibtisch und Dokumente gesucht. |
| „Nicht mehr fragen“ | wird in den UserDefaults der App gespeichert (`moveToApplicationsSuppressAlert`). |

Optionen: `movetoapplications.Move(movetoapplications.Options{KeepOriginal: true, NoRelaunch: true})`.

## API

```go
func Check() (Info, error)
func Move(opts ...Options) error
func AskAndMove(lang string, quit func()) (moved bool, err error)
func Suppressed() bool
func SetSuppressed(on bool) error

type Info struct {
    Bundle, TargetDir, Destination, FromLabel string
    NeedsMove, Translocated, Development      bool
}
type Options struct{ KeepOriginal, NoRelaunch bool }
```
