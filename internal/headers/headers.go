package headers

import (
	"fmt"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	h := make(Headers)
	return h
}

const validSpecialChars = "!#$%&'*+-.^_`|~"
const crlf = "\r\n"

func (h Headers) Set(key, newVal string) {
	trimmedKey := strings.TrimSpace(key)
	val, ok := h[trimmedKey]
	if ok {
		newVal = strings.Join([]string{val, newVal}, ", ")
	}

	h[trimmedKey] = newVal
}

func (h Headers) Get(key string) string {
	return h[strings.ToLower((key))]
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	strData := string(data)
	n = strings.Index(strData, crlf)

	if n == 0 {
		return len(crlf), true, nil
	}

	if n == -1 {
		return 0, false, nil
	}

	strData = strData[:n]
	before, after, ok := strings.Cut(strData, ":")

	if !ok {
		return 0, false, fmt.Errorf(`Invalid header: %v`, strData)
	}

	hKey := strings.ToLower(before)
	hVal := after

	if strings.HasSuffix(hKey, " ") {
		return 0, false, fmt.Errorf(`No space allowed after header key: %v`, strData)
	}
	trimmedKey := strings.TrimSpace(hKey)
	if !isValidKey(hKey) {
		return 0, false, fmt.Errorf("Invalid key: %v", before)
	}

	trimmedVal := strings.TrimSpace(hVal)

	val, ok := h[trimmedKey]
	if ok {
		trimmedVal = strings.Join([]string{val, trimmedVal}, ", ")
	}

	h[trimmedKey] = trimmedVal

	return n + len(crlf), false, nil
}

func isValidKey(key string) bool {
	if len(key) == 0 {
		return false
	}

	for _, r := range key {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			continue
		}
		if r >= '0' && r <= '9' {
			continue
		}
		if strings.ContainsRune(validSpecialChars, r) {
			continue
		}
		return false
	}
	return true
}
