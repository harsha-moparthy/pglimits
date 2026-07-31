package bench

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// HostLoad1 returns the host 1-minute load average. Benchmarks on a shared
// machine are only valid when the host is otherwise quiet; every artifact
// records load at start and end so contaminated runs are detectable from
// the data instead of trusted on faith.
func HostLoad1() float64 {
	if b, err := os.ReadFile("/proc/loadavg"); err == nil { // linux
		f := strings.Fields(string(b))
		if len(f) > 0 {
			if v, err := strconv.ParseFloat(f[0], 64); err == nil {
				return v
			}
		}
	}
	out, err := exec.Command("sysctl", "-n", "vm.loadavg").Output() // darwin: "{ 1.23 4.56 7.89 }"
	if err != nil {
		return -1
	}
	f := strings.Fields(strings.Trim(strings.TrimSpace(string(out)), "{}"))
	if len(f) > 0 {
		if v, err := strconv.ParseFloat(f[0], 64); err == nil {
			return v
		}
	}
	return -1
}
