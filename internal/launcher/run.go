package launcher

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/DeltaCorporate/braise/internal/clock"
)

// Run starts the command with the variables of the vault and returns its exit code. With once,
// it leaves the place to the command after reading the variables: made for one-off tasks.
func Run(args []string, once bool) (int, error) {
	if len(args) == 0 {
		return 64, errors.New("no command: write braise run -- your command")
	}
	path, err := exec.LookPath(args[0])
	if err != nil {
		return 127, err
	}
	cfg, err := LoadConfig()
	if err != nil {
		return exitNoStart, err
	}
	store, err := newCache(cfg.CacheDir, cfg.Token)
	if err != nil {
		return exitNoStart, fmt.Errorf("local copy: %w", err)
	}
	if store == nil {
		slog.Warn("no BRAISE_CACHE_DIR: the application cannot start while the server is down")
	}
	clk := clock.System()
	cfg.TLS.Time = clk.Now
	s := &supervisor{cfg: cfg, clock: clk, cache: store, start: command(args)}
	if cfg.Health != "" {
		s.probe = httpProber(cfg.Health)
	}

	sigs := make(chan os.Signal, 16)
	signal.Notify(sigs, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGHUP, syscall.SIGUSR1, syscall.SIGUSR2, syscall.SIGWINCH)
	forward := make(chan syscall.Signal, 16)
	terminal := isTerminal(os.Stdin)
	go func() {
		for sig := range sigs {
			// In a terminal, the keyboard already reaches the application.
			if terminal && (sig == syscall.SIGINT || sig == syscall.SIGQUIT || sig == syscall.SIGWINCH) {
				if sig != syscall.SIGWINCH {
					forward <- syscall.Signal(0)
				}
				continue
			}
			forward <- sig.(syscall.Signal)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	messages := make(chan message)
	l := &link{cfg: cfg, clock: clk, etag: s.currentEtag, out: messages, once: once}

	if once {
		go l.run(ctx)
		if code, err := s.boot(messages, forward); err != nil {
			return code, err
		}
		cancel()
		env := childEnv(s.target(s.mem.Good), nil)
		return 126, syscall.Exec(path, args, env)
	}
	if cfg.HotDir != "" {
		if s.hot, err = newHotFile(cfg.HotDir); err != nil {
			return exitNoStart, err
		}
		defer s.hot.remove()
	}
	startReaper()
	go l.run(ctx)
	return s.run(ctx, messages, forward)
}
