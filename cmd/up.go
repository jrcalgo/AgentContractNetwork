package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/deployd"
	"github.com/jrcalgo/AgentContract/internal/fence"
	"github.com/jrcalgo/AgentContract/internal/gitx"
	"github.com/jrcalgo/AgentContract/internal/kvstore"
	"github.com/jrcalgo/AgentContract/internal/policyd"
	"github.com/jrcalgo/AgentContract/internal/supervisor"
	"github.com/jrcalgo/AgentContract/internal/version"
)

func init() {
	c := &cobra.Command{
		Use:   "up",
		Short: "Start local ACN daemons (mesh client, policyd, agents, deployd)",
		RunE:  runUp,
	}
	c.Flags().Bool("no-amq", false, "do not attempt to start amq daemon")
	c.Flags().Bool("policyd", true, "run policy signer if this node holds the key")
	c.Flags().Bool("deployd", false, "run deploy executor")
	rootCmd.AddCommand(c)
}

func runUp(cmd *cobra.Command, args []string) error {
	noAMQ, _ := cmd.Flags().GetBool("no-amq")
	runPolicy, _ := cmd.Flags().GetBool("policyd")
	runDeploy, _ := cmd.Flags().GetBool("deployd")

	rc, err := loadRuntime(false)
	if err != nil {
		return err
	}
	defer rc.Close()

	if _, err := requireAdapter(rc.Network, rc.Node, ""); err != nil {
		return err
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	sup := supervisor.New(rootLogger)
	if !noAMQ && rc.Node.Node.MeshMode == "daemon" {
		if _, err := supervisor.StartAMQDaemon(ctx, filepath.Join(homeACN(), "amq")); err != nil {
			if rootLogger != nil {
				rootLogger.Warn("amq daemon not started", zap.Error(err))
			}
		}
	}

	url := fmt.Sprintf("nats://%s:%d", rc.Network.Mesh.Host, rc.Network.Mesh.ClientPort)
	var c *bus.Conn
	for i := 0; i < 30; i++ {
		c, err = bus.Connect(bus.Config{
			URL: url, Name: rc.Node.Node.Name,
			StreamName: rc.Network.Mesh.Stream, SubjectPref: rc.Network.Mesh.SubjectPrefix,
		})
		if err == nil {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	if err != nil {
		return fmt.Errorf("mesh connect: %w (is NATS/amq running?)", err)
	}
	defer c.Close()
	rc.Bus = c
	rc.Store = &kvstore.Store{JS: c.JS}

	if err := c.EnsureStream(ctx, rc.Network.Mesh.MaxAge.Duration(), rc.Network.Mesh.MaxBytes, rc.Network.Mesh.Replicas); err != nil {
		return err
	}
	if err := rc.Store.EnsureAll(ctx, rc.Network.Work.LeaseTTL.Duration(), 90*time.Second, time.Minute); err != nil {
		return err
	}

	w := &fence.Watcher{
		Dir: rc.RepoDir, NetworkName: rc.Network.Network.Name,
		Gate: rc.Gate, Interval: 10 * time.Second,
	}
	go w.Run(ctx)

	if runPolicy && rc.Node.Node.PolicySigner && rc.Policy != nil {
		pd := &policyd.Daemon{
			Log: rootLogger, Bus: c, Store: rc.Store, Gate: rc.Gate,
			Policy: rc.Policy, Config: rc.Network, NetworkID: rc.Network.Network.ID,
			Repo: gitx.Repo{Dir: rc.RepoDir},
		}
		go func() {
			if err := pd.Run(ctx); err != nil && rootLogger != nil {
				rootLogger.Error("policyd", zap.Error(err))
			}
		}()
	}

	if runDeploy || rc.Node.Node.DeployExecutor {
		dd := &deployd.Daemon{
			Log: rootLogger, Bus: c, Store: rc.Store, Gate: rc.Gate,
			Member: rc.Member, Config: rc.Network, NetworkID: rc.Network.Network.ID,
		}
		go func() {
			if err := dd.Run(ctx); err != nil && rootLogger != nil {
				rootLogger.Error("deployd", zap.Error(err))
			}
		}()
	}

	self, _ := os.Executable()
	for _, role := range rc.Node.Node.Roles {
		argv := []string{self, "role", "run", "--role", role, "--attach=false"}
		if flagNetwork != "" {
			argv = append(argv, "--network", flagNetwork)
		}
		if flagConfig != "" {
			argv = append(argv, "--config", flagConfig)
		}
		env := append(os.Environ(), "ACN_RUNTIME="+version.Version)
		_ = sup.Start(ctx, "role-"+role, argv, env)
	}
	if len(rc.Node.Node.Roles) > 0 {
		hint := "role agents run quiet under acn up; for a live agent view run:\n  acn role run --role " + rc.Node.Node.Roles[0] + " --attach"
		if rootLogger != nil {
			rootLogger.Info(hint)
		} else {
			fmt.Println(hint)
		}
	}

	pidFile := filepath.Join(homeACN(), "acn.pid")
	_ = os.MkdirAll(homeACN(), 0o755)
	_ = os.WriteFile(pidFile, []byte(fmt.Sprintf("%d\n", os.Getpid())), 0o644)
	defer func() { _ = os.Remove(pidFile) }()

	if flagJSON {
		_ = emitJSON("up", true, map[string]any{
			"network_id": rc.Network.Network.ID,
			"roles":      rc.Node.Node.Roles,
			"mesh":       url,
			"pid":        os.Getpid(),
		}, nil)
	} else {
		fmt.Printf("acn up: network=%s mesh=%s roles=%v pid=%d\n", rc.Network.Network.Name, url, rc.Node.Node.Roles, os.Getpid())
		fmt.Println("press Ctrl+C to stop")
	}
	<-ctx.Done()
	return nil
}
