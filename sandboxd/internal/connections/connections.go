// Package connections counts who is connected to the sandbox. The worker asks (sandboxd
// connections) and keeps the sandbox running while anyone is.
package connections

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

// Count counts established TCP connections to any of local ports, IPv4 and IPv6, from the
// kernel's tables, so it needs no ss or netstat in the image.
func Count(ports []int) (int, error) {
	total := 0
	for _, path := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		f, err := os.Open(path)
		if errors.Is(err, os.ErrNotExist) {
			continue // no IPv6 in this kernel
		}
		if err != nil {
			return 0, err
		}
		n, err := countEstablished(f, ports)
		f.Close()
		if err != nil {
			return 0, fmt.Errorf("%s: %w", path, err)
		}
		total += n
	}
	return total, nil
}

// established is the state column's value for ESTABLISHED in /proc/net/tcp.
const established = "01"

// countEstablished reads a /proc/net/tcp table: a header line, then one line per socket whose
// fields are "sl local_address rem_address st ...", addresses as hex IP:PORT.
func countEstablished(r io.Reader, ports []int) (int, error) {
	s := bufio.NewScanner(r)
	s.Scan() // header
	n := 0
	for s.Scan() {
		f := strings.Fields(s.Text())
		if len(f) < 4 {
			continue
		}
		_, local, ok := strings.Cut(f[1], ":")
		if !ok {
			continue
		}
		p, err := strconv.ParseUint(local, 16, 16)
		if err == nil && slices.Contains(ports, int(p)) && f[3] == established {
			n++
		}
	}
	return n, s.Err()
}
