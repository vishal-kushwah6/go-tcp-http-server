package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

func main() {
	listener, err := net.Listen("tcp", ":8000")
	if err != nil {
		log.Fatal(err)
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
			continue
		}

		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)

	ip, port, _ := net.SplitHostPort(conn.RemoteAddr().String())
	local := conn.LocalAddr().String()
	fmt.Println("IP : ", ip)
	fmt.Println("PORT : ", port)
	fmt.Println("local : ", local)
	fmt.Println("Network : ", conn.RemoteAddr().Network())

	n, err := conn.Read(buf)
	if err != nil {
		fmt.Println("read error:", err)
		return
	}

	request := string(buf[:n])

	// Read only the first line
	firstline := strings.Split(request, "\r\n")[0]
	parts := strings.Split(firstline, " ")
	Method := parts[0]
	// Safety check
	if len(parts) >= 2 {
		fmt.Printf("Method : %s\n", parts[0])
		fmt.Printf("Path   : %s\n", parts[1])
	}

	lines := strings.Split(request, "\r\n")
	for _, line := range lines {
		if line == "" {
			break
		}
		fmt.Println("Headers :", line)

	}

	if Method == "POST" {
		var contentLength int
		headerEnd := 0
		for i, line := range lines {
			if strings.HasPrefix(line, "Content-Length:") {
				fmt.Sscanf(line, "Content-Length: %d", &contentLength)
			}
			if line == "" { // blank line = end of headers
				headerEnd = i + 1
				break
			}
		}

		// Any part of the body already in buf after headers?
		initialBody := []byte(strings.Join(lines[headerEnd:], "\r\n"))
		HandlePostReq(conn, contentLength, initialBody)
	}

	router(parts[1], conn)

}

func response(msg string, conn net.Conn) {

	response := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/plain\r\n" +
		"\r\n" + msg

	conn.Write([]byte(response))
}

type Jsonresponse struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
}

func router(pathget string, conn net.Conn) {
	// if path == pathget {
	// 	response(msg, conn)
	// 	return
	// }
	// return

	switch {
	case pathget == "/":
		response("welcome to home ", conn)
		return
	case pathget == "/hello":
		response("Hello from the server  ", conn)
		return
	case pathget == "/about":
		response("hola i m vishal kushwah ", conn)
		return
	case pathget == "/time":
		response(time.Now().Format("2006-01-02 15:04:05"), conn)
	case pathget == "/json":
		data := Jsonresponse{
			Message: "hello json ",
			Success: true,
		}
		msg, _ := json.Marshal(data)
		JsonResponse(string(msg), conn)

	default:
		response("not found ", conn)
	}
}

func JsonResponse(msg string, conn net.Conn) {

	response := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: application/json\r\n" +
		"\r\n" + msg

	conn.Write([]byte(response))
}
func HandlePostReq(conn net.Conn, contentLength int, initialBody []byte) {
	buf := make([]byte, contentLength)
	copy(buf, initialBody) // in case some of body was read with headers
	read := len(initialBody)

	for read < contentLength {
		n, err := conn.Read(buf[read:])
		if err != nil {
			fmt.Println("Error reading POST body:", err)
			return
		}
		read += n
	}

	fmt.Println("POST Body:", string(buf))
}
