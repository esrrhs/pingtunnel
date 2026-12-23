package pingtunnel

import (
	"io"
	"net"
	"testing"
	"time"
)

// TestHTTPConnectHandshakeKeepsTunnelBytes checks that bytes the proxy sends
// right behind the CONNECT response headers (for example an SSH or SMTP
// banner coalesced into the same segment) are still readable from the conn
// afterwards, not swallowed by the handshake's read buffer.
func TestHTTPConnectHandshakeKeepsTunnelBytes(t *testing.T) {
	const banner = "SSH-2.0-test\r\n"
	client, server := net.Pipe()
	defer client.Close()
	go func() {
		defer server.Close()
		readN(server, 45)
		server.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n" + banner))
	}()

	if err := httpConnectHandshake(client, "h.com:80"); err != nil {
		t.Fatalf("handshake: %v", err)
	}

	client.SetReadDeadline(time.Now().Add(2 * time.Second))
	got := make([]byte, len(banner))
	if _, err := io.ReadFull(client, got); err != nil {
		t.Fatalf("tunnel bytes after CONNECT response were lost: %v", err)
	}
	if string(got) != banner {
		t.Fatalf("tunnel bytes = %q, want %q", got, banner)
	}
}
