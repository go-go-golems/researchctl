package main

import (
	"context"
	"fmt"
	"os"

	"github.com/go-go-golems/researchctl/cmd/researchctl/cmds"
)

func main() {
	if err := cmds.Execute(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
