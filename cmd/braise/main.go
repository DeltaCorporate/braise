// Command braise runs an application with the variables of the vault.
package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/DeltaCorporate/braise/internal/brand"
	"github.com/DeltaCorporate/braise/internal/launcher"
)

const usage = `Usage: braise run [--once] -- command [arguments]

Starts the command with the variables of the vault, and keeps them current.

  --once     read the variables, then become the command: for one-off tasks

Settings, read from the environment and hidden from the command:

  BRAISE_URL             address of the server, https://...
  BRAISE_TOKEN_FILE      file holding the token of the application (or BRAISE_TOKEN)
  BRAISE_CA_FILE         certificate of the server's local authority (/ca.pem)
  BRAISE_CACHE_DIR       where to keep the encrypted copy used when the server is down
  BRAISE_HEALTH_URL      address that answers 2xx or 3xx when the application is well
  BRAISE_GRACE           how long a change is watched (10s)
  BRAISE_HEALTH_TIMEOUT  how long the application may take to become healthy (1m)
  BRAISE_STOP_TIMEOUT    how long it may take to stop before being killed (8s)
  BRAISE_BOOT_TIMEOUT    how long to wait for the server before using the copy (10s)
  BRAISE_HOT_SIGNAL      signal sent after a live change, such as HUP
  BRAISE_HOT_DIR         tmpfs holding the live values (/dev/shm)
  BRAISE_HOT=off         refuse live changes
`

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)).With("from", brand.Slug))
	args := os.Args[1:]
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
		fmt.Println(brand.Version)
		return
	}
	if len(args) == 0 || args[0] != "run" {
		fmt.Fprint(os.Stderr, usage)
		if len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
			return
		}
		os.Exit(64)
	}
	args = args[1:]
	once := false
	for len(args) > 0 {
		if args[0] == "--once" {
			once, args = true, args[1:]
			continue
		}
		if args[0] == "--" {
			args = args[1:]
		}
		break
	}
	code, err := launcher.Run(args, once)
	if err != nil {
		fmt.Fprintln(os.Stderr, brand.Slug+":", err)
	}
	os.Exit(code)
}
