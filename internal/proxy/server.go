package proxy

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"proxy/pkg/certs"
	"sync"
)

type Server struct {
	addr       string
	tlsAddr    string
	certPath   string
	keyPath    string
	server     *http.Server
	tlsServer  *http.Server
	client     *http.Client
	tlsCert    tls.Certificate
	enableTLS  bool
	enableMITM bool
	mu         sync.Mutex
}

func NewServer(addr, tlsAddr, certPath, keyPath string, enableTLS, enableMITM bool) *Server {
	s := &Server{
		addr:       addr,
		tlsAddr:    tlsAddr,
		certPath:   certPath,
		keyPath:    keyPath,
		enableTLS:  enableTLS,
		enableMITM: enableMITM,
		client: &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}

	if enableMITM {
		cert, err := certs.LoadCertificate(certPath, keyPath)
		if err != nil {
			log.Fatalf("Failed to load certificate for MITM: %v", err)
		}
		s.tlsCert = cert
	}

	s.server = &http.Server{
		Addr:    addr,
		Handler: http.HandlerFunc(s.routeRequest),
	}

	if enableTLS {
		s.tlsServer = &http.Server{
			Addr:    tlsAddr,
			Handler: http.HandlerFunc(s.routeRequest),
		}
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

	if s.enableTLS && s.tlsServer != nil {
		go func() {
			fmt.Printf("HTTPS server starting on %s\n", s.tlsAddr)
			if err := s.tlsServer.ListenAndServeTLS(s.certPath, s.keyPath); err != nil {
				fmt.Printf("HTTPS server error: %v\n", err)
			}
		}()
	}

	return s.server.ListenAndServe()
}

func (s *Server) printBanner() {
	fmt.Println("========================================")
	fmt.Println("Forward Proxy Started ✓")
	fmt.Println("========================================")
	fmt.Printf("HTTP listening on: %s\n", s.addr)

	if s.enableTLS {
		fmt.Printf("HTTPS listening on: %s\n", s.tlsAddr)
	}

	if s.enableMITM {
		fmt.Println("⚠ MITM MODE: Intercepting HTTPS traffic")
	}

	fmt.Println("")
	fmt.Println("Supports:")
	fmt.Println("  ✓ HTTP requests")
	fmt.Println("  ✓ HTTPS/TLS tunneling (CONNECT)")

	if s.enableTLS {
		fmt.Println("  ✓ HTTPS proxy server")
	}

	if s.enableMITM {
		fmt.Println("  ✓ HTTPS interception (MITM) - logs GET/POST requests")
	}

	fmt.Println("")
	fmt.Println("Configure proxy on your device:")
	fmt.Printf("  Server: <your-local-ip>\n")
	fmt.Printf("  Port: 8080\n")

	if s.enableTLS {
		fmt.Printf("  Or HTTPS: <your-local-ip>:8443\n")
	}

	if s.enableMITM {
		fmt.Println("")
		fmt.Println("⚠ IMPORTANT (MITM mode):")
		fmt.Println("  Install the proxy's CA certificate on your device:")
		fmt.Printf("  Certificate: %s\n", s.certPath)
	}

	fmt.Println("========================================")
}
