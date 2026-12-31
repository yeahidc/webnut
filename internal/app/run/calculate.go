package run

import (
	"fmt"
	"strings"
)

func calculateKey(key string) string {
	if strings.Contains(key, ".") {
		content, err := LookupFile(key)
		if err != nil {
			fmt.Println(err)
		}
		return content
	} else {
		content, err := LookupKey(key)
		if err != nil {
			fmt.Println(err)
		}
		return content
	}
}
