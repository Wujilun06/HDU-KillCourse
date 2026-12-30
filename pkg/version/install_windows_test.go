package version

import (
	"errors"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsRollback(t *testing.T) {
	for _, scenario := range []string{"locked", "missing", "failed-start", "existing-backup"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			path, tmp, bak := filepath.Join(dir, "程序.exe"), filepath.Join(dir, "new.tmp"), filepath.Join(dir, "old.bak")
			write := func(path, value string) {
				t.Helper()
				if err := os.WriteFile(path, []byte(value), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write(path, "old")
			if scenario != "missing" {
				write(tmp, "new")
			}
			if scenario == "existing-backup" {
				write(bak, "unrelated")
			}
			if scenario == "locked" {
				name, _ := windows.UTF16PtrFromString(path)
				handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
				if err != nil {
					t.Fatal(err)
				}
				defer windows.CloseHandle(handle)
			}
			started := false
			err := replace(path, tmp, bak, func() error { started = true; return errors.New("cannot start") })
			if err == nil || started != (scenario == "failed-start") {
				t.Fatal("unexpected replacement result", err)
			}
			if b, err := os.ReadFile(path); err != nil || string(b) != "old" {
				t.Fatal("original unavailable", err)
			}
			if scenario == "existing-backup" {
				if b, err := os.ReadFile(bak); err != nil || string(b) != "unrelated" {
					t.Fatal("clobbered backup")
				}
			} else if _, err := os.Stat(bak); !os.IsNotExist(err) {
				t.Fatal("rollback incomplete")
			}
		})
	}
}
