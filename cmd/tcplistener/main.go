package main

import (
	"fmt"
	"net"

	"httpfromtcp/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		panic("error listening")
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			break
		}
		fmt.Println("Connection has been accepted")

		request, err := request.RequestFromReader(conn)
		if err != nil {
			panic("error getting request from reader")
		}
		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", request.RequestLine.Method)
		fmt.Printf("- Target: %s\n", request.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", request.RequestLine.HttpVersion)
	}

	listener.Close()
	fmt.Println("Connection has been closed")
}
