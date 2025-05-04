package cli

import (
	"flag"
	"fmt"
	"os"
)

func HandleHelpFlag() {
	help := flag.Bool("help", false, "Display help information")
	
	flag.Parse()

	if *help {
		msg := `hacker board

Usage:
  1337b04rd [--port <N>]  
  1337b04rd --help

Options:
  --help       Show this screen.
  --port N     Port number.`

		fmt.Println(msg)
		os.Exit(0)
	}
}
