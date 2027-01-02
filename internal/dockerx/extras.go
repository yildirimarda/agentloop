package dockerx

import (
	"crypto/md5"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yildirimarda/agentloop/internal/execx"
)

// crcTable is the table of POSIX cksum (CRC-32, polynomial 0x04C11DB7, most significant bit first).
var crcTable = func() (t [256]uint32) {
	for i := range t {
		c := uint32(i) << 24
		for j := 0; j < 8; j++ {
			if c&0x80000000 != 0 {
				c = c<<1 ^ 0x04C11DB7
			} else {
				c <<= 1
			}
		}
		t[i] = c
	}
	return
}()

// Cksum is the number `cksum` prints first for these bytes.
func Cksum(b []byte) uint32 {
	var crc uint32
	for _, x := range b {
		crc = crc<<8 ^ crcTable[byte(crc>>24)^x]
	}
	for n := len(b); n > 0; n >>= 8 {
		crc = crc<<8 ^ crcTable[byte(crc>>24)^byte(n)]
	}
	return ^crc
}

// Slug names a project's cache volumes: the lower-cased directory name with every byte outside
// [a-z0-9_.-] turned into "-", then "-" and the cksum of the full path.
func Slug(repoDir string) string {
	base := []byte(filepath.Base(repoDir))
	for i, c := range base {
		if c >= 'A' && c <= 'Z' {
			base[i] = c + 32
			continue
		}
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '-') {
			base[i] = '-'
		}
	}
	return fmt.Sprintf("%s-%d", base, Cksum([]byte(repoDir)))
}

// CacheMounts turns CACHE_VOLUMES ("gradle,swiftpm") into the volume mounts of those caches.
func CacheMounts(repoDir, volumes string) (gradle, swiftpm string, err error) {
	slug := Slug(repoDir)
	for _, c := range strings.Fields(strings.ReplaceAll(volumes, ",", " ")) {
		switch c {
		case "gradle":
			gradle = "agent-gradle-" + slug + ":/home/agent/.gradle"
		case "swiftpm":
			swiftpm = "agent-swiftpm-" + slug + ":/home/agent/.swiftpm"
		default:
			return "", "", fmt.Errorf("CACHE_VOLUMES: unknown cache '%s' (use gradle, swiftpm)", c)
		}
	}
	return gradle, swiftpm, nil
}

// KillRunContainers is kill_run_containers: every container of this run is unpaused (a session
// waiting on a rate limit is paused) and killed. Errors are ignored; nothing may block the exit.
func KillRunContainers(r execx.Runner, runID string) {
	res := r.Run(execx.Cmd{Name: "docker", Args: []string{"ps", "-q", "--filter", "label=agentloop.run=" + runID}})
	ids := strings.Fields(res.Stdout)
	if len(ids) == 0 {
		return
	}
	r.Run(execx.Cmd{Name: "docker", Args: append([]string{"unpause"}, ids...)})
	r.Run(execx.Cmd{Name: "docker", Args: append([]string{"kill"}, ids...)})
}

// DockerfileHash is dockerfile_hash: git's hash of Dockerfile.agent, else its md5.
func DockerfileHash(r execx.Runner, dir string) (string, error) {
	if res := r.Run(execx.Cmd{Name: "git", Args: []string{"hash-object", "--no-filters", "Dockerfile.agent"}, Dir: dir, Env: execx.TrustedGitEnv(dir)}); res.OK() {
		return strings.TrimSpace(res.Stdout), nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "Dockerfile.agent"))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", md5.Sum(b)), nil
}

// ImageDockerfileHash is image_dockerfile_hash: the hash the image was built from, "" when unstamped.
func ImageDockerfileHash(r execx.Runner, image string) string {
	res := r.Run(execx.Cmd{Name: "docker", Args: []string{"image", "inspect", "-f", `{{index .Config.Labels "agentloop.dockerfile"}}`, image}})
	h := strings.TrimSpace(res.Stdout)
	if h == "<no value>" {
		return ""
	}
	return h
}
