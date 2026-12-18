// Minimalbeispiel: als .app gebaut zeigt es beim Start den eingebauten Dialog.
package main

import (
	"fmt"
	"os"

	"github.com/bastel-code-org/go-movetoapplications"
)

func main() {
	info, err := movetoapplications.Check()
	fmt.Printf("%+v %v\n", info, err)
	moved, err := movetoapplications.AskAndMove("", func() { os.Exit(0) })
	fmt.Println("verschoben:", moved, err)
	select {} // App läuft weiter, bis quit aufgerufen wird
}
