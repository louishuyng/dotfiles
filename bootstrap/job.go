package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// job is this program running again without the screen, with its output read line by line.
type job struct {
	lines <-chan string
	exit  <-chan int
	stop  func()
}

func startJob(args []string) *job {
	lines := make(chan string)
	exit := make(chan int, 1)
	program, err := os.Executable()
	if err != nil {
		return brokenJob(err)
	}
	command := exec.Command(program, args...)
	reader, writer := io.Pipe()
	command.Stdout, command.Stderr = writer, writer
	if err := command.Start(); err != nil {
		return brokenJob(err)
	}
	go func() {
		_ = command.Wait()
		_ = writer.Close()
	}()
	go func() {
		output := bufio.NewScanner(reader)
		output.Buffer(nil, 1<<20)
		output.Split(splitLines)
		for output.Scan() {
			lines <- strings.ReplaceAll(ansi.Strip(output.Text()), "\t", "    ")
		}
		_, _ = io.Copy(io.Discard, reader)
		exit <- exitOf(command.ProcessState)
		close(lines)
	}()
	return &job{lines, exit, func() { _ = command.Process.Signal(os.Interrupt) }}
}

func brokenJob(err error) *job {
	lines := make(chan string, 1)
	exit := make(chan int, 1)
	lines <- "  [FAIL] " + err.Error()
	exit <- 1
	close(lines)
	return &job{lines, exit, func() {}}
}

// next waits for the job's next line, or for its end.
func (j *job) next() tea.Msg {
	if line, open := <-j.lines; open {
		return lineMsg(line)
	}
	return doneMsg(<-j.exit)
}

// splitLines also ends a line at \r: package managers redraw their progress with it.
func splitLines(data []byte, atEOF bool) (int, []byte, error) {
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		if data[i] == '\r' && i+1 < len(data) && data[i+1] == '\n' {
			return i + 2, data[:i], nil
		}
		return i + 1, data[:i], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}
