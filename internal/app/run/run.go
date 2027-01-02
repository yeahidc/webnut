package run

import (
	"fmt"
	"regexp"

	"github.com/yeahidc/webnut/internal/output"
)

var sourceDir = "source"
var outDir = "out"
var variablesFile = "variables.txt"
var variablesFolder = "variables"
var re = regexp.MustCompile(`@([^@]+)@`)

func Run() {
	err := validateFiles()
	if err != nil {
		output.Fatal(err)
	}
	err = parseFiles()
	if err != nil {
		output.Error(err)
	}
	fmt.Println(lookupFile("test1.html"))
}
