package utils

import (
	"os"
	"strings"
)

func SanitizeName(name string) string {
	name = strings.ReplaceAll(name, string(os.PathSeparator), "_")
	name = strings.TrimSpace(name)
	if name == "" {
		return "file"
	}
	if len(name) > 150 {
		return name[:150]
	}
	return name
}
