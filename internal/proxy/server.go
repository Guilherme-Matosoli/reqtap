package proxy

import (
	"fmt"
	"net/http"
)

type Server struct {
	addr   string
	server *http.Server
	client *http.Client
}

func NewServer(addr string) *Server {
	s := &Server{
		addr: addr,
		client: &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}

	// Create HTTP server with custom handler
	s.server = &http.Server{
		Addr:    addr,
		Handler: http.HandlerFunc(s.routeRequest),
	}

	return s
}

func (s *Server) routeRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		s.HandleHTTPSTunnel(w, r)
	} else {
		s.HandleHTTPRequest(w, r)
	}
}

func (s *Server) Start() error {
	s.printBanner()
	return s.server.ListenAndServe()
}

func (s *Server) printBanner() {
	fmt.Println("========================================")
	fmt.Println("Forward Proxy Started ✓")
	fmt.Println("========================================")
	fmt.Println("Listening on: " + s.addr)
	fmt.Println("")
	fmt.Println("Supports:")
	fmt.Println("  ✓ HTTP requests")
	fmt.Println("  ✓ HTTPS/TLS tunneling (CONNECT)")
	fmt.Println("")
	fmt.Println("Configure proxy on your device:")
	fmt.Println("  Server: <your-local-ip>")
	fmt.Println("  Port: 8080")
	fmt.Println("========================================")
}
