package request

import (
	"errors"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func newRequest() *Request {
	return &Request{}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()
	data, err := io.ReadAll(reader)

	if err != nil {
		return nil, err
	}

	rl, err := parseRequestLine(data)

	if err != nil {
		return nil, err
	}

	request.RequestLine = *rl

	return request, nil
}

func parseRequestLine(data []byte) (*RequestLine, error) {
	i := strings.Index(string(data), "\r\n")
	line := string(data[:i])
	components := strings.Split(line, " ")

	if len(components) < 3 {
		return nil, errors.New("Not enough req line components")
	}

	if !isAllUpper(components[0]) {
		return nil, errors.New("Method not all uppercase")
	}

	rl := RequestLine{}

	rl.Method = components[0]
	rl.RequestTarget = components[1]
	rl.HttpVersion = strings.TrimPrefix(components[2], "HTTP/")

	return &rl, nil
}

func isAllUpper(s string) bool {
	if len(s) == 0 {
		return false // Or true, depending on your use case for empty strings
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}
