# Go TCP/HTTP Server

A simple TCP server in Go that handles HTTP requests. Supports:

- GET and POST requests
- JSON responses
- Printing client IP and port
- Basic routing
- Multi-client TCP chat (if extended)

Built for learning networking concepts in Go and experimenting with TCP/HTTP handling.

## Usage

1. Clone the repo
2. Run: `go run main.go`
3. Use curl or a browser to test:
   - `GET /hello`
   - `POST /json -d '{"name":"arman"}'`
