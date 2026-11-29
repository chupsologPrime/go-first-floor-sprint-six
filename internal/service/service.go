package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertEncoding(str string) string {
	if len(str) == 0 {
		return ""
	}
	if strings.HasPrefix(str, ".") || strings.HasPrefix(str, "-") {
		return morse.ToText(str)
	}
	return morse.ToMorse(str)
}
