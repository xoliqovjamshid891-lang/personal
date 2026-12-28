package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"personal/httpfromtcp/internal/headers"
	"strconv"
)

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
	Body          string
}
type parserState string

const (
	stateInit   parserState = "init"
	stateHeader parserState = "header"
	sttateBody  parserState = "body"
	stateDone   parserState = "done"
	stateError  parserState = "error"
)

func (r *RequestLine) ValidHttp() bool {
	return r.HttpVersion == "HTTP/1.1"
}

type Request struct {
	RequestLine RequestLine
	Header      headers.Headers
	state       parserState
	Body        string
}

func newRequest() *Request {
	return &Request{
		state:  stateInit,
		Header: *headers.NewHeader(),
		Body:   "",
	}
}
func getint(header *headers.Headers, name string, defaultvalue int) (int, error) {
	value, exists := header.Get(name)
	if !exists {
		return defaultvalue, nil
	}
	v, err := strconv.Atoi(value)
	if err != nil {
		return defaultvalue, err
	}
	if v < 0 {
		return 0, ERROR_INVALIT_CONTENT_LENGHT
	}
	return v, nil
}
func (r *Request) parse(data []byte) (int, error) {
	read := 0
outer:
	for {
		currentData := data[read:]
		slog.Info("request#parse", "currentData:", string(currentData))
		switch r.state {
		case stateError:
			return 0, ERROR_REQUEST_IN_ERROR_STATE
		case stateInit:
			rl, n, err := parseRequestLine(currentData)
			slog.Info("Request#parse", "date", string(currentData))
			if err != nil {
				r.state = stateError
				return 0, err
			}
			if n == 0 {
				break outer
			}
			r.RequestLine = *rl
			read += n
			r.state = stateHeader
		case stateHeader:
			n, done, err := r.Header.Parse(currentData)
			slog.Info("header#parse", "data", string(currentData))
			if err != nil {
				r.state = stateError
				return 0, err
			}
			if n == 0 {
				break outer
			}
			read += n
			if done {
				r.state = sttateBody

			}
		case sttateBody:
			v, err := getint(&r.Header, "content-length", 0)
			if err != nil {
				r.state = stateError
				return 0, err
			}
			if v == 0 {
				r.state = stateDone
				break
			}
			if len(currentData) == 0 {
				break outer
			}
			remainig := min(v-len(r.Body), len(currentData))
			r.Body += string(currentData[:remainig])
			read += remainig
			if len(r.Body) == v {
				r.state = stateDone
			}
			slog.Info("parse#body", "remainig", remainig, "body", r.Body, "read", read)
		case stateDone:
			return read, nil
		}
	}
	return read, nil
}
func (r *Request) done() bool {
	return r.state == stateDone || r.state == stateError
}
func (r *Request) error() bool {
	return r.state == stateError
}

var ERROR_MALFORMED_REQUEST_LINE = fmt.Errorf("malformed request-line")
var ERROR_UNSAPPORTED_HTTP_VERSION = fmt.Errorf("Unsapported http version")
var ERROR_REQUEST_IN_ERROR_STATE = fmt.Errorf("request in error state")
var ERROR_INVALIT_CONTENT_LENGHT = fmt.Errorf("invalit content lenght ")
var ERROR_INCOMPLETE_BODY = fmt.Errorf("incomplete body")
var SEPARATOR = []byte("\r\n")

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	idx := bytes.Index(b, SEPARATOR)
	if idx == -1 {
		return nil, 0, nil
	}
	startline := b[:idx]

	parts := bytes.Split(startline, []byte(" "))

	if len(parts) != 3 {
		return nil, 0, ERROR_MALFORMED_REQUEST_LINE
	}
	rn := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(parts[2]),
	}
	if !rn.ValidHttp() {
		return nil, 0, ERROR_UNSAPPORTED_HTTP_VERSION
	}
	readN := len(b[:idx+2])
	return rn, readN, nil

}
func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()

	buf := make([]byte, 1024)
	buflen := 0
	for !request.done() {
		if buflen == len(buf) {
			bigbuf := make([]byte, len(buf)*2)
			copy(bigbuf, buf)
			buf = bigbuf
		}
		n, Readerr := reader.Read(buf[buflen:])

		buflen += n
		readN, err := request.parse(buf[:buflen])
		if err != nil {
			return nil, err
		}
		copy(buf, buf[readN:buflen])
		buflen -= readN
		if !request.done() {
			if errors.Is(Readerr, io.EOF) {
				return nil, ERROR_INCOMPLETE_BODY
			}
		}
		if Readerr != nil {

			if errors.Is(Readerr, io.EOF) {
				return request, nil
			} else {
				return nil, Readerr
			}
		}
	}
	return request, nil
}
