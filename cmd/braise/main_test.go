package main

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"net/http/httptest"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"github.com/DeltaCorporate/braise/internal/auth"
	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/core"
	"github.com/DeltaCorporate/braise/internal/server"
	"github.com/DeltaCorporate/braise/internal/store"
	"github.com/DeltaCorporate/braise/internal/vault"
)

// The test binary plays three parts: the tests, the launcher, and the application it runs.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "run":
			main()
			return
		case "fake-app":
			fakeApp(os.Args[2])
			return
		}
	}
	os.Exit(m.Run())
}

type event struct {
	Kind string            `json:"kind"`
	PID  int               `json:"pid"`
	PPID int               `json:"ppid"`
	Env  map[string]string `json:"env,omitempty"`
}

// fakeApp writes what happens to it in a journal, one JSON object per line.
func fakeApp(journal string) {
	note := func(kind string, env map[string]string) {
		data, _ := json.Marshal(event{kind, os.Getpid(), os.Getppid(), env})
		f, err := os.OpenFile(journal, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			panic(err)
		}
		f.Write(append(data, '\n'))
		f.Close()
	}
	sigs := make(chan os.Signal, 4)
	signal.Notify(sigs, syscall.SIGTERM, syscall.SIGUSR1)
	env := map[string]string{}
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		env[name] = value
	}
	note("start", env)
	switch os.Getenv("DEMO_MODE") {
	case "crash":
		os.Exit(3)
	case "orphan":
		// The shell leaves at once: its child is handed to process 1.
		exec.Command("sh", "-c", "sleep 0.2 & exit 0").Run()
	case "exit":
		os.Exit(7)
	}
	release := ""
	for {
		select {
		case s := <-sigs:
			if s == syscall.SIGTERM {
				note("term", nil)
				os.Exit(0)
			}
			note("usr1", nil)
		case <-time.After(20 * time.Millisecond):
			var file struct {
				Release string            `json:"release"`
				Values  map[string]string `json:"values"`
			}
			raw, err := os.ReadFile(env["BRAISE_HOT_FILE"])
			if err != nil || json.Unmarshal(raw, &file) != nil || file.Release == release {
				continue
			}
			release = file.Release
			note("live", file.Values)
			os.WriteFile(env["BRAISE_HOT_ACK"], []byte(release), 0o600)
		}
	}
}

type demo struct {
	t       *testing.T
	core    *core.Service
	hub     *server.Hub
	web     *httptest.Server
	env     int64
	app     int64
	token   string
	dir     string
	journal string
	cmd     *exec.Cmd
	out     *syncBuffer
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}
func (b *syncBuffer) String() string { b.mu.Lock(); defer b.mu.Unlock(); return b.b.String() }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// open starts a real server holding a project, and prepares a launcher for it.
func open(t *testing.T) *demo {
	t.Helper()
	t.Parallel()
	d := &demo{t: t, dir: t.TempDir()}
	d.journal = filepath.Join(d.dir, "journal")
	v, err := vault.New(bytes.Repeat([]byte{9}, vault.KeySize))
	must(t, err)
	db, err := store.Open(store.DefaultPath(d.dir), v)
	must(t, err)
	c := clock.Real()
	a, err := auth.New(db, c)
	must(t, err)
	d.hub = server.NewHub(c)
	d.core = core.New(db, c, d.hub)
	cfg := server.Config{Hosts: []string{"127.0.0.1"}, Networks: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}, Files: fstest.MapFS{}}
	d.web = httptest.NewTLSServer(server.New(cfg, a, d.core, nil, d.hub, c))
	t.Cleanup(func() { d.hub.Close(); d.web.Close(); d.core.Close(); db.Close() })
	_, d.env, err = d.core.CreateProject("test", "Atlas")
	must(t, err)
	d.app, d.token, err = d.core.AddApp("test", d.env, "api")
	must(t, err)
	must(t, os.WriteFile(filepath.Join(d.dir, "ca.pem"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: d.web.Certificate().Raw}), 0o600))
	must(t, os.WriteFile(filepath.Join(d.dir, "token"), []byte(d.token+"\n"), 0o600))
	return d
}

func (d *demo) set(name, value string, hot bool, when core.When) {
	d.t.Helper()
	must(d.t, d.core.Apply("test", d.env, 0, []core.Change{{Name: name, Value: &value, Hot: hot}}, when))
}

func (d *demo) state(name string) string {
	d.t.Helper()
	e, err := d.core.Environment(d.env)
	must(d.t, err)
	for _, v := range e.Variables {
		if v.Name == name {
			return v.State
		}
	}
	return ""
}

