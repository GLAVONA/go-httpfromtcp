package request

import (
	"errors"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
	state       parserState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type parserState string

const crlf = "\r\n"
const bufferSize = 1024

const (
	StateInit parserState = "init"
	StateDone parserState = "done"
)

func (r *Request) parse(data []byte) (int, error) {
	r.state = StateInit
	rl, n, err := parseRequestLine(data)

	if err != nil {
		return 0, err
	}

	if n == 0 {
		return 0, nil
	}

	r.RequestLine = *rl

	r.state = StateDone
	return n, nil
}

func newRequest() *Request {
	return &Request{}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	req := newRequest()
	data := make([]byte, bufferSize)
	bufLen := 0

	for req.state != StateDone {
		r, err := reader.Read(data[bufLen:])
		if err != nil {
			if errors.Is(io.EOF, err) {

				req.state = StateDone
			} else {
				return nil, err
			}
		}

		if r == 0 {
			continue
		}

		bufLen += r

		n, err := req.parse(data[:bufLen])

		if err != nil {
			return nil, err
		}

		if n == 0 {
			continue
		}

		copy(data, data[n:])

		bufLen -= n
	}

	return req, nil
}

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	i := strings.Index(string(data), crlf)

	if i == -1 {
		return nil, 0, nil
	}

	line := string(data[:i])
	components := strings.Split(line, " ")

	if len(components) != 3 {
		return nil, 0, errors.New("Wrong amount of req line components")
	}

	if !isAllUpper(components[0]) {
		return nil, 0, errors.New("Method not all uppercase")
	}

	rl := RequestLine{}

	rl.Method = components[0]
	rl.RequestTarget = components[1]
	rl.HttpVersion = strings.TrimPrefix(components[2], "HTTP/")

	return &rl, i, nil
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
