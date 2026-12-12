package main

import (
	"fmt"
	"io"
	"net"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	my_strings := make(chan string)

	go func() {
		buf := make([]byte, 8)
		curr_line := ""
		defer close(my_strings)

		for {
			n, err := f.Read(buf)
			if err == io.EOF {
				f.Close()
				break
			}

			parts := strings.Split(string(buf[:n]), "\n")
			if len(parts) == 1 {
				curr_line += parts[0]
			} else {
				for i, part := range parts {
					if i == len(parts)-1 {
						break
					}
					curr_line += part
				}
				my_strings <- curr_line
				curr_line = parts[len(parts)-1]
			}
		}

		if curr_line != "" {
			my_strings <- curr_line
		}
	}()

	return my_strings
}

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
		channel := getLinesChannel(conn)
		for string := range channel {
			fmt.Printf("%s\n", string)
		}
	}

	listener.Close()
	fmt.Println("Connection has been closed")
}
