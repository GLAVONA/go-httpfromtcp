package main

import (
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/glavona/httpfromtcp/internal/headers"
	"github.com/glavona/httpfromtcp/internal/request"
	"github.com/glavona/httpfromtcp/internal/response"
	"github.com/glavona/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, func(w *response.Writer, req *request.Request) {
		if req.RequestLine.RequestTarget == "/yourproblem" {
			w.WriteStatusLine(response.StatusCode400)
			body := []byte(`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)
			h := headers.NewHeaders()
			h.Set("Content-Length", strconv.Itoa(len(body)))
			h.Set("Content-Type", "text/html")
			h.Set("Connection", "close")
			w.WriteHeaders(h)
			w.WriteBody(body)
			return
		}

		if req.RequestLine.RequestTarget == "/myproblem" {
			w.WriteStatusLine(response.StatusCode500)
			body := []byte(`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`)
			h := headers.NewHeaders()
			h.Set("Content-Length", strconv.Itoa(len(body)))
			h.Set("Content-Type", "text/html")
			h.Set("Connection", "close")
			w.WriteHeaders(h)
			w.WriteBody(body)
			return
		}

		w.WriteStatusLine(response.StatusCode200)
		body := []byte(`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`)
		h := headers.NewHeaders()
		h.Set("Content-Length", strconv.Itoa(len(body)))
		h.Set("Content-Type", "text/html")
		h.Set("Connection", "close")
		w.WriteHeaders(h)
		w.WriteBody(body)
	})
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
