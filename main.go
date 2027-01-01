package main

import (
	"github.com/yeahidc/webnut/internal/app/run"
	"github.com/yeahidc/webnut/internal/output"

	"fmt"
)

func main() {
	fmt.Println("Hello, World!")

	run.Run()
	errortest := fmt.Errorf("this is a test error son")
	output.Error(errortest)
	output.Fatal(errortest)
}
