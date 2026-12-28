//go:build linux

package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	killSwitchChain = "REMLINK_KS"
	resolvConfPath  = "/etc/resolv.conf"
)

var (
	ifNameRe   = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)
	domainRe   = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?$`)
	optionRe   = regexp.MustCompile(`^[a-zA-Z0-9_:-]+$`)
	hostnameRe = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?$`)
)

type request struct {
	Action string   `json:"action"`
	Name   string   `json:"name,omitempty"`
	Args   []string `json:"args,omitempty"`
	Stdin  string   `json:"stdin,omitempty"`
}

type response struct {
	Output  string `json:"output,omitempty"`
	Error   string `json:"error,omitempty"`
	TunName string `json:"tun_name,omitempty"`
}

func main() {
	socket := flag.String("socket", "", "unix socket path")
	flag.Parse()
	if *socket == "" || os.Geteuid() != 0 {
		os.Exit(2)
	}
	uid := os.Getuid()
	if err := unix.Setuid(0); err != nil {
		os.Exit(1)
	}
	_ = unix.Setgid(0)
	unix.Umask(0o077)
	_ = os.Setenv("PATH", "/usr/sbin:/usr/bin:/sbin:/bin")

	_ = os.Remove(*socket)
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: *socket, Net: "unix"})
	if err != nil {
		os.Exit(1)
	}
	defer ln.Close()
	defer os.Remove(*socket)
	_ = os.Chown(*socket, uid, -1)
	_ = os.Chmod(*socket, 0o600)

	for {
		_ = ln.SetDeadline(time.Now().Add(5 * time.Minute))
		conn, err := ln.AcceptUnix()
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				return
			}
			continue
		}
		go serve(conn, uid)
	}
}

func serve(conn *net.UnixConn, uid int) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	sc, err := conn.SyscallConn()
	if err != nil {
		return
	}
	var cred *unix.Ucred
	_ = sc.Control(func(fd uintptr) {
		cred, _ = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	})
	if cred == nil || int(cred.Uid) != uid {
		return
	}

	var hdr [4]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		return
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n == 0 || n > 1<<20 {
		return
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(conn, body); err != nil {
		return
	}
	var req request
	if err := json.Unmarshal(body, &req); err != nil {
		return
	}

	resp, fd := handle(req)
	out, _ := json.Marshal(resp)
	binary.BigEndian.PutUint32(hdr[:], uint32(len(out)))
	msg := append(hdr[:], out...)
	if fd >= 0 {
		_, _, _ = conn.WriteMsgUnix(msg, unix.UnixRights(fd), nil)
		_ = unix.Close(fd)
	} else {
		_, _ = conn.Write(msg)
	}
}

func handle(req request) (response, int) {
	switch req.Action {
	case "open-tun":
		if !validIfName(req.Name) {
			return response{Error: "非法的网卡名称"}, -1
		}
		fd, name, err := openTUN(req.Name)
		if err != nil {
			return response{Error: err.Error()}, -1
		}
		return response{TunName: name}, fd
	case "exec":
		if err := validateExec(req.Name, req.Args, req.Stdin); err != nil {
			return response{Error: err.Error()}, -1
		}
		cmd := exec.Command(req.Name, req.Args...)
		if req.Stdin != "" {
			cmd.Stdin = strings.NewReader(req.Stdin)
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			return response{Error: fmt.Sprintf("%s: %s", err, strings.TrimSpace(string(out)))}, -1
		}
		return response{Output: string(out)}, -1
	case "resolv-read":
		data, err := os.ReadFile(resolvConfPath)
		if err != nil {
			return response{Error: err.Error()}, -1
		}
		return response{Output: string(data)}, -1
	case "resolv-write":
		if err := validateResolvConf(req.Stdin); err != nil {
			return response{Error: err.Error()}, -1
		}
		if err := writeResolvConf(req.Stdin); err != nil {
			return response{Error: err.Error()}, -1
		}
		return response{}, -1
	case "ipv6-enable":
		if !validIfName(req.Name) {
			return response{Error: "非法的网卡名称"}, -1
		}
		path := "/proc/sys/net/ipv6/conf/" + req.Name + "/disable_ipv6"
		if err := os.WriteFile(path, []byte("0"), 0o644); err != nil {
			return response{Error: err.Error()}, -1
		}
		return response{}, -1
	default:
		return response{Error: "不支持的操作"}, -1
	}
}

