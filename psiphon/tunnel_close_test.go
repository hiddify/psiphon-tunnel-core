package psiphon

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/Psiphon-Labs/psiphon-tunnel-core/psiphon/common"
	"github.com/Psiphon-Labs/psiphon-tunnel-core/psiphon/common/crypto/ssh"
)

// Closing a tunnel does not wait for a server that no longer answers: closing
// the udpgw client waits for its read of an SSH channel, which ends once the
// server confirms the close, or the SSH connection is closed.
func TestCloseTunnelWithUDPGWAndSilentServer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, hostKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(hostKey)
	if err != nil {
		t.Fatal(err)
	}
	silent := make(chan struct{})
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer conn.Close()
		config := &ssh.ServerConfig{NoClientAuth: true}
		config.AddHostKey(signer)
		_, channels, requests, handshakeErr := ssh.NewServerConn(
			&silentConn{Conn: conn, silent: silent, finished: finished}, config)
		if handshakeErr != nil {
			return
		}
		go ssh.DiscardRequests(requests)
		for channel := range channels {
			_, _, _ = channel.Accept()
		}
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	monitored := common.NewBurstMonitoredConn(conn, false, 0, 0, 0, 0)
	sshConn, channels, requests, err := ssh.NewClientConn(
		monitored, "", &ssh.ClientConfig{HostKeyCallback: ssh.InsecureIgnoreHostKey()})
	if err != nil {
		t.Fatal(err)
	}
	client := ssh.NewClient(sshConn, channels, requests)
	channel, channelRequests, err := client.OpenChannel("direct-tcpip", nil)
	if err != nil {
		t.Fatal(err)
	}
	go ssh.DiscardRequests(channelRequests)

	tunnel := &Tunnel{
		mutex:     new(sync.Mutex),
		conn:      monitored,
		sshClient: client,
		udpgw:     newUDPGWClient(newChannelConn(channel), true),
	}
	close(silent) // the network went away: nothing the client sends arrives
	closed := make(chan struct{})
	go func() {
		tunnel.Close(true)
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("Close waits for the server")
	}
}

// silentConn drops all it reads once silent is closed.
type silentConn struct {
	net.Conn
	silent   chan struct{}
	finished chan struct{}
}

func (conn *silentConn) Read(b []byte) (int, error) {
	n, err := conn.Conn.Read(b)
	select {
	case <-conn.silent:
		<-conn.finished
		return 0, net.ErrClosed
	default:
		return n, err
	}
}
