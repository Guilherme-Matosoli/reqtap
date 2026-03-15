package proxy

import (
	"fmt"
	"io"
	"net"
	"net/http"
)

func (s *Server) HandleHTTPSTunnel(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("[PROXY] CONNECT %s\n", r.Host)

	conn, err := net.Dial("tcp", r.Host)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cannot connect to %s: %v", r.Host, err), http.StatusBadGateway)
		fmt.Printf("[PROXY ERROR] CONNECT %s - %v\n", r.Host, err)
		return
	}
	defer conn.Close()

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer clientConn.Close()

	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	go io.Copy(conn, clientConn)
	io.Copy(clientConn, conn)
}
