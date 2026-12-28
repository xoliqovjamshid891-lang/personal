package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"personal/httpfromtcp/internal/request"
	"personal/httpfromtcp/internal/respons"
	"personal/httpfromtcp/internal/router"
	"personal/httpfromtcp/internal/server"
	"syscall"
)

func main() {
	var port uint16
	port = 8080
	r := router.NewRouter()
	r.Add("GET", "/videos", videolar)
	r.Add("GET", "/login", login)
	server, err := server.Serve(port, r.Handle)

	if err != nil {
		log.Fatalf("this  %d is busy", port)
	}
	defer server.Close()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT)
	s := <-sigChan
	fmt.Println("signal keldi:", s)

}
func videolar(w *respons.Writer, r *request.Request) {
	w.WriteText(respons.StatusOk, "salom")
}
func login(w *respons.Writer, r *request.Request) {
	w.WriteText(respons.StatusBadRequest, "video mavjud emas")
}