func openTUN(name string) (int, string, error) {
	fd, err := unix.Open("/dev/net/tun", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return -1, "", err
	}
	var ifr [unix.IFNAMSIZ + 64]byte
	copy(ifr[:], name)
	*(*uint16)(unsafe.Pointer(&ifr[unix.IFNAMSIZ])) = unix.IFF_TUN | unix.IFF_NO_PI
	_, _, errno := unix.Syscall(
		unix.SYS_IOCTL,
		uintptr(fd),
		uintptr(unix.TUNSETIFF),
		uintptr(unsafe.Pointer(&ifr[0])),
	)
	if errno != 0 {
		_ = unix.Close(fd)
		return -1, "", errno
	}
	if err := unix.SetNonblock(fd, true); err != nil {
		_ = unix.Close(fd)
		return -1, "", err
	}
	return fd, unix.ByteSliceToString(ifr[:unix.IFNAMSIZ]), nil
}

func validIfName(s string) bool {
	return len(s) > 0 && len(s) < unix.IFNAMSIZ && ifNameRe.MatchString(s)
}

func validDomain(s string) bool {
	return len(s) > 0 && len(s) <= 253 && domainRe.MatchString(s)
}

func ipVersion(ip net.IP) int {
	if ip.To4() != nil {
		return 4
	}
	return 6
}

func validateExec(name string, args []string, stdin string) error {
	switch name {
	case "ip":
		return validateIP(args)
	case "iptables":
		return validateIPTables(args)
	case "resolvectl":
		return validateResolvectl(args)
	default:
		return errors.New("不支持的命令: " + name)
	}
}

func validateIP(args []string) error {
	i := 0
	family := 0
	if len(args) > 0 && (args[0] == "-4" || args[0] == "-6") {
		if args[0] == "-6" {
			family = 6
		} else {
			family = 4
		}
		i = 1
	}
	rest := args[i:]
	if len(rest) < 4 {
		return errors.New("非法的 ip 参数")
	}
	switch rest[0] {
	case "link":
		if len(rest) < 5 || rest[1] != "set" || rest[2] != "dev" || !validIfName(rest[3]) {
			return errors.New("非法的 ip link 参数")
		}
		tail := rest[4:]
		switch {
		case len(tail) == 1 && tail[0] == "up":
			return nil
		case len(tail) == 2 && tail[0] == "multicast" && tail[1] == "off":
			return nil
		case len(tail) == 2 && tail[0] == "mtu":
			n, err := strconv.Atoi(tail[1])
			if err == nil && n >= 68 && n <= 65535 {
				return nil
			}
		}
		return errors.New("非法的 ip link 参数")
	case "addr":
		if len(rest) != 5 || rest[1] != "add" || rest[3] != "dev" || !validIfName(rest[4]) {
			return errors.New("非法的 ip addr 参数")
		}
		ip, _, err := net.ParseCIDR(rest[2])
		if err != nil || (family != 0 && ipVersion(ip) != family) {
			return errors.New("非法的 ip addr 地址")
		}
		return nil
	case "route":
		if len(rest) < 3 || (rest[1] != "add" && rest[1] != "del" && rest[1] != "replace") {
			return errors.New("非法的 ip route 参数")
		}
		dst := rest[2]
		if dst != "default" {
			ip, _, err := net.ParseCIDR(dst)
			if err != nil {
				ip = net.ParseIP(dst)
				if ip == nil {
					return errors.New("非法的 ip route 目标")
				}
			}
			if family != 0 && ipVersion(ip) != family {
				return errors.New("ip route 地址族不匹配")
			}
		}
		hasDev, hasVia := false, false
		for j := 3; j < len(rest); {
			switch rest[j] {
			case "via":
				if j+1 >= len(rest) || hasVia {
					return errors.New("非法的 ip route 参数")
				}
				gw := net.ParseIP(rest[j+1])
				if gw == nil || (family != 0 && ipVersion(gw) != family) {
					return errors.New("非法的 ip route 网关")
				}
				hasVia = true
				j += 2
			case "dev":
				if j+1 >= len(rest) || hasDev || !validIfName(rest[j+1]) {
					return errors.New("非法的 ip route 参数")
				}
				hasDev = true
				j += 2
			case "metric":
				if j+1 >= len(rest) {
					return errors.New("非法的 ip route 参数")
				}
				n, err := strconv.Atoi(rest[j+1])
				if err != nil || n < 0 || n > 100000 {
					return errors.New("非法的 ip route metric")
				}
				j += 2
			default:
				return errors.New("非法的 ip route 参数: " + rest[j])
			}
		}
		if !hasDev && !hasVia {
			return errors.New("ip route 缺少 dev 或 via")
		}
		return nil
	default:
		return errors.New("非法的 ip 子命令: " + rest[0])
	}
}

