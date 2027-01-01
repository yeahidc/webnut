package run

import (
	"fmt"
	"strings"
)

func calculateKey(key string) string {
	if strings.Contains(key, ".") {
		content, err := lookupFile(key)
		if err != nil {
			fmt.Println(err)
		}
		return content
	} else {
		content, err := lookupKey(key)
		if err != nil {
			fmt.Println(err)
		}
		return content
	}
}
