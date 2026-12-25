//go:build darwin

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
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

const utunControlName = "com.apple.net.utun_control"

var utunRe = regexp.MustCompile(`^utun[0-9]+$`)

type request struct {
	Action string   `json:"action"`
	Name   string   `json:"name,omitempty"`
	Args   []string `json:"args,omitempty"`
	Stdin  string   `json:"stdin,omitempty"`
	Unit   int      `json:"unit,omitempty"`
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
	var cred *unix.Xucred
	_ = sc.Control(func(fd uintptr) {
		cred, _ = unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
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
	case "utun":
		if req.Unit < 0 || req.Unit > 65535 {
			return response{Error: "无效的 utun 编号"}, -1
		}
		fd, name, err := openUTUN(req.Unit)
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
	case "pf-anchor":
		if err := ensurePFAnchor(); err != nil {
			return response{Error: err.Error()}, -1
		}
		return response{}, -1
	default:
		return response{Error: "不支持的操作"}, -1
	}
}

func openUTUN(unit int) (int, string, error) {
	fd, err := unix.Socket(unix.AF_SYSTEM, unix.SOCK_DGRAM, 2)
	if err != nil {
		return -1, "", err
	}
	ctl := &unix.CtlInfo{}
	copy(ctl.Name[:], utunControlName)
	if err := unix.IoctlCtlInfo(fd, ctl); err != nil {
		_ = unix.Close(fd)
		return -1, "", err
	}
	if err := unix.Connect(fd, &unix.SockaddrCtl{ID: ctl.Id, Unit: uint32(unit)}); err != nil {
		_ = unix.Close(fd)
		return -1, "", err
	}
	name, err := unix.GetsockoptString(fd, 2, 2)
	if err != nil {
		_ = unix.Close(fd)
		return -1, "", err
	}
	return fd, name, nil
}

func validateExec(name string, args []string, stdin string) error {
	switch name {
	case "ifconfig":
		if len(args) < 3 || !utunRe.MatchString(args[0]) {
			return errors.New("非法的 ifconfig 参数")
		}
		for _, a := range args[1:] {
			switch a {
			case "inet", "inet6", "netmask", "255.255.255.255", "up", "prefixlen", "128", "mtu":
				continue
			}
			if net.ParseIP(a) != nil {
				continue
			}
			if mtu, err := strconv.Atoi(a); err == nil && mtu >= 1 && mtu <= 65535 {
				continue
			}
			return errors.New("非法的 ifconfig 参数: " + a)
		}
	case "route":
		if len(args) < 2 || (args[0] != "add" && args[0] != "delete") {
			return errors.New("非法的 route 参数")
		}
		for _, a := range args[1:] {
			switch a {
			case "-inet6", "-host", "-net", "-interface":
				continue
			}
			if net.ParseIP(a) != nil || utunRe.MatchString(a) {
				continue
			}
			if _, _, err := net.ParseCIDR(a); err == nil {
				continue
			}
			return errors.New("非法的 route 参数: " + a)
		}
	case "scutil":
		if len(args) != 0 {
			return errors.New("非法的 scutil 参数")
		}
		for _, line := range strings.Split(stdin, "\n") {
			l := strings.TrimSpace(line)
			if l == "" || l == "open" || l == "close" || l == "d.init" {
				continue
			}
			if strings.HasPrefix(l, "d.add ") ||
				strings.HasPrefix(l, "set State:/Network/Service/utun") ||
				strings.HasPrefix(l, "remove State:/Network/Service/utun") {
				continue
			}
			return errors.New("非法的 scutil 指令")
		}
	case "pfctl":
		allowed := [][]string{
			{"-a", "remlink_killswitch", "-F", "all"},
			{"-a", "remlink_killswitch", "-f", "-"},
			{"-e"},
			{"-f", "/etc/pf.conf"},
		}
		ok := false
		for _, a := range allowed {
			if slices.Equal(args, a) {
				ok = true
				break
			}
		}
		if !ok {
			return errors.New("非法的 pfctl 参数")
		}
		if slices.Equal(args, allowed[1]) {
			for _, line := range strings.Split(stdin, "\n") {
				l := strings.TrimSpace(line)
				if l == "" || strings.HasPrefix(l, "pass ") || strings.HasPrefix(l, "block ") {
					continue
				}
				return errors.New("非法的 pf 规则")
			}
		}
	default:
		return errors.New("不支持的命令: " + name)
	}
	return nil
}

func ensurePFAnchor() error {
	const path = "/etc/pf.conf"
	const anchor = `anchor "remlink_killswitch"`
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取 %s 失败: %w", path, err)
	}
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "anchor ") && strings.Contains(l, "remlink_killswitch") {
			return nil
		}
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("写入 %s 失败: %w", path, err)
	}
	defer f.Close()
	if _, err := f.WriteString("\n" + anchor + "\n"); err != nil {
		return err
	}
	out, err := exec.Command("pfctl", "-f", path).CombinedOutput()
	if err != nil {
		return fmt.Errorf("重载 pf.conf 失败: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
