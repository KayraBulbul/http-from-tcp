package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		panic("resolving udp address")
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		panic("dialing udp")
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		string, err := reader.ReadString('\n')
		if err != nil {
			log.Print("Error reading input")
		}

		_, err = conn.Write([]byte(string))
		if err != nil {
			log.Print("Error writing to connection")
		}
	}
}
