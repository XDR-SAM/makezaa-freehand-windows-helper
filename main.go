package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf16"
)

const version = "0.1.3"
const setupShell = `set -eu
if [ "$(id -u)" -eq 0 ]; then
  printf '%s\n' 'FreeHand was not installed: Ubuntu is using root. Finish Ubuntu first-run setup or select a normal Ubuntu user.' >&2
  exit 2
fi
if ! command -v python3 >/dev/null 2>&1 || ! python3 -c 'import venv, ensurepip' >/dev/null 2>&1; then
  printf '%s\n' 'Ubuntu needs python3 and python3-venv. Ubuntu may ask for your Linux password.'
  sudo /usr/bin/apt-get update
  sudo /usr/bin/apt-get install -y python3 python3-venv
fi
base="$HOME/.local/share/makezaa/freehand/` + version + `"
mkdir -p "$base/demo"
if [ ! -x "$base/venv/bin/freehand" ]; then
  python3 -m venv "$base/venv"
  "$base/venv/bin/python" -m pip --isolated install --disable-pip-version-check --index-url https://pypi.org/simple 'freehand-ai==` + version + `'
fi
"$base/venv/bin/freehand" --version`
const sessionShell = `set -eu
[ "$(id -u)" -ne 0 ] || exit 2
base="$HOME/.local/share/makezaa/freehand/` + version + `"
cd "$base/demo"
if [ "${1:-}" = login ]; then
  "$base/venv/bin/freehand" login
fi
exec "$base/venv/bin/freehand"`
const bootstrapPS = `$ErrorActionPreference='Stop'; try { $p = Start-Process -FilePath (Join-Path ([Environment]::SystemDirectory) 'wsl.exe') -ArgumentList @('--install','-d','Ubuntu','--no-launch') -Verb RunAs -Wait -PassThru; exit $p.ExitCode } catch { Write-Error $_; exit 1 }`

func decode(raw []byte) string {
	if len(raw) >= 2 && (raw[1] == 0 || (raw[0] == 255 && raw[1] == 254)) {
		u := make([]uint16, len(raw)/2)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(raw[i*2:])
		}
		return strings.TrimPrefix(string(utf16.Decode(u)), "\ufeff")
	}
	return strings.TrimPrefix(string(raw), "\ufeff")
}
func ubuntuTable(s string) (chosen string, wsl1 bool) {
	for _, line := range strings.Split(s, "\n") {
		row := strings.Fields(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "*")))
		if len(row) < 3 {
			continue
		}
		name, last := row[0], row[len(row)-1]
		if name != "Ubuntu" && !strings.HasPrefix(name, "Ubuntu-") {
			continue
		}
		if strings.ContainsAny(name, "/\\:;\"'") {
			continue
		}
		if last == "2" {
			if chosen == "" || name == "Ubuntu" {
				chosen = name
			}
		}
		if last == "1" {
			wsl1 = true
		}
	}
	return
}

type host struct {
	out   func(string, ...string) ([]byte, error)
	run   func(string, ...string) error
	first func(string) error
}

