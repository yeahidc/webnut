package run

import (
	"fmt"
	"log"
	"regexp"
)

var sourceDir = "source"
var outDir = "out"
var variablesFile = "variables.txt"
var variablesFolder = "variables"
var re = regexp.MustCompile(`@([^@]+)@`)

func Run() {
	err := validateFiles()
	if err != nil {
		log.Fatal(err)
	}
	parseFiles()
	fmt.Println(lookupFile("test1.html"))
}
