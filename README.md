# ReqTap - Forward Proxy

A powerful HTTP/HTTPS forward proxy written in Go that logs all requests passing through it. Supports self-signed TLS certificates for secure proxy connections.

## Features

- ✅ HTTP request forwarding
- ✅ HTTPS tunneling via CONNECT method
- ✅ Self-signed HTTPS proxy server
- ✅ Real-time URL logging for all requests
- ✅ Proper header handling and cleanup
- ✅ Clean Go project architecture

## Project Structure

```
.
├── cmd/
│   └── proxy/
│       └── main.go                 # Application entry point
├── internal/
│   └── proxy/
│       ├── server.go              # Proxy server implementation
│       ├── handler.go             # HTTP request handler
│       └── tunnel.go              # HTTPS CONNECT tunnel handler
├── pkg/
│   ├── config/
│   │   └── config.go              # Configuration management
│   └── certs/
│       └── generator.go           # TLS certificate generation
├── certs/                         # Generated certificates
│   ├── proxy.crt
│   └── proxy.key
├── go.mod                         # Go module definition
└── README.md                      # This file
```

## Build

```bash
go build -o proxy ./cmd/proxy
```

## Usage

### Basic HTTP Proxy

```bash
./proxy
```

Listens on `0.0.0.0:8080`

### With HTTPS Support

```bash
./proxy -https
```

Listens on:
- `0.0.0.0:8080` (HTTP)
- `0.0.0.0:8443` (HTTPS with self-signed certificate)

The proxy automatically generates a self-signed certificate at `certs/proxy.crt` and `certs/proxy.key`.

### With HTTPS Interception (MITM)

```bash
./proxy -https -mitm
```

Enables HTTPS interception for detailed request logging (requires installing the proxy's CA certificate on client devices).

## Configure Your Device

### macOS/Linux Environment Variables:

```bash
export http_proxy=http://localhost:8080
export https_proxy=http://localhost:8080
```

### Via WiFi Proxy Settings:

1. Go to WiFi settings
2. Advanced/Proxy settings
3. Set proxy server to your machine's IP: `<your-local-ip>:8080`

For HTTPS proxy:
- Server: `<your-local-ip>`
- Port: `8443`

## Example Output

```
========================================
Forward Proxy Started ✓
========================================
HTTP listening on: 0.0.0.0:8080
HTTPS listening on: 0.0.0.0:8443

Supports:
  ✓ HTTP requests
  ✓ HTTPS/TLS tunneling (CONNECT)
  ✓ HTTPS proxy server

Configure proxy on your device:
  Server: <your-local-ip>
  Port: 8080
  Or HTTPS: <your-local-ip>:8443
========================================
[PROXY] GET http://example.com/
[PROXY] CONNECT fast.com:443
[PROXY] GET https://google.com/search?q=golang
```

## How It Works

1. **HTTP Requests**: Directly forwarded to the target server and response is relayed back
2. **HTTPS Requests (Tunnel)**: Uses CONNECT method to establish a bidirectional tunnel between client and server (no decryption)
3. **HTTPS Proxy**: Clients can connect to the proxy via HTTPS using the self-signed certificate
4. **HTTPS Interception** (MITM): Decrypts HTTPS traffic for detailed logging (requires CA certificate installation)
5. **Logging**: All requests are logged with their method and target URL

## Certificate Details

The self-signed certificate generated has:
- Organization: ReqTap Proxy
- Common Name: localhost
- Validity: 10 years
- Subject Alternative Names: localhost, *.local

**Note**: Browsers will show a security warning for the self-signed certificate. This is expected and safe since it's your own proxy.

## Requirements

- Go 1.21 or later

## License

MIT
