package version

import (
	"crypto/sha256"
	"debug/buildinfo"
	"debug/pe"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows"
)

// MoveFile does not overwrite a different file if another process wins a race.
func move(from, to string) error {
	src, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	return windows.MoveFile(src, dst)
}

// Re-read the installed file under a Windows read lock through process creation.
func startVerified(path, expected string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(handle), path)
	defer f.Close()
	hash := sha256.New()
	if _, err = io.Copy(hash, f); err != nil {
		return err
	}
	if hex.EncodeToString(hash.Sum(nil)) != expected {
		return errors.New("安装后 SHA-256 校验失败")
	}
	info, err := buildinfo.Read(f)
	if err != nil || info.Path != "github.com/cr4n5/HDU-KillCourse/cmd/HDU-KillCourse" {
		return errors.New("不是本项目的 Go 可执行文件")
	}
	image, err := pe.NewFile(f)
	if err != nil {
		return errors.New("无法读取 Windows 可执行文件")
	}
	defer image.Close()
	if image.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || image.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return errors.New("程序架构不匹配")
	}
	// Inherit the original working directory, console and Windows user.
	cmd := exec.Command(path, os.Args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return nil
}

func install(path, tmp, expected string, out io.Writer) error {
	backup := strings.TrimSuffix(tmp, ".tmp") + ".bak"
	if err := replace(path, tmp, backup, func() error { return startVerified(path, expected) }); err != nil {
		return err
	}
	fmt.Fprintln(out, "已启动新版，旧版备份保存在", backup)
	return nil
}

func replace(path, tmp, backup string, start func() error) error {
	if err := move(path, backup); err != nil {
		return fmt.Errorf("无法备份原程序：%w", err)
	}
	restore := func(reason error) error {
		if err := move(backup, path); err != nil {
			return fmt.Errorf("%v。自动恢复失败，请从 %s 恢复旧版：%w", reason, backup, err)
		}
		return fmt.Errorf("已恢复旧版：%w", reason)
	}
	if err := move(tmp, path); err != nil {
		return restore(err)
	}
	if err := start(); err != nil {
		if rollbackErr := move(path, tmp); rollbackErr != nil {
			return fmt.Errorf("新版启动失败（%v），无法移走新版，请从 %s 恢复旧版：%w", err, backup, rollbackErr)
		}
		return restore(err)
	}
	return nil
}