func find(h host) (string, bool, error) {
	b, e := h.out("wsl", "--list", "--verbose")
	if e != nil {
		return "", false, e
	}
	n, v := ubuntuTable(decode(b))
	return n, v, nil
}
func install(h host) (string, error) {
	n, old, _ := find(h)
	if n == "" && old {
		return "", fmt.Errorf("An Ubuntu WSL1 installation was found. No changes made to it. This helper requires Ubuntu on WSL2.")
	}
	if n == "" {
		fmt.Println("No Ubuntu/WSL2 was detected. Windows may show an administrator prompt for Microsoft's WSL install.")
		if err := h.run("powershell", "-NoLogo", "-NoProfile", "-Command", bootstrapPS); err != nil {
			return "", fmt.Errorf("Windows did not confirm WSL installation (%v). If Windows requested a restart, restart and reopen this helper. Otherwise check the message in the WSL installer window or use Microsoft's WSL setup instructions.", err)
		}
		n, _, _ = find(h)
		if n == "" {
			_ = h.first("Ubuntu")
			n, _, _ = find(h)
		}
		if n == "" {
			return "", fmt.Errorf("Ubuntu on WSL2 is not ready yet. Restart Windows if requested, open Ubuntu from Start once, finish creating your Linux user, then reopen this helper. No install commands to paste.")
		}
	}
	normalUser := func() bool {
		uid, e := h.out("wsl", "--distribution", n, "--exec", "/usr/bin/id", "-u")
		if e != nil {
			return false
		}
		num, err := strconv.Atoi(strings.TrimSpace(decode(uid)))
		return err == nil && num > 0
	}
	if !normalUser() {
		if n == "Ubuntu" {
			_ = h.first(n)
		}
		if !normalUser() {
			return "", fmt.Errorf("Open %s from Start and finish Ubuntu's first-run username/password setup (use a normal Linux account). Then reopen this helper. No packages were installed as root.", n)
		}
	}
	if err := h.run("wsl", "--distribution", n, "--cd", "~", "--exec", "/bin/bash", "-c", setupShell); err != nil {
		return "", fmt.Errorf("FreeHand setup did not finish (%v). Check the message above (network, Ubuntu sudo or system policy) and reopen this helper to retry.", err)
	}
	return n, nil
}
func windowsHost() host {
	sys := filepath.Join(os.Getenv("SystemRoot"), "System32")
	path := func(name string) string {
		if name == "wsl" {
			return filepath.Join(sys, "wsl.exe")
		}
		return filepath.Join(sys, "WindowsPowerShell", "v1.0", "powershell.exe")
	}
	return host{
		out: func(name string, args ...string) ([]byte, error) { return exec.Command(path(name), args...).Output() },
		run: func(name string, args ...string) error {
			c := exec.Command(path(name), args...)
			c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
			return c.Run()
		},
		first: func(n string) error {
			if n != "Ubuntu" {
				return nil
			}
			local := os.Getenv("LOCALAPPDATA")
			if local == "" {
				return fmt.Errorf("Ubuntu launcher path unavailable")
			}
			c := exec.Command(filepath.Join(local, "Microsoft", "WindowsApps", "ubuntu.exe"), "install")
			c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
			return c.Run()
		},
	}
}
func main() {
	if runtime.GOOS != "windows" {
		fmt.Println("This helper is for Windows only.")
		return
	}
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("Makezaa FreeHand Setup Preview | FreeHand %s\n", version)
	fmt.Println("Unofficial helper. Uses Microsoft's WSL/Ubuntu and the official FreeHand package on PyPI.")
	fmt.Println("May install WSL2, Ubuntu and Python dependencies. It will not disable security features or restart Windows for you.")
	fmt.Println("FreeHand can run shell commands without built-in approval or isolation. WSL2 alone is not a security sandbox.")
	fmt.Print("Start setup? [y/N]: ")
	answer, _ := reader.ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
		fmt.Println("Cancelled. Nothing changed.")
		return
	}
	h := windowsHost()
	distro, err := install(h)
	if err != nil {
		fmt.Println("\n" + err.Error())
		fmt.Print("Press Enter to close.")
		_, _ = reader.ReadString('\n')
		os.Exit(1)
	}
	fmt.Println("\nFreeHand is installed in", distro+".")
	fmt.Println("[1] Open FreeHand   [2] Sign in with ChatGPT and open   [Enter] Close")
	choice, _ := reader.ReadString('\n')
	n := strings.TrimSpace(choice)
	if n != "1" && n != "2" {
		return
	}
	mode := "open"
	if n == "2" {
		mode = "login"
	}
	if err := h.run("wsl", "--distribution", distro, "--cd", "~", "--exec", "/bin/bash", "-c", sessionShell, "freehand", mode); err != nil {
		fmt.Println("FreeHand did not open:", err)
		fmt.Print("Press Enter to close.")
		_, _ = reader.ReadString('\n')
		os.Exit(1)
	}
}
