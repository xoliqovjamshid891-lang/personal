package router

import (
	"fmt"
	"personal/httpfromtcp/internal/request"
	"personal/httpfromtcp/internal/respons"
	"personal/httpfromtcp/internal/server"
	"strings"
)

type Router struct {
	router map[string]server.Handler
}

func NewRouter() *Router {
	return &Router{
		router: make(map[string]server.Handler),
	}
}
func (r *Router) Add(methode, target string, h server.Handler) {
	key := fmt.Sprintf("%s %s", methode, target)
	r.router[key] = h
}

func (r *Router) Handle(w *respons.Writer, req *request.Request) {
	met := req.RequestLine.Method
	tar := req.RequestLine.RequestTarget

	path, _, _ := strings.Cut(tar, "?")
	key := fmt.Sprintf("%s %s", met, path)
	h, ok := r.router[key]
	if !ok {
		w.WriteStatusLine(respons.StatusNotFound)
		body := []byte("404 topilmadi\n")
		respons.GetDefaultHeader(len(body))
		w.WriteBody(body)
		return
	}
	h(w, req)
}
