package bus

import (
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/nats-io/nkeys"
)

// Config for connecting to NATS/JetStream.
type Config struct {
	URL         string
	NKeySeed    []byte
	Name        string
	Timeout     time.Duration
	StreamName  string
	SubjectPref string
}

// Conn wraps NATS + JetStream.
type Conn struct {
	NC     *nats.Conn
	JS     jetstream.JetStream
	Stream string
	Prefix string
}

// Connect dials NATS, optionally with NKey auth.
func Connect(cfg Config) (*Conn, error) {
	if cfg.URL == "" {
		cfg.URL = nats.DefaultURL
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}
	if cfg.StreamName == "" {
		cfg.StreamName = "ACN"
	}
	if cfg.SubjectPref == "" {
		cfg.SubjectPref = "acn"
	}
	opts := []nats.Option{
		nats.Name(cfg.Name),
		nats.Timeout(cfg.Timeout),
	}
	if len(cfg.NKeySeed) > 0 {
		opt, err := nkeyOptionFromSeed(cfg.NKeySeed)
		if err != nil {
			return nil, err
		}
		opts = append(opts, opt)
	}
	nc, err := nats.Connect(cfg.URL, opts...)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return nil, err
	}
	return &Conn{NC: nc, JS: js, Stream: cfg.StreamName, Prefix: cfg.SubjectPref}, nil
}

func (c *Conn) Close() {
	if c.NC != nil {
		c.NC.Close()
	}
}

func nkeyOptionFromSeed(seed []byte) (nats.Option, error) {
	kp, err := nkeys.FromSeed(seed)
	if err != nil {
		return nil, err
	}
	pub, err := kp.PublicKey()
	if err != nil {
		return nil, err
	}
	return nats.Nkey(pub, func(nonce []byte) ([]byte, error) {
		return kp.Sign(nonce)
	}), nil
}
