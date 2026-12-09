// Package hook runs an optional local command that comments on a brief.
package hook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// MaxOutputBytes caps how much hook stdout is kept.
const MaxOutputBytes = 64 * 1024

// killGrace bounds how long Run waits for pipes to close after the context
// ends; a hook that spawned children can otherwise keep them open forever.
const killGrace = time.Second

// cappedBuffer keeps the first limit bytes and discards the rest. It still
// reports every write as consumed so the child never blocks on a full pipe.
type cappedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	if room := c.limit - c.buf.Len(); room > 0 {
		c.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// Run starts argv in dir, writes input to its stdin and returns its stdout,
// truncated to MaxOutputBytes. The command is killed when ctx ends. A
// non-zero exit or a context error is returned as an error that includes the
// command's stderr.
func Run(ctx context.Context, argv []string, dir string, input []byte) (string, error) {
	if len(argv) == 0 || argv[0] == "" {
		return "", errors.New("hook: empty command")
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(input)
	stdout := &cappedBuffer{limit: MaxOutputBytes}
	stderr := &cappedBuffer{limit: 4096}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.WaitDelay = killGrace

	err := cmd.Run()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", fmt.Errorf("hook %q: %w", argv[0], ctxErr)
	}
	if err != nil {
		if msg := strings.TrimSpace(stderr.buf.String()); msg != "" {
			return "", fmt.Errorf("hook %q: %w: %s", argv[0], err, msg)
		}
		return "", fmt.Errorf("hook %q: %w", argv[0], err)
	}
	return stdout.buf.String(), nil
}
