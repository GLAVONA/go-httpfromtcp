package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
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

		if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/") {
			targetPath := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin")
			targetURL := "https://httpbin.org" + targetPath

			resp, err := http.Get(targetURL)
			if err != nil {
				w.WriteStatusLine(response.StatusCode500)
				h := headers.NewHeaders()
				h.Set("Content-Length", "0")
				h.Set("Connection", "close")
				w.WriteHeaders(h)
				return
			}
			defer resp.Body.Close()

			w.WriteStatusLine(response.StatusCode200)

			h := headers.NewHeaders()
			h.Set("Transfer-Encoding", "chunked")
			h.Set("Content-Type", resp.Header.Get("Content-Type"))
			h.Set("Connection", "close")
			h.Set("Trailer", "X-Content-SHA256, X-Content-Length")
			w.WriteHeaders(h)

			var fullBody []byte
			buf := make([]byte, 1024)
			for {
				n, err := resp.Body.Read(buf)
				if n > 0 {
					fullBody = append(fullBody, buf[:n]...)
					w.WriteChunkedBody(buf[:n])
				}
				if err == io.EOF {
					break
				}
				if err != nil {
					break
				}
			}

			// Calculate SHA256 hash and write trailers
			hash := sha256.Sum256(fullBody)
			trailers := headers.NewHeaders()
			trailers.Set("X-Content-SHA256", hex.EncodeToString(hash[:]))
			trailers.Set("X-Content-Length", strconv.Itoa(len(fullBody)))
			w.WriteTrailers(trailers)
			return
		}

		if req.RequestLine.RequestTarget == "/video" {
			file, err := os.ReadFile("assets/vim.mp4")
			if err != nil {
				w.WriteStatusLine(response.StatusCode500)
				h := headers.NewHeaders()
				h.Set("Content-Length", "0")
				h.Set("Connection", "close")
				w.WriteHeaders(h)
				return
			}
			w.WriteStatusLine(response.StatusCode200)
			h := headers.NewHeaders()
			h.Set("Content-Type", "video/mp4")
			h.Set("Content-Length", strconv.Itoa(len(file)))
			h.Set("Connection", "close")
			w.WriteHeaders(h)
			w.WriteBody(file)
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
