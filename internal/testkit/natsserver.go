package testkit

import (
	"fmt"
	"os"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
)

// StartNATS starts an embedded JetStream server for tests.
func StartNATS(t testing.TB) (url string, cleanup func()) {
	t.Helper()
	url, cleanup, err := StartNATSStandalone()
	if err != nil {
		t.Fatal(err)
	}
	return url, cleanup
}

// StartNATSStandalone starts embedded JetStream without testing.TB.
func StartNATSStandalone() (url string, cleanup func(), err error) {
	dir, err := os.MkdirTemp("", "acn-nats-*")
	if err != nil {
		return "", nil, err
	}
	opts := &natsserver.Options{
		Host: "127.0.0.1", Port: -1, JetStream: true,
		StoreDir: dir, NoLog: true, NoSigs: true,
	}
	ns, err := natsserver.NewServer(opts)
	if err != nil {
		return "", nil, err
	}
	go ns.Start()
	if !ns.ReadyForConnections(5 * time.Second) {
		ns.Shutdown()
		return "", nil, fmt.Errorf("nats not ready")
	}
	return ns.ClientURL(), func() { ns.Shutdown() }, nil
}
