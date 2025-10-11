package main

import (
	"errors"
	"fmt"
	"unicode"
)

// Unpack returns a new string produced by decoding a simple run-length format.
func Unpack(s string) (string, error) {
	runes := []rune(s)
	result := make([]rune, 0, len(runes))
	var last rune
	haveLast := false
	escaped := false
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if escaped {
			result = append(result, r)
			last = r
			escaped = false
			haveLast = true
		} else if r == '\\' {
			escaped = true
		} else if unicode.IsDigit(r) {
			if !haveLast {
				return "", errors.New("digit without symbol")
			}
			count := int(r - '0')
			for i+1 < len(runes) && unicode.IsDigit(runes[i+1]) {
				i++
				count = count*10 + int(runes[i]-'0')
			}
			for k := 1; k <= count; k++ {
				result = append(result, last)
			}
		} else {
			last = r
			result = append(result, last)
			haveLast = true
		}
	}
	if escaped {
		return "", errors.New("escaped char at the end of input")
	}
	return string(result), nil

}

func main() {
	var s string
	fmt.Scan(&s)
	fmt.Println(Unpack(s))

}
