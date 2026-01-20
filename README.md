# HTTP From TCP

A minimal HTTP/1.1 server implementation built from raw TCP sockets in Go. This project demonstrates how HTTP works under the hood by implementing the protocol from scratch without using Go's `net/http` package for the server.

## Features

- **Raw TCP socket handling** - Direct control over network connections
- **HTTP/1.1 request parsing** - Parses request lines, headers, and body
- **Response writing** - Status lines, headers, and body composition
- **Chunked transfer encoding** - Stream responses in chunks
- **HTTP trailers** - Send metadata after the response body
- **Reverse proxy** - Proxy requests to httpbin.org with chunked responses
- **Static file serving** - Serve files like video/mp4

## Project Structure

```
.
├── cmd/
│   ├── httpserver/     # Main HTTP server
│   ├── tcplistener/    # Raw TCP listener for debugging
│   └── udpsender/      # UDP sender utility
└── internal/
    ├── headers/        # HTTP header parsing and manipulation
    ├── request/        # HTTP request parser
    ├── response/       # HTTP response writer
    └── server/         # TCP server with HTTP handler
```

## Usage

### Run the server

```bash
go run ./cmd/httpserver
```

The server starts on port `42069`.

### Example endpoints

| Endpoint | Description |
|----------|-------------|
| `/` | Returns a 200 OK HTML page |
| `/yourproblem` | Returns a 400 Bad Request |
| `/myproblem` | Returns a 500 Internal Server Error |
| `/httpbin/*` | Proxies requests to httpbin.org with chunked encoding and trailers |
| `/video` | Serves a video file (requires `assets/vim.mp4`) |

### Test with curl

```bash
# Basic request
curl -i http://localhost:42069/

# Proxy to httpbin
curl -i http://localhost:42069/httpbin/get

# View trailers (chunked response)
curl -i http://localhost:42069/httpbin/json
```

## How It Works

### Request Parsing

The server reads raw bytes from the TCP connection and parses them according to HTTP/1.1 spec:

1. Parse the request line (method, target, version)
2. Parse headers until empty line (`\r\n\r\n`)
3. Read body based on `Content-Length` header

### Response Writing

Responses are written in order using a state machine:

1. Status line (`HTTP/1.1 200 OK\r\n`)
2. Headers (`Content-Type: text/html\r\n`)
3. Empty line (`\r\n`)
4. Body

### Chunked Encoding

For proxied responses, the server uses chunked transfer encoding:

```
<chunk-size-in-hex>\r\n
<chunk-data>\r\n
...
0\r\n
<trailers>\r\n
\r\n
```

## License

MIT
