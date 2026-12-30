//go:build !windows

package version

import (
	"errors"
	"io"
)

func install(_, _, _ string, _ io.Writer) error { return errors.New("请手动更新") }
