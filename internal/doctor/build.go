// Package doctor checks every precondition of a run without changing anything (--doctor), builds the
// agent image (--build) and verifies a platform profile on the host (--selftest). It ports the
// "Image build", "Selftest" and "Doctor" sections of tests/oracle/run-legacy.sh.
package doctor

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
)

// Build is --build: a stamped image build, so runs and --doctor can tell when the image is stale (every
// Dockerfile.agent fix needs a rebuild, and a forgotten rebuild fails in confusing ways mid-run).
// It returns the exit code; errors are returned as the text bash prints after "error: ".
func Build(r execx.Runner, st execx.Streamer, out io.Writer, dir, image, platform, memory string) (int, error) {
	if _, err := os.Stat(filepath.Join(dir, "Dockerfile.agent")); err != nil {
		return 1, fmt.Errorf("Dockerfile.agent not found in %s", dir)
	}
	if !r.Run(execx.Cmd{Name: "docker", Args: []string{"info"}}).OK() {
		return 1, fmt.Errorf("Docker is not running. Start it with 'colima start' or open Docker Desktop.")
	}
	h, _ := dockerx.DockerfileHash(r, dir)
	fmt.Fprintf(out, "> docker build -t %s -f Dockerfile.agent .   (label agentloop.dockerfile=%s)\n", image, h)
	args := []string{"build"}
	if platform != "" {
		args = append(args, "--platform", platform)
	}
	if memory != "" {
		args = append(args, "--memory", memory)
	}
	args = append(args, "-t", image, "--label", "agentloop.dockerfile="+h, "-f", "Dockerfile.agent", ".")
	res := st.Stream(execx.Cmd{Name: "docker", Args: args, Dir: dir, Stderr: os.Stderr}, func(l string) { fmt.Fprintln(out, l) })
	return res.Code, nil
}

func oneLine(s string, n int) string {
	s = strings.ReplaceAll(s, "\r", "")
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
