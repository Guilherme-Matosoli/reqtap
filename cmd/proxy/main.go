package main

import (
	"flag"
	"log"
	"proxy/internal/proxy"
	"proxy/pkg/certs"
	"proxy/pkg/config"
)

func main() {
	enableHTTPS := flag.Bool("https", false, "Enable HTTPS proxy server (generates self-signed certificate)")
	enableMITM := flag.Bool("mitm", false, "Enable HTTPS interception (Man-in-the-Middle)")

	flag.Parse()
	cfg := config.NewConfig()

	cfg.EnableHTTPS = *enableHTTPS
	cfg.EnableMITM = *enableMITM

	if cfg.EnableHTTPS {
		log.Printf("Generating self-signed certificate at %s...\n", cfg.CertPath)
		if err := certs.GenerateSelfSignedCert(cfg.CertPath, cfg.KeyPath); err != nil {
			log.Fatalf("Failed to generate certificate: %v", err)
		}
		log.Println("✓ Certificate ready")
	}

	server := proxy.NewServer(
		cfg.Address(),
		cfg.TLSAddress(),
		cfg.CertPath,
		cfg.KeyPath,
		cfg.EnableHTTPS,
		cfg.EnableMITM,
	)

	if err := server.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
