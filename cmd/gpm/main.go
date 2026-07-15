// Command gpm is the Git Profile Manager CLI.
package main

import (
	"os"

	"github.com/tarunawahyudi/gpm/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
