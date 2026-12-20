package host

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Snapshot is the live instance the overview prints.
type Snapshot struct {
	Hostname  string
	Uptime    string
	Load      string
	CPUs      int
	Memory    string
	MemoryPct int
	Disk      string
	DiskPct   int
	DiskMount string
}

// Mount is one filesystem the storage page lists.
type Mount struct {
	Path    string
	FSType  string
	Used    string
	Size    string
	Avail   string
	UsedPct int
}

// Interface is one network device the network page lists.
type Interface struct {
	Name      string
	State     string
	Addresses string
}

var skipFS = map[string]bool{
	"autofs": true, "bpf": true, "cgroup": true, "cgroup2": true,
	"configfs": true, "debugfs": true, "devpts": true, "devtmpfs": true,
	"fusectl": true, "hugetlbfs": true, "mqueue": true, "nsfs": true,
	"proc": true, "pstore": true, "rpc_pipefs": true, "securityfs": true,
	"sysfs": true, "tracefs": true, "binfmt_misc": true,
}

// Read collects hostname, uptime, load, memory, and the root disk.
func Read() Snapshot {
	s := Snapshot{CPUs: runtime.NumCPU()}
	if name, err := os.Hostname(); err == nil {
		s.Hostname = name
	}
	s.Uptime = readUptime()
	s.Load = readLoad()
	s.Memory, s.MemoryPct = readMemory()
	if mounts := Mounts(); len(mounts) > 0 {
		root := mounts[0]
		for _, m := range mounts {
			if m.Path == "/" {
				root = m
				break
			}
		}
		s.Disk = root.Used + " of " + root.Size
		s.DiskPct = root.UsedPct
		s.DiskMount = root.Path
	}
	return s
}

// Mounts lists real filesystems. Kernel virtual mounts are left out.
func Mounts() []Mount {
	f, err := os.Open("/proc/mounts")
	if err != nil {
		return nil
	}
	defer f.Close()

	seen := map[string]bool{}
	var out []Mount
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		fields := strings.Fields(scan.Text())
		if len(fields) < 3 {
			continue
		}
		path, fstype := unescape(fields[1]), fields[2]
		if skipFS[fstype] || seen[path] {
			continue
		}
		var st syscall.Statfs_t
		if err := syscall.Statfs(path, &st); err != nil || st.Blocks == 0 {
			continue
		}
		seen[path] = true
		total := st.Blocks * uint64(st.Bsize)
		free := st.Bavail * uint64(st.Bsize)
		used := total - free
		pct := 0
		if total > 0 {
			pct = int((used * 100) / total)
		}
		out = append(out, Mount{
			Path:    path,
			FSType:  fstype,
			Used:    bytes(used),
			Size:    bytes(total),
			Avail:   bytes(free),
			UsedPct: pct,
		})
	}
	return out
}

// Interfaces lists network devices and their addresses.
func Interfaces() []Interface {
	list, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []Interface
	for _, iface := range list {
		state := "down"
		if iface.Flags&net.FlagUp != 0 {
			state = "up"
		}
		addrs, _ := iface.Addrs()
		parts := make([]string, 0, len(addrs))
		for _, addr := range addrs {
			parts = append(parts, addr.String())
		}
		addresses := strings.Join(parts, ", ")
		if addresses == "" {
			addresses = "—"
		}
		out = append(out, Interface{
			Name:      iface.Name,
			State:     state,
			Addresses: addresses,
		})
	}
	return out
}

func readUptime() string {
	raw, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return ""
	}
	sec, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return ""
	}
	d := time.Duration(sec) * time.Second
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, mins)
	default:
		return fmt.Sprintf("%dm", mins)
	}
}

func readLoad() string {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func readMemory() (string, int) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return "", 0
	}
	defer f.Close()
	var total, avail uint64
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		fields := strings.Fields(scan.Text())
		if len(fields) < 2 {
			continue
		}
		n, _ := strconv.ParseUint(fields[1], 10, 64)
		switch fields[0] {
		case "MemTotal:":
			total = n * 1024
		case "MemAvailable:":
			avail = n * 1024
		}
	}
	if total == 0 {
		return "", 0
	}
	used := total - avail
	pct := int((used * 100) / total)
	return bytes(used) + " of " + bytes(total), pct
}

func bytes(n uint64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
		tb = gb * 1024
	)
	switch {
	case n >= tb:
		return fmt.Sprintf("%.1f TiB", float64(n)/float64(tb))
	case n >= gb:
		return fmt.Sprintf("%.1f GiB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%.0f MiB", float64(n)/float64(mb))
	default:
		return fmt.Sprintf("%d KiB", n/kb)
	}
}

func unescape(path string) string {
	path = strings.ReplaceAll(path, `\040`, " ")
	path = strings.ReplaceAll(path, `\011`, "\t")
	path = strings.ReplaceAll(path, `\012`, "\n")
	path = strings.ReplaceAll(path, `\134`, `\`)
	return path
}
