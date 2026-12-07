package main

import (
	"encoding/binary"
	"errors"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestUbuntuTableAndUTF16(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		old         bool
	}{
		{"  NAME            STATE           VERSION\r\n* Debian          Running         2\r\n  Ubuntu-24.04    Arrêté           2\r\n", "Ubuntu-24.04", false},
		{"  Ubuntu-24.04 Stopped 2\n* Ubuntu Stopped 2\n", "Ubuntu", false},
		{"* Ubuntu Running 1\n", "", true},
		{"* Debian Running 2\n", "", false},
	} {
		src := utf16.Encode([]rune("\ufeff" + tc.input))
		raw := make([]byte, len(src)*2)
		for i, x := range src {
			binary.LittleEndian.PutUint16(raw[i*2:], x)
		}
		n, old := ubuntuTable(decode(raw))
		if n != tc.want || old != tc.old {
			t.Fatalf("got %q %v, want %q %v", n, old, tc.want, tc.old)
		}
	}
}
func TestInstallPaths(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tables []string
		uid    []string
		denied bool
		want   string
		hint   string
		calls  []string
	}{
		{"already ready", []string{"* Ubuntu Running 2"}, []string{"1000"}, false, "Ubuntu", "", []string{"setup"}},
		{"fresh ready", []string{"", "* Ubuntu Running 2"}, []string{"1000"}, false, "Ubuntu", "", []string{"UAC", "setup"}},
		{"fresh not registered until launcher", []string{"", "", "* Ubuntu Stopped 2"}, []string{"1000"}, false, "Ubuntu", "", []string{"UAC", "first", "setup"}},
		{"boot required", []string{"", "", ""}, nil, false, "", "Restart", []string{"UAC", "first"}},
		{"first user creates account", []string{"* Ubuntu Stopped 2"}, []string{"0", "1000"}, false, "Ubuntu", "", []string{"first", "setup"}},
		{"existing root still root", []string{"* Ubuntu Stopped 2"}, []string{"0", "0"}, false, "", "No packages were installed as root", []string{"first"}},
		{"denied elevation", []string{""}, nil, true, "", "not confirm", []string{"UAC"}},
		{"existing Ubuntu WSL1 untouched", []string{"* Ubuntu Stopped 1"}, nil, false, "", "No changes made", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			h := host{
				out: func(name string, args ...string) ([]byte, error) {
					if name != "wsl" {
						t.Fatal(name)
					}
					if args[0] == "--list" {
						if len(tc.tables) == 0 {
							t.Fatal("Unexpected distro check")
						}
						v := tc.tables[0]
						tc.tables = tc.tables[1:]
						return []byte(v), nil
					}
					if len(tc.uid) == 0 {
						t.Fatal("Unexpected UID check")
					}
					v := tc.uid[0]
					tc.uid = tc.uid[1:]
					return []byte(v), nil
				},
				run: func(name string, args ...string) error {
					if name == "powershell" {
						calls = append(calls, "UAC")
						if tc.denied {
							return errors.New("cancelled")
						}
					}
					if name == "wsl" {
						calls = append(calls, "setup")
						if !strings.Contains(args[len(args)-1], "freehand-ai==0.1.3") {
							t.Fatal("Version not pinned")
						}
					}
					return nil
				},
				first: func(d string) error { calls = append(calls, "first"); return nil },
			}
			d, e := install(h)
			if d != tc.want || (tc.hint == "" && e != nil) || (tc.hint != "" && (e == nil || !strings.Contains(e.Error(), tc.hint))) || !reflect.DeepEqual(calls, tc.calls) {
				t.Fatalf("got: distro=%q; err=%v; calls=%v", d, e, calls)
			}
		})
	}
}
func TestBashSyntax(t *testing.T) {
	if _, e := exec.LookPath("bash"); e != nil {
		t.Skip("bash unavailable")
	}
	for _, script := range []string{setupShell, sessionShell} {
		cmd := exec.Command("bash", "-n")
		cmd.Stdin = strings.NewReader(script)
		if b, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%v: %s", e, b)
		}
	}
}
