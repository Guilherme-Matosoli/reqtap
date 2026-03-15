package proxy

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func (s *Server) HandleHTTPRequest(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("[PROXY] %s %s\n", r.Method, r.RequestURI)

	if r.URL.Scheme == "" || r.URL.Host == "" {
		http.Error(w, "Invalid request - missing scheme or host", http.StatusBadRequest)
		return
	}

	r.RequestURI = ""
	s.cleanProxyHeaders(r)

	resp, err := s.client.Do(r)
	if err != nil {
		fmt.Printf("[PROXY ERROR] %s %s - %v\n", r.Method, r.RequestURI, err)
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	s.cleanResponseHeaders(resp)

	for k, v := range resp.Header {
		w.Header()[k] = v
	}

	w.WriteHeader(resp.StatusCode)

	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("[PROXY] Error copying response: %v", err)
	}
}

func (s *Server) cleanProxyHeaders(r *http.Request) {
	r.Header.Del("Proxy-Connection")
	r.Header.Del("Proxy-Authenticate")
	r.Header.Del("Proxy-Authorization")
}

func (s *Server) cleanResponseHeaders(resp *http.Response) {
	resp.Header.Del("Connection")
	resp.Header.Del("Keep-Alive")
	resp.Header.Del("Proxy-Authenticate")
	resp.Header.Del("Proxy-Connection")
	resp.Header.Del("Transfer-Encoding")
}
