package main

import (
	"fmt"
	"os"

	"github.com/DaniilEvdokimov/trace-quokka/internal/demo"
)

const usage = "Usage: tracequokka demo\n\n  demo  Replay an offline Go test session"

func main() {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "demo":
			if err := demo.Write(os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, "tracequokka:", err)
				os.Exit(1)
			}
			return
		case "-h", "--help":
			fmt.Println(usage)
			return
		}
	}
	fmt.Fprintln(os.Stderr, usage)
	os.Exit(2)
}
