package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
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
	if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/") {
		proxyHandler(w, req)
		return
	}
	if req.RequestLine.RequestTarget == "/video" {
		videoHandler(w)
		return
	}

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

func proxyHandler(w *response.Writer, req *request.Request) {
	buf := make([]byte, 1024)
	headers := response.GetDefaultHeaders(0)
	err := headers.Remove("content-length")
	if err != nil {
		_ = w.WriteStatusLine(response.StatusCode500)
		_ = w.WriteHeaders(headers)
		_, _ = w.WriteBody([]byte("Internal Server Error"))
		log.Printf("error: %v", err)
		return
	}
	err = headers.Add("transfer-encoding", "chunked")
	if err != nil {
		_ = w.WriteStatusLine(response.StatusCode500)
		_ = w.WriteHeaders(headers)
		_, _ = w.WriteBody([]byte("Internal Server Error"))
		log.Printf("error: %v", err)
		return
	}

	if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/range/") {
		_ = headers.Add("trailer", "X-Content-SHA256, X-Content-Length")
	}

	url := fmt.Sprintf("https://httpbingo.org/%s", strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/"))
	resp, err := http.Get(url)
	if err != nil {
		_ = w.WriteStatusLine(response.StatusCode500)
		_ = w.WriteHeaders(headers)
		_, _ = w.WriteBody([]byte("Error getting response"))
		return
	}
	defer resp.Body.Close()

	_ = w.WriteStatusLine(response.StatusCode200)
	_ = w.WriteHeaders(headers)

	var bodyData []byte
	for {
		n, err := resp.Body.Read(buf)
		fmt.Printf("%d\n", n)

		if n > 0 {
			_, err := w.WriteChunkedBody(buf[:n])
			if err != nil {
				log.Printf("error: %v", err)
			}
			bodyData = append(bodyData, buf[:n]...)
		}

		if err != nil {
			if err == io.EOF {
				break
			}
			_ = w.WriteStatusLine(response.StatusCode500)
			_ = w.WriteHeaders(headers)
			_, _ = w.WriteBody([]byte("Internal Server Error"))
			log.Printf("error: %v", err)
			return
		}
	}

	_, err = w.WriteChunkedBodyDone()
	if err != nil {
		log.Printf("error: %v", err)
	}
	hash := sha256.Sum256(bodyData)

	headers.Clear()
	_ = headers.Add("x-content-sha256", fmt.Sprintf("%x", hash))
	_ = headers.Add("x-content-length", strconv.Itoa(len(bodyData)))
	_ = w.WriteTrailers(headers)
}

func videoHandler(w *response.Writer) {
	video, err := os.ReadFile("assets/vim.mp4")
	if err != nil {
		message := "Internal Server Error"
		_ = w.WriteStatusLine(response.StatusCode500)
		_ = w.WriteHeaders(response.GetDefaultHeaders(len(message)))
		_, _ = w.WriteBody([]byte(message))
		log.Printf("reading video: error: %v", err)
		return
	}

	headers := response.GetDefaultHeaders(len(video))
	err = headers.Set("content-type", "video/mp4")
	if err != nil {
		log.Printf("setting header: error: %v", err)
		return
	}

	err = w.WriteStatusLine(response.StatusCode200)
	if err != nil {
		log.Printf("writing status line: error: %v", err)
		return
	}
	err = w.WriteHeaders(headers)
	if err != nil {
		log.Printf("writing headers: error: %v", err)
		return
	}
	_, err = w.WriteBody(video)
	if err != nil {
		log.Printf("writing body: error: %v", err)
		return
	}
}
