package run

import (
	"strings"

	"github.com/yeahidc/webnut/internal/output"
)

func calculateKey(key string) string {
	if strings.Contains(key, ".") {
		content, err := lookupFile(key)
		if err != nil {
			output.Error(err)
		}
		return content
	} else {
		content, err := lookupKey(key)
		if err != nil {
			output.Error(err)
		}
		return content
	}
}
