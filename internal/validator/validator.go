package validator

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Errors map[string]string

type Validator interface {
	Validate(context.Context) Errors
}

func (e *Errors) Add(field, message string) {
	if *e == nil {
		*e = make(Errors)
	}

	if _, exists := (*e)[field]; !exists {
		(*e)[field] = message
	}
}

func (e *Errors) Check(ok bool, field, message string) {
	if !ok {
		e.Add(field, message)
	}
}

func (e *Errors) HasErrors() bool {
	return len(*e) > 0
}

// auxiliares
var EmailRX = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+\\/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
var OnlyNumbersRX = regexp.MustCompile(`^\d+$`)

func NotBlank(value string) bool {
	return strings.TrimSpace(value) != ""
}

func MaxChars(value string, n int) bool {
	return utf8.RuneCountInString(value) <= n
}

func MinChars(value string, n int) bool {
	return utf8.RuneCountInString(value) >= n
}

func GreaterThanZero[T ~int | ~float64](value T) bool {
	return value > 0
}

func MinAge(value int) bool {
	return value >= 18
}

func Matches(value string, rx *regexp.Regexp) bool {
	return rx.MatchString(value)
}
