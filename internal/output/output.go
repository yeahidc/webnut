package output

import (
	"fmt"
	"os"
)

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	yellow = "\033[0;33m"
	red    = "\033[0;31m"
)

func Error(err error) {
	fmt.Printf("%s%sError: %s%s\n", yellow, bold, err, reset)
}

func Fatal(err error) {
	fmt.Printf("%s%s-- FATAL ERROR -- \n%s", red, bold, reset)
	fmt.Printf("%s%s%s\n", red, err, reset)
	os.Exit(1)
}
