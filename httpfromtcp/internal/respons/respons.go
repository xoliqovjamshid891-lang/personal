package respons

import (
	"fmt"
	"io"
	"personal/httpfromtcp/internal/headers"
	"personal/httpfromtcp/internal/request"
)

type HandlerError struct {
	StatusCode StatusCode
	Message    string
}
type Handler func(w *Writer, req request.Request) *HandlerError
type StatusCode int

const (
	StatusOk                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusNotFound            StatusCode = 404
	StatusInternalServerError StatusCode = 500
)

func GetDefaultHeader(contentLen int) *headers.Headers {
	h := headers.NewHeader()
	h.Set("Content-Length", fmt.Sprintf("%d", contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")
	return h
}

type Writer struct {
	write io.Writer
}

func (w *Writer) WriteStatusLine(statuscode StatusCode) error {
	startline := []byte{}
	switch statuscode {
	case StatusOk:
		startline = []byte("HTTP/1.1 200 OK\r\n")
	case StatusBadRequest:
		startline = []byte("HTTP/1.1 400 Bad Request\r\n")
	case StatusInternalServerError:
		startline = []byte("HTTP/1.1 500 Internal Server Error\r\n")
	case StatusNotFound:
		startline = []byte("HTTP/1.1 404 Not Found \r\n")
	default:
		return fmt.Errorf("unrecognized error code\r\n\r\n")
	}
	_, err := w.write.Write(startline)
	if err != nil {
		return err
	}
	return err
}
func (w *Writer) WriteText(status StatusCode, text string) {
	body := []byte(text)
	w.WriteStatusLine(status)
	w.WriteHeader(GetDefaultHeader(len(body)))
	w.WriteBody(body)
}
func NewWriter(writer io.Writer) *Writer {
	return &Writer{write: writer}
}
func (w *Writer) WriteHeader(h *headers.Headers) error {
	b := []byte{}
	var err error = nil
	h.Foreach(func(n, v string) {
		b = fmt.Append(b, fmt.Sprintf("%s:%s\r\n", n, v))
	})
	b = fmt.Append(b, "\r\n")
	_, err = w.write.Write(b)
	return err
}
func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.write.Write(p)
	return n, err
}
