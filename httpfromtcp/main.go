package main

import (
	"fmt"
	"log"
	"net"
	"personal/httpfromtcp/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("error %s", err)
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("error:%s\n", err)
		}
		defer conn.Close()
		rl, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatalf("error: %s\n", err)
		}
		fmt.Printf("-Method: %s\n", rl.RequestLine.Method)
		fmt.Printf("-Target: %s\n", rl.RequestLine.RequestTarget)
		fmt.Printf("-Version: %s\n", rl.RequestLine.HttpVersion)
		fmt.Printf("-Body: %s\n", rl.Body)
		rl.Header.Foreach(func(n, v string) {
			fmt.Printf("-%s: %s", n, v)
		})
	}

}
