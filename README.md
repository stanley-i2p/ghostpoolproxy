## GhostPoolProxy

An anonymizing I2P HTTP proxy that uses a pre-generated key pool for instant session creation and per-site identity sharding.

## Current Limitations

**GhostPoolProxy** is strictly a Layer 7 HTTP proxy. Because it utilizes Go's standard HTTP transport for header manipulation and session management, the following features are not currently supported:

*   WebSockets (WS/WSS)
*   TCP Tunneling for non-HTTP protocols (IRC, SSH, etc.)
*   HTTP CONNECT tunneling

Connections attempting to use these protocols may fail or return a "malformed HTTP" error if the server sends non-HTTP data.

## Features

**GhostPoolProxy** is designed for high-performance anonymity. By leveraging the I2P SAM bridge and a custom pooling engine, it provides several unique advantages over standard proxies:

*   **Instant Connection (Key Pooling)**: Skips the 2–10 second delay of generating I2P destinations. The proxy maintains a background "warm pool" of pre-generated keys, allowing sessions to start immediately.
*   **Identity Sharding (Per-Site Sessions)**: Automatically creates a unique I2P Destination for every unique `.i2p` host. This prevents eepsites from correlating your activity across different domains.
*   **Advanced Header Scrubbing**: Surgically removes deanonymizing and tracking headers, including:
    *   `X-Forwarded-For`, `X-Real-IP`, and `Via` (to prevent IP leaks).
    *   `From`, `Proxy-Authorization`, and `Proxy-Connection`.
*   **Standardized Fingerprinting**: Overwrites the `User-Agent` to the I2P standard **`MYOB/6.66 (AN/ON)`** to unify your browser identity with the rest of the network.
*   **Identity Injection**: Injects your anonymous session information (`X-I2P-DestB32` and `X-I2P-DestHash`) into requests, allowing I2P-aware web applications to recognize your unique (but anonymous) identity.
*   **Bandwidth Efficiency**: Automatically requests and handles `x-i2p-gzip` compression to reduce latency and data usage across the garlic-routed network.
*   **Automatic Lifecycle Management**: Uses a library-managed HTTP transport to ensure "zombie" streams are closed correctly, preventing I2P tunnel congestion.


## How to Build
To produce the `ghostpoolproxy` binary, run:

```bash
go mod tidy
go build -o ghostpoolproxy main.go
```
## How to Use

*  **I2P Router**: You must have an I2P router (Java I2P or i2pd) installed and running.
*  **SAM Bridge**: Ensure the SAM API is enabled in your router configuration.
*  **Browser Settings**: Set browser HTTP PROXY PORT to **9999**