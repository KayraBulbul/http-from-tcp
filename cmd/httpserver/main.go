package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"httpfromtcp/internal/headers"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(handler, port)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}

func handler(w *response.Writer, req *request.Request) {
	var statusCode response.StatusCode
	var headers headers.Headers
	var body []byte
	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		statusCode = response.StatusCode400
		body = []byte(
			"<html>" +
				"<head>" +
				"<title>400 Bad Request</title>" +
				"</head>" +
				"<body>" +
				"<h1>Bad Request</h1>" +
				"<p>Your request honestly kinda sucked.</p>" +
				"</body>" +
				"</html>",
		)
		headers = response.GetDefaultHeaders(len(body))

	case "/myproblem":
		statusCode = response.StatusCode500
		body = []byte(
			"<html>" +
				"<head>" +
				"<title>500 Internal Server Error</title>" +
				"</head>" +
				"<body>" +
				"<h1>Internal Server Error</h1>" +
				"<p>Okay, you know what? This one is on me.</p>" +
				"</body>" +
				"</html>",
		)
		headers = response.GetDefaultHeaders(len(body))

	default:
		statusCode = response.StatusCode200
		body = []byte(
			"<html>" +
				"<head>" +
				"<title>200 OK</title>" +
				"</head>" +
				"<body>" +
				"<h1>Success!</h1>" +
				"<p>Your request was an absolute banger.</p>" +
				"</body>" +
				"</html>",
		)
		headers = response.GetDefaultHeaders(len(body))
	}
	err := w.WriteStatusLine(statusCode)
	if err != nil {
		log.Printf("writing status line: error: %v", err)
		return
	}
	err = headers.Set("content-type", "text/html")
	if err != nil {
		log.Printf("setting header: error: %v", err)
		return
	}
	err = w.WriteHeaders(headers)
	if err != nil {
		log.Printf("writing headers: error: %v", err)
		return
	}
	_, err = w.WriteBody(body)
	if err != nil {
		log.Printf("writing body: error: %v", err)
		return
	}
}
