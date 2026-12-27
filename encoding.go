package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
)

// FFmpeg writes machine-readable progress to stdout and diagnostics to stderr.
func encodePart(ctx context.Context, dir string, args []string, duration float64, label string, log func(string)) error {
	cmd := toolCommand(ctx, dir, "ffmpeg", append([]string{"-progress", "pipe:1", "-nostats"}, args...)...)
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	progress, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	scanner := bufio.NewScanner(progress)
	last := -1
	for scanner.Scan() {
		value, ok := strings.CutPrefix(scanner.Text(), "out_time_us=")
		if !ok {
			continue
		}
		micros, e := strconv.ParseInt(value, 10, 64)
		if e != nil || micros < 0 {
			continue
		}
		pct := min(99, int(float64(micros)/10000/duration))
		if pct > last {
			log(fmt.Sprintf("%s · %d%%", label, pct))
			last = pct
		}
	}
	if scanner.Err() != nil {
		progress.Close()
	}
	if err = cmd.Wait(); err != nil {
		msg := diagnostics.String()
		return fmt.Errorf("%w %s", err, msg[max(0, len(msg)-450):])
	}
	return scanner.Err()
}