func (d *demo) command(args ...string) *exec.Cmd {
	exe, err := os.Executable()
	must(d.t, err)
	all := append([]string{"run"}, args...)
	cmd := exec.Command(exe, append(all, "--", exe, "fake-app", d.journal)...)
	cmd.Env = append(os.Environ(), "KEPT=yes", "BRAISE_URL="+d.web.URL, "BRAISE_TOKEN_FILE="+filepath.Join(d.dir, "token"), "BRAISE_CA_FILE="+filepath.Join(d.dir, "ca.pem"),
		"BRAISE_CACHE_DIR="+filepath.Join(d.dir, "cache"), "BRAISE_GRACE=500ms", "BRAISE_BOOT_TIMEOUT=2s", "BRAISE_HOT_SIGNAL=USR1")
	d.out = &syncBuffer{}
	cmd.Stdout, cmd.Stderr = d.out, d.out
	return cmd
}

// run starts the launcher and waits for the application itself. The server may call a value
// applied before that: a test that stops the application at once would find no trace of it.
func (d *demo) run() {
	d.t.Helper()
	before := len(d.events("start"))
	d.start(d.command())
	d.wait("start of the application", func() bool { return len(d.events("start")) > before })
}

func (d *demo) start(cmd *exec.Cmd) {
	d.t.Helper()
	must(d.t, cmd.Start())
	d.cmd = cmd
	d.t.Cleanup(func() {
		cmd.Process.Signal(syscall.SIGTERM)
		cmd.Wait() // it writes in the directory that is about to be removed
		if d.t.Failed() {
			d.t.Logf("launcher:\n%s", d.out)
		}
	})
}

