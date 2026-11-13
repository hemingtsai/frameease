package ffx

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// procWaitDelay bounds how long Wait waits for the output pipes to close after
// the process exits, so a stuck child cannot hang the interface forever.
const procWaitDelay = 5 * time.Second

// RunOptions configures one encode.
type RunOptions struct {
	// FFmpeg is the path of the ffmpeg program.
	FFmpeg string
	// Args is the argument list from BuildArgs; its last element is the final
	// output path.
	Args []string
	// Duration is the length of the input, used for the progress percentage.
	Duration time.Duration
	// Overwrite allows replacing an existing output file.
	Overwrite bool

	// OnProgress is called from a background goroutine, about twice a second.
	OnProgress func(Progress)
	// OnStderr receives every log line FFmpeg prints.
	OnStderr func(string)
	// OnStall is called when FFmpeg has produced no output for StallAfter.
	OnStall func(time.Duration)

	// StallAfter is how long a silent encode may run before OnStall fires.
	// Zero means 60 seconds.
	StallAfter time.Duration
	// Log, when set, receives every stderr line with a timestamp.
	Log io.Writer
}

// Result describes a finished encode.
type Result struct {
	Output     string
	SizeBytes  int64
	Elapsed    time.Duration
	ExitCode   int
	StderrTail []string
}

// Run encodes one file. The output is written to a temporary file next to the
// target and renamed on success, so a crash, a cancel or a full disk never
// leaves a truncated file that looks playable.
func Run(ctx context.Context, opts RunOptions) (*Result, error) {
	if len(opts.Args) < 2 {
		return nil, newError(CodeInvalidParam, "the argument list is incomplete")
	}

	final := opts.Args[len(opts.Args)-1]
	tmp := PartialPath(final)

	args := append([]string(nil), opts.Args...)
	args[len(args)-1] = tmp
	_ = os.Remove(tmp)

	cmd := exec.CommandContext(ctx, opts.FFmpeg, args...)
	cmd.WaitDelay = procWaitDelay
	cmd.Cancel = func() error { return killTree(cmd.Process) }

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, newError(CodeEncodeFailed, "could not read FFmpeg's progress").withDetail("%v", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, newError(CodeEncodeFailed, "could not read FFmpeg's log").withDetail("%v", err)
	}

	start := time.Now()
	if err := cmd.Start(); err != nil {
		_ = os.Remove(tmp)
		return nil, newError(CodeFFmpegNotRunnable, "FFmpeg could not be started").
			withDetail("%v", err).
			withHint("check that the ffmpeg program is complete and not blocked by antivirus software")
	}

	parser := newProgressParser(opts.Duration, start)
	var mu sync.Mutex
	logRing := newRing(120)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		scanLines(stdout, func(line string) {
			mu.Lock()
			p, ok := parser.feed(line, time.Now())
			mu.Unlock()
			if ok && opts.OnProgress != nil {
				opts.OnProgress(p)
			}
		})
	}()

	go func() {
		defer wg.Done()
		scanLines(stderr, func(line string) {
			mu.Lock()
			parser.lastActivity = time.Now()
			logRing.add(line)
			mu.Unlock()

			if opts.Log != nil {
				fmt.Fprintf(opts.Log, "%s %s\n", time.Now().Format("15:04:05"), line)
			}
			if opts.OnStderr != nil {
				opts.OnStderr(line)
			}
		})
	}()

	stopWatchdog := make(chan struct{})
	if opts.OnStall != nil {
		stallAfter := opts.StallAfter
		if stallAfter <= 0 {
			stallAfter = 60 * time.Second
		}
		go func() {
			ticker := time.NewTicker(2 * time.Second)
			defer ticker.Stop()
			warned := false
			for {
				select {
				case <-stopWatchdog:
					return
				case <-ticker.C:
					mu.Lock()
					idle := parser.idle(time.Now())
					mu.Unlock()
					if idle >= stallAfter && !warned {
						warned = true
						opts.OnStall(idle)
					}
					if idle < stallAfter {
						warned = false
					}
				}
			}
		}()
	}

	waitErr := cmd.Wait()
	close(stopWatchdog)
	wg.Wait()

	tail := logRing.snapshot()
	result := &Result{
		Output:     final,
		Elapsed:    time.Since(start),
		StderrTail: tail,
	}
	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}

	if ctx.Err() != nil {
		_ = os.Remove(tmp)
		return nil, newError(CodeCanceled, "the encode was canceled")
	}

	if waitErr != nil {
		_ = os.Remove(tmp)
		e := newError(CodeEncodeFailed, "FFmpeg stopped with an error").
			withDetail("%s", summarise(tail))
		if hasPermissionHint(tail) {
			e = e.withHint("close the file in other programs, or choose another output folder")
		} else if hasSpaceHint(tail) {
			e = e.withHint("free some disk space or choose another output folder")
		}
		e.Err = waitErr
		return nil, e
	}

	if !opts.Overwrite {
		if _, err := os.Stat(final); err == nil {
			_ = os.Remove(tmp)
			return nil, newError(CodeOutputExists, "the output file already exists").
				withHint("enable overwriting, or choose another name")
		}
	}

	if err := os.Rename(tmp, final); err != nil {
		// Windows cannot rename over an existing file.
		_ = os.Remove(final)
		if err2 := os.Rename(tmp, final); err2 != nil {
			_ = os.Remove(tmp)
			return nil, newError(CodeEncodeFailed, "the finished file could not be moved into place").
				withDetail("%v", err2)
		}
	}

	if st, err := os.Stat(final); err == nil {
		result.SizeBytes = st.Size()
	}
	return result, nil
}

// PartialPath returns the temporary path used while encoding final.
func PartialPath(final string) string {
	ext := filepath.Ext(final)
	base := strings.TrimSuffix(final, ext)
	return base + ".partial" + ext
}

// IsPartial reports whether a file name is one of our temporary outputs, so a
// crash can be cleaned up on the next start.
func IsPartial(name string) bool {
	return strings.Contains(strings.ToLower(filepath.Base(name)), ".partial.")
}

func scanLines(r io.Reader, fn func(string)) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		fn(sc.Text())
	}
}

func killTree(p *os.Process) error {
	if p == nil {
		return nil
	}
	if runtime.GOOS == "windows" {
		_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run()
		return nil
	}
	return p.Kill()
}

func summarise(tail []string) string {
	if len(tail) == 0 {
		return "no details were reported"
	}
	cleaned := make([]string, 0, len(tail))
	for _, line := range tail {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		cleaned = append(cleaned, line)
	}
	if len(cleaned) > 5 {
		cleaned = cleaned[len(cleaned)-5:]
	}
	return strings.Join(cleaned, " | ")
}

func hasPermissionHint(tail []string) bool {
	s := strings.ToLower(strings.Join(tail, " "))
	return strings.Contains(s, "permission denied") || strings.Contains(s, "access is denied")
}

func hasSpaceHint(tail []string) bool {
	s := strings.ToLower(strings.Join(tail, " "))
	return strings.Contains(s, "no space left") || strings.Contains(s, "not enough space")
}

// ring keeps the last n lines of a stream.
type ring struct {
	mu    sync.Mutex
	max   int
	items []string
}

func newRing(max int) *ring { return &ring{max: max} }

func (r *ring) add(line string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, line)
	if len(r.items) > r.max {
		r.items = r.items[len(r.items)-r.max:]
	}
}

func (r *ring) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.items...)
}
