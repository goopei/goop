package connections

import (
	"strings"
	"testing"
)

func TestCountEstablished(t *testing.T) {
	// Port 3000 is 0BB8 and 22 is 0016. Sockets: the listener (0A), two established on 3000, one
	// closing (06), an established one whose remote end, not local, is 3000, and one on port 22.
	table := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000:0BB8 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 1 1 0000000000000000 100 0 0 10 0
   1: 0100007F:0BB8 0100007F:D2F4 01 00000000:00000000 00:00000000 00000000     0        0 2 1 0000000000000000 20 4 30 10 -1
   2: 0A00000B:0BB8 0A000001:9C40 01 00000000:00000000 00:00000000 00000000     0        0 3 1 0000000000000000 20 4 30 10 -1
   3: 0A00000B:0BB8 0A000001:9C41 06 00000000:00000000 00:00000000 00000000     0        0 0 3 0000000000000000
   4: 0100007F:D2F4 0100007F:0BB8 01 00000000:00000000 00:00000000 00000000     0        0 5 1 0000000000000000 20 4 30 10 -1
   5: 0A00000B:0016 0A000001:9C42 01 00000000:00000000 00:00000000 00000000     0        0 6 1 0000000000000000 20 4 30 10 -1
`
	for _, c := range []struct {
		ports []int
		want  int
	}{{[]int{3000}, 2}, {[]int{3000, 22}, 3}, {nil, 0}} {
		n, err := countEstablished(strings.NewReader(table), c.ports)
		if err != nil || n != c.want {
			t.Errorf("countEstablished(%v) = %d, %v; want %d", c.ports, n, err, c.want)
		}
	}
}