func (d *demo) events(kind string) []event {
	raw, _ := os.ReadFile(d.journal)
	var out []event
	for line := range bytes.Lines(raw) {
		var e event
		if json.Unmarshal(line, &e) == nil && e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

func (d *demo) wait(what string, f func() bool) {
	d.t.Helper()
	for range 1000 {
		if f() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	d.t.Fatal("never happened: " + what)
}

// stop asks the launcher to stop, as Docker does, and returns its exit code.
func (d *demo) stop() int {
	d.t.Helper()
	d.cmd.Process.Signal(syscall.SIGTERM)
	d.cmd.Wait()
	return d.cmd.ProcessState.ExitCode()
}

var now = core.When{Now: true}

func TestLiveThenPlannedRestart(t *testing.T) {
	d := open(t)
	d.set("LOG_LEVEL", "info", true, now)
	d.set("PORT", "4000", false, now)
	d.run()
	d.wait("start", func() bool { return len(d.events("start")) == 1 })
	env := d.events("start")[0].Env
	if env["LOG_LEVEL"] != "info" || env["PORT"] != "4000" || env["KEPT"] != "yes" {
		t.Fatal(env)
	}
	for name, value := range env {
		if strings.HasPrefix(name, "BRAISE_") && name != "BRAISE_HOT_FILE" && name != "BRAISE_HOT_ACK" || strings.Contains(value, d.token) {
			t.Error("the application must not see", name)
		}
	}
	if info, err := os.Stat(env["BRAISE_HOT_FILE"]); err != nil || info.Mode().Perm() != 0o600 {
		t.Error("hot file", info, err)
	}
	d.wait("applied", func() bool { return d.state("PORT") == core.Applied && d.state("LOG_LEVEL") == core.Applied })

	d.set("LOG_LEVEL", "debug", true, now)
	d.wait("live", func() bool { l := d.events("live"); return len(l) > 0 && l[len(l)-1].Env["LOG_LEVEL"] == "debug" })
	d.wait("signal", func() bool { return len(d.events("usr1")) > 0 })
	d.wait("confirmed", func() bool { return d.state("LOG_LEVEL") == core.Applied })
	if len(d.events("start")) != 1 {
		t.Fatal("a live change must not restart the application")
	}

	d.set("PORT", "4001", false, core.When{At: clock.Real().Now().Add(1500 * time.Millisecond).UnixMilli()})
	if s := d.state("PORT"); s != core.Waiting {
		t.Fatal(s)
	}
	d.wait("restart", func() bool { return len(d.events("start")) == 2 })
	if e := d.events("start")[1].Env; e["PORT"] != "4001" || e["LOG_LEVEL"] != "debug" {
		t.Fatal(e)
	}
	if len(d.events("term")) != 1 {
		t.Fatal("the application must be asked to stop first")
	}
	d.wait("applied", func() bool { return d.state("PORT") == core.Applied })

	if code := d.stop(); code != 0 {
		t.Fatal(code)
	}
	if _, err := os.Stat(env["BRAISE_HOT_FILE"]); err == nil {
		t.Error("live values must not outlive the launcher")
	}
	for _, secret := range []string{d.token, "debug\n", "4001"} {
		if strings.Contains(d.out.String(), secret) {
			t.Error("the log holds a value")
		}
	}
}

func TestBadValueComesBack(t *testing.T) {
	d := open(t)
	d.set("DEMO_MODE", "fine", false, now)
	d.run()
	d.wait("applied", func() bool { return d.state("DEMO_MODE") == core.Applied })
	d.set("DEMO_MODE", "crash", false, now)
	d.wait("rollback", func() bool { return len(d.events("start")) == 3 })
	if e := d.events("start"); e[1].Env["DEMO_MODE"] != "crash" || e[2].Env["DEMO_MODE"] != "fine" {
		t.Fatal(e)
	}
	d.wait("refused", func() bool { return d.state("DEMO_MODE") == core.Refused })
}

func TestStartsWithoutTheServer(t *testing.T) {
	d := open(t)
	d.set("PORT", "4000", false, now)
	d.run()
	d.wait("applied", func() bool { return d.state("PORT") == core.Applied })
	d.wait("copy", func() bool { files, _ := os.ReadDir(filepath.Join(d.dir, "cache")); return len(files) > 0 })
	d.stop()
	d.web.Close()
	filepath.WalkDir(filepath.Join(d.dir, "cache"), func(path string, e os.DirEntry, err error) error {
		must(t, err)
		if !e.IsDir() {
			raw, _ := os.ReadFile(path)
			if info, _ := e.Info(); info.Mode().Perm() != 0o600 || bytes.Contains(raw, []byte("PORT")) || bytes.Contains(raw, []byte("4000")) {
				t.Error("the copy must be sealed", path)
			}
		}
		return nil
	})
	d.run()
	d.wait("start", func() bool { return len(d.events("start")) == 2 })
	if e := d.events("start")[1].Env; e["PORT"] != "4000" {
		t.Fatal(e)
	}
}

func TestRevokedTokenKeepsRunningButNotRestarting(t *testing.T) {
	d := open(t)
	d.set("PORT", "4000", false, now)
	d.run()
	d.wait("applied", func() bool { return d.state("PORT") == core.Applied })
	must(t, d.core.RevokeToken("test", d.app))
	d.hub.Close()
	d.wait("revoked", func() bool { return strings.Contains(d.out.String(), "revoked") })
	if len(d.events("term")) != 0 {
		t.Fatal("the application must keep running")
	}
	d.stop()
	cmd := d.command()
	if err := cmd.Run(); err == nil || cmd.ProcessState.ExitCode() != 78 {
		t.Fatal(err, d.out)
	}
	if len(d.events("start")) != 1 {
		t.Fatal("a revoked token must not start anything")
	}
}

func TestOnce(t *testing.T) {
	d := open(t)
	d.set("DEMO_MODE", "exit", false, now)
	cmd := d.command("--once")
	cmd.Run()
	if code := cmd.ProcessState.ExitCode(); code != 7 {
		t.Fatal("the exit code belongs to the command", code, d.out)
	}
	e := d.events("start")[0]
	if e.PID != cmd.Process.Pid {
		t.Error("the launcher must leave its place")
	}
	if _, ok := e.Env["BRAISE_HOT_FILE"]; ok {
		t.Error("no live values for a one-off task")
	}
}

// sibling is a second application of the same project, with its own token and process.
func (d *demo) sibling(name string) *demo {
	d.t.Helper()
	o := *d
	o.dir = filepath.Join(d.dir, name)
	o.journal = filepath.Join(o.dir, "journal")
	must(d.t, os.Mkdir(o.dir, 0o700))
	var err error
	o.app, o.token, err = d.core.AddApp("test", d.env, name)
	must(d.t, err)
	ca, err := os.ReadFile(filepath.Join(d.dir, "ca.pem"))
	must(d.t, err)
	must(d.t, os.WriteFile(filepath.Join(o.dir, "ca.pem"), ca, 0o600))
	must(d.t, os.WriteFile(filepath.Join(o.dir, "token"), []byte(o.token), 0o600))
	return &o
}

func (d *demo) own(name, value string, hot bool) {
	d.t.Helper()
	must(d.t, d.core.Apply("test", d.env, d.app, []core.Change{{Name: name, Value: &value, Hot: hot}}, now))
}

// Two real processes of one project: each gets its own variables, and only the one concerned
// restarts. A one-off task gets the same as its application and leaves it connected.
func TestVariablesOfOneApplication(t *testing.T) {
	d := open(t)
	web := d.sibling("web")
	d.set("DEMO_SHARED", "all", false, now)
	d.own("DEMO_KEY", "hidden-1", false)
	d.run()
	web.run()
	d.wait("both started", func() bool { return len(d.events("start")) == 1 && len(web.events("start")) == 1 })
	d.wait("applied", func() bool { return d.state("DEMO_KEY") == core.Applied && d.state("DEMO_SHARED") == core.Applied })

	once := d.command("--once")
	once.Env = append(once.Env, "BRAISE_CACHE_DIR="+filepath.Join(d.dir, "once"))
	once.Args[len(once.Args)-1] = filepath.Join(d.dir, "once-journal")
	must(t, once.Start())
	defer once.Process.Kill()
	task := *d
	task.journal = filepath.Join(d.dir, "once-journal")
	d.wait("the one-off task started", func() bool { return len(task.events("start")) == 1 })
	if e := task.events("start")[0].Env; e["DEMO_KEY"] != "hidden-1" || e["DEMO_SHARED"] != "all" {
		t.Fatal(e)
	}
	if !d.hub.Connected(d.app) {
		t.Fatal("the task took the place of its application")
	}

	d.own("DEMO_KEY", "hidden-2", false)
	d.wait("api restarted", func() bool { return len(d.events("start")) == 2 && d.state("DEMO_KEY") == core.Applied })
	must(t, d.core.Move("test", variable(t, d, "DEMO_KEY"), 0, now))
	d.wait("web has it too", func() bool { return len(web.events("start")) == 2 && d.state("DEMO_KEY") == core.Applied })
	if e := web.events("start"); e[0].Env["DEMO_KEY"] != "" || e[1].Env["DEMO_KEY"] != "hidden-2" {
		t.Fatal(e)
	}
	must(t, d.core.Move("test", variable(t, d, "DEMO_KEY"), d.app, now))
	d.wait("web lost it", func() bool { return len(web.events("start")) == 3 })
	if _, ok := web.events("start")[2].Env["DEMO_KEY"]; ok {
		t.Fatal("web still has the value")
	}
	if n := len(d.events("start")); n != 2 {
		t.Fatal("api had the value all along and must not restart", n)
	}
}

func variable(t *testing.T, d *demo, name string) int64 {
	t.Helper()
	e, err := d.core.Environment(d.env)
	must(t, err)
	for _, v := range e.Variables {
		if v.Name == name && v.HasValue {
			return v.ID
		}
	}
	t.Fatal("no " + name)
	return 0
}

func TestExitCodeIsForwarded(t *testing.T) {
	d := open(t)
	d.set("DEMO_MODE", "exit", false, now)
	cmd := d.command()
	cmd.Run()
	if code := cmd.ProcessState.ExitCode(); code != 7 {
		t.Fatal(code, d.out)
	}
}

func TestBadSettingsAreNamedNotQuoted(t *testing.T) {
	d := open(t)
	cmd := d.command()
	cmd.Env = append(cmd.Env, "BRAISE_TOKEN_FILE=", "BRAISE_TOKEN=not-a-token-but-maybe-a-secret", "BRAISE_URL=http://insecure.example")
	cmd.Run()
	text := d.out.String()
	if cmd.ProcessState.ExitCode() != 78 || !strings.Contains(text, "BRAISE_TOKEN") || !strings.Contains(text, "BRAISE_URL") || strings.Contains(text, "maybe-a-secret") {
		t.Fatal(text)
	}
}

// In a container the launcher is process 1: it must bury orphans, and nothing else.
func TestProcessOneBuriesOrphans(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs Linux")
	}
	d := open(t)
	d.set("DEMO_MODE", "orphan", false, now)
	cmd := d.command()
	if err := newPIDNamespace(cmd); err != nil {
		t.Skip("cannot create a PID namespace here:", err)
	}
	d.start(cmd)
	d.wait("applied", func() bool { return d.state("DEMO_MODE") == core.Applied })
	d.wait("start", func() bool { return len(d.events("start")) == 1 })
	if e := d.events("start")[0]; e.PPID != 1 {
		t.Fatal("the launcher should be process 1", e.PPID)
	}
	time.Sleep(500 * time.Millisecond)
	if n := zombies(cmd.Process.Pid); n != 0 {
		t.Fatalf("%d zombies", n)
	}
	d.set("PORT", "1", false, now)
	d.wait("restart", func() bool { return len(d.events("start")) == 2 })
	if code := d.stop(); code != 0 {
		t.Fatal(code)
	}
}
