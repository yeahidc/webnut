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
	err := ValidateFiles()
	if err != nil {
		log.Fatal(err)
	}
	ParseFiles()
	fmt.Println(LookupFile("test1.html"))
}
