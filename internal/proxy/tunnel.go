package proxy

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
)

func (s *Server) HandleHTTPSTunnel(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("[PROXY] CONNECT %s\n", r.Host)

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

	if s.enableMITM {
		s.handleMITMTunnel(clientConn, r.Host)
	} else {
		s.handlePlainTunnel(clientConn, r.Host)
	}
}

func (s *Server) handlePlainTunnel(clientConn net.Conn, host string) {
	defer clientConn.Close()

	targetConn, err := net.Dial("tcp", host)
	if err != nil {
		fmt.Printf("[PROXY ERROR] Cannot connect to %s: %v\n", host, err)
		clientConn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}
	defer targetConn.Close()

	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	go io.Copy(targetConn, clientConn)
	io.Copy(clientConn, targetConn)
}

func (s *Server) handleMITMTunnel(clientConn net.Conn, host string) {
	defer clientConn.Close()

	if _, err := clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
		fmt.Printf("[PROXY ERROR] Failed to send 200: %v\n", err)
		return
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{s.tlsCert},
	}
	clientTLS := tls.Server(clientConn, tlsConfig)
	defer clientTLS.Close()

	targetConn, err := net.Dial("tcp", host)
	if err != nil {
		fmt.Printf("[PROXY ERROR] Cannot connect to %s: %v\n", host, err)
		return
	}
	defer targetConn.Close()

	targetTLS := tls.Client(targetConn, &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         strings.Split(host, ":")[0],
	})
	defer targetTLS.Close()

	loggingClientTLS := &loggingConn{
		Conn: clientTLS,
		name: "client",
	}

	go io.Copy(targetTLS, loggingClientTLS)
	io.Copy(loggingClientTLS, targetTLS)
}

type loggingConn struct {
	net.Conn
	name   string
	buffer []byte
}

func (lc *loggingConn) Read(b []byte) (int, error) {
	n, err := lc.Conn.Read(b)
	if n > 0 {
		lc.buffer = append(lc.buffer, b[:n]...)

		lc.logHTTPRequests()
	}
	return n, err
}

func (lc *loggingConn) logHTTPRequests() {

	data := string(lc.buffer)

	lines := strings.Split(data, "\r\n")
	for _, line := range lines {
		if isHTTPRequestLine(line) {
			fmt.Printf("[PROXY] %s\n", line)

		}
	}

	if len(lc.buffer) > 65536 {
		lc.buffer = lc.buffer[len(lc.buffer)-1024:]
	}
}

func isHTTPRequestLine(line string) bool {
	line = strings.TrimSpace(line)
	parts := strings.Fields(line)
	if len(parts) < 2 {
		return false
	}

	methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS", "TRACE"}
	for _, m := range methods {
		if parts[0] == m {
			return true
		}
	}
	return false
}
