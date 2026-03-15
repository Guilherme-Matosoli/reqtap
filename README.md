# ReqTap - Forward Proxy

A simple yet powerful HTTP/HTTPS forward proxy written in Go that logs all requests passing through it.

## Features

- ✅ HTTP request forwarding
- ✅ HTTPS tunneling via CONNECT method
- ✅ Real-time URL logging for all requests
- ✅ Proper header handling and cleanup
- ✅ Clean Go project architecture

## Project Structure

```
.
├── cmd/
│   └── proxy/
│       └── main.go              # Application entry point
├── internal/
│   └── proxy/
│       ├── server.go            # Proxy server implementation
│       ├── handler.go           # HTTP request handler
│       └── tunnel.go            # HTTPS CONNECT tunnel handler
├── pkg/
│   └── config/
│       └── config.go            # Configuration management
├── go.mod                        # Go module definition
└── README.md                     # This file
```

## Build

```bash
go build -o proxy ./cmd/proxy
```

## Usage

Start the proxy server:

```bash
./proxy
```

The proxy will start listening on `0.0.0.0:8080`.

### Configure Your Device

#### macOS/Linux:
```bash
export http_proxy=http://localhost:8080
export https_proxy=http://localhost:8080
```

#### Or via WiFi Proxy Settings:
1. Go to WiFi settings
2. Advanced/Proxy settings
3. Set proxy server to your machine's IP: `<your-local-ip>:8080`

### Example Output

```
========================================
Forward Proxy Started ✓
========================================
Listening on: 0.0.0.0:8080

Supports:
  ✓ HTTP requests
  ✓ HTTPS/TLS tunneling (CONNECT)

Configure proxy on your device:
  Server: <your-local-ip>
  Port: 8080
========================================
[PROXY] GET http://example.com/
[PROXY] CONNECT fast.com:443
[PROXY] GET https://google.com/search?q=golang
```

## How It Works

1. **HTTP Requests**: Directly forwarded to the target server and response is relayed back
2. **HTTPS Requests**: Uses CONNECT method to establish a bidirectional tunnel between client and server
3. **Logging**: All requests are logged with their method and target URL

## Requirements

- Go 1.21 or later

## License

MIT
