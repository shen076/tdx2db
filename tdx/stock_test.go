package tdx

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"testing"

	"github.com/jing2uo/tdx2db/model"
)

func TestIsOnlineSymbolNameClassKeepsBShare(t *testing.T) {
	tests := []struct {
		name  string
		class string
		want  bool
	}{
		{name: "stock", class: model.ClassStock, want: true},
		{name: "bstock", class: model.ClassBStock, want: true},
		{name: "etf", class: model.ClassETF, want: true},
		{name: "index", class: model.ClassIndex, want: true},
		{name: "block", class: model.ClassBlock, want: false},
		{name: "unknown", class: model.ClassUnknown, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isOnlineSymbolNameClass(tt.class); got != tt.want {
				t.Fatalf("isOnlineSymbolNameClass(%q) = %v, want %v", tt.class, got, tt.want)
			}
		})
	}
}

func TestConnectStandardFallsBackAfterLoginEOF(t *testing.T) {
	badAddr, badDone := startStandardLoginServer(t, false)
	goodAddr, goodDone := startStandardLoginServer(t, true)

	client := NewOnlineClient()
	defer client.Close()
	err := client.connectAndLoginStandard([]onlineCandidate{{addr: badAddr}, {addr: goodAddr}})
	if err != nil {
		t.Fatalf("connectAndLoginStandard() error = %v", err)
	}
	if err := <-badDone; err != nil {
		t.Fatalf("bad server: %v", err)
	}
	if err := <-goodDone; err != nil {
		t.Fatalf("good server: %v", err)
	}
	if got := client.conn.RemoteAddr().String(); got != goodAddr {
		t.Fatalf("connected server = %s, want %s", got, goodAddr)
	}
}

func startStandardLoginServer(t *testing.T, respond bool) (string, <-chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()

		request := make([]byte, 13)
		if _, err := io.ReadFull(conn, request); err != nil {
			done <- err
			return
		}
		expected := []byte{0x0c, 0, 0, 0, 0, 1, 3, 0, 3, 0, 0x0d, 0, 1}
		if !bytes.Equal(request, expected) {
			done <- fmt.Errorf("login request = %x, want %x", request, expected)
			return
		}
		if respond {
			if _, err := conn.Write(make([]byte, responseHeaderLen)); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	return listener.Addr().String(), done
}
