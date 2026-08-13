package supervisor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"

	"go.uber.org/zap"
)

// Child is a managed subprocess.
type Child struct {
	Name string
	Cmd  *exec.Cmd
}

// Supervisor restarts children on failure.
type Supervisor struct {
	Log      *zap.Logger
	mu       sync.Mutex
	children map[string]*Child
	cancel   context.CancelFunc
}

func New(log *zap.Logger) *Supervisor {
	return &Supervisor{Log: log, children: map[string]*Child{}}
}

// Start launches named argv with restart backoff until ctx done.
func (s *Supervisor) Start(ctx context.Context, name string, argv []string, env []string) error {
	s.mu.Lock()
	if _, ok := s.children[name]; ok {
		s.mu.Unlock()
		return fmt.Errorf("child %s already started", name)
	}
	s.mu.Unlock()

	go s.loop(ctx, name, argv, env)
	return nil
}

func (s *Supervisor) loop(ctx context.Context, name string, argv []string, env []string) {
	backoff := time.Second
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		if len(argv) == 0 {
			return
		}
		cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
		cmd.Env = env
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		s.mu.Lock()
		s.children[name] = &Child{Name: name, Cmd: cmd}
		s.mu.Unlock()
		if s.Log != nil {
			s.Log.Info("starting child", zap.String("name", name), zap.Strings("argv", argv))
		}
		err := cmd.Run()
		if ctx.Err() != nil {
			return
		}
		if s.Log != nil {
			s.Log.Warn("child exited", zap.String("name", name), zap.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}

// Stop cancels all children via context; callers should cancel the parent ctx.
func (s *Supervisor) Names() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for n := range s.children {
		out = append(out, n)
	}
	return out
}
