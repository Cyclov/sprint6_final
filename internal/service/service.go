package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(str string) bool {

	trimmedStr := strings.Trim(str, "-. ")
	return trimmedStr == ""

}

func ConvertStr(str string) string {

	var morseString string

	if isMorse(str) {
		morseString = morse.DefaultConverter.ToText(str)
		return morseString
	}
	morseString = morse.DefaultConverter.ToMorse(str)

	return morseString

}
