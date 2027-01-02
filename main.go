package main

import (
	"fmt"
	"os"

	"github.com/yeahidc/webnut/internal/app/run"
	"github.com/yeahidc/webnut/internal/output"
)

func main() {
	if len(os.Args) <= 2 {
		output.Fatal(fmt.Errorf("argument needed"))
	}

	startArg := os.Args[1]

	switch startArg {
	case "run":
		run.Run()
	}
}