func validateIPTables(args []string) error {
	if len(args) == 0 || len(args) > 32 {
		return errors.New("非法的 iptables 参数")
	}
	flags := map[string]bool{
		"-N": true, "-F": true, "-X": true, "-A": true, "-I": true, "-D": true,
		"-o": true, "-p": true, "-d": true, "--dport": true, "-m": true, "--state": true, "-j": true,
	}
	for i, a := range args {
		if flags[a] {
			switch a {
			case "-A", "-N", "-F", "-X":
				if i+1 >= len(args) || args[i+1] != killSwitchChain {
					return errors.New("非法的 iptables 链")
				}
			case "-I", "-D":
				if i+1 >= len(args) || args[i+1] != "OUTPUT" {
					return errors.New("非法的 iptables 链")
				}
			case "-j":
				if i+1 >= len(args) || (args[i+1] != "ACCEPT" && args[i+1] != "DROP" && args[i+1] != killSwitchChain) {
					return errors.New("非法的 iptables 目标")
				}
			}
			continue
		}
		switch {
		case a == killSwitchChain || a == "OUTPUT" || a == "lo" || a == "ACCEPT" || a == "DROP" ||
			a == "tcp" || a == "udp" || a == "state" || a == "RELATED,ESTABLISHED":
		case validIfName(a) || net.ParseIP(a) != nil:
		case len(a) <= 253 && hostnameRe.MatchString(a):
		default:
			if n, err := strconv.Atoi(a); err != nil || n < 1 || n > 65535 {
				return errors.New("非法的 iptables 参数: " + a)
			}
		}
	}
	return nil
}

func validateResolvectl(args []string) error {
	if len(args) < 2 || !validIfName(args[1]) {
		return errors.New("非法的 resolvectl 参数")
	}
	switch args[0] {
	case "revert":
		if len(args) != 2 {
			return errors.New("非法的 resolvectl revert 参数")
		}
		return nil
	case "default-route":
		if len(args) != 3 || (args[2] != "true" && args[2] != "false") {
			return errors.New("非法的 resolvectl default-route 参数")
		}
		return nil
	case "dns":
		if len(args) < 3 || len(args) > 16 {
			return errors.New("非法的 resolvectl dns 参数")
		}
		for _, a := range args[2:] {
			if net.ParseIP(a) == nil {
				return errors.New("非法的 resolvectl dns 地址")
			}
		}
		return nil
	case "domain":
		if len(args) < 3 || len(args) > 64 {
			return errors.New("非法的 resolvectl domain 参数")
		}
		for _, a := range args[2:] {
			if !validDomain(a) {
				return errors.New("非法的 resolvectl domain")
			}
		}
		return nil
	default:
		return errors.New("不支持的 resolvectl 操作")
	}
}

func validateResolvConf(content string) error {
	if len(content) > 64<<10 {
		return errors.New("resolv.conf 内容过大")
	}
	for _, line := range strings.Split(content, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		fields := strings.Fields(l)
		switch fields[0] {
		case "nameserver":
			if len(fields) != 2 || net.ParseIP(fields[1]) == nil {
				return errors.New("非法的 nameserver 行")
			}
		case "search", "domain":
			if len(fields) < 2 {
				return errors.New("非法的 search 行")
			}
			for _, d := range fields[1:] {
				if d == "." {
					continue
				}
				if !validDomain(d) {
					return errors.New("非法的域名")
				}
			}
		case "options":
			if len(fields) < 2 {
				return errors.New("非法的 options 行")
			}
			for _, o := range fields[1:] {
				if !optionRe.MatchString(o) {
					return errors.New("非法的 options 项")
				}
			}
		default:
			return errors.New("非法的 resolv.conf 行")
		}
	}
	return nil
}

func writeResolvConf(content string) error {
	fi, err := os.Lstat(resolvConfPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil && fi.Mode()&os.ModeSymlink != 0 {
		f, err := os.OpenFile(resolvConfPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.WriteString(content)
		return err
	}
	f, err := os.CreateTemp("/etc", ".remlink-resolv-")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o644); err != nil {
		_ = f.Close()
		return err
	}
	if _, err := f.WriteString(content); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, resolvConfPath)
}
