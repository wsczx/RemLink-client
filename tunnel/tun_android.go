//go:build android

/* SPDX-License-Identifier: MIT
 *
 * Copyright (C) 2017-2023 WireGuard LLC. All Rights Reserved.
 */

package tunnel

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"sync"

	"remlink-client/platform"
	"remlink-client/session"
	"remlink-client/utils"
)

type NativeTun struct {
	tunFile   *os.File
	events    chan Event
	errors    chan error
	closeOnce sync.Once
	mtu       int
}

func (tun *NativeTun) File() *os.File { return tun.tunFile }

func (tun *NativeTun) Events() <-chan Event { return tun.events }

func (tun *NativeTun) MTU() (int, error) { return tun.mtu, nil }

func (tun *NativeTun) Name() (string, error) { return tun.tunFile.Name(), nil }

func (tun *NativeTun) Flush() error { return nil }

func (tun *NativeTun) Read(buf []byte, offset int) (int, error) {
	select {
	case err := <-tun.errors:
		return 0, err
	default:
	}
	return tun.tunFile.Read(buf[offset:])
}

func (tun *NativeTun) Write(buf []byte, offset int) (int, error) {
	return tun.tunFile.Write(buf[offset:])
}

func (tun *NativeTun) Close() error {
	var err error
	tun.closeOnce.Do(func() {
		close(tun.events)
		err = tun.tunFile.Close()
	})
	return err
}

func CreateTUN(name string, mtu int) (Device, error) {
	return nil, errors.New("Android 的 TUN 由 VpnService 创建，需通过 CreateFromFile 传入 fd")
}

func CreateFromFile(file *os.File, mtu int) (Device, error) {
	if file == nil {
		return nil, errors.New("缺少 VpnService 提供的 TUN 文件")
	}
	return &NativeTun{
		tunFile: file,
		events:  make(chan Event, 5),
		errors:  make(chan error, 5),
		mtu:     mtu,
	}, nil
}

type androidVPNConfig struct {
	Address      string   `json:"address"`
	Mask         string   `json:"mask"`
	Address6     string   `json:"address6,omitempty"`
	MTU          int      `json:"mtu"`
	DNS          []string `json:"dns,omitempty"`
	DNS6         []string `json:"dns6,omitempty"`
	Routes       []string `json:"routes,omitempty"`
	Excludes     []string `json:"excludes,omitempty"`
	TunnelAllDNS bool     `json:"tunnel_all_dns,omitempty"`
}

func setupTUNDevice(cSess *session.ConnSession) (Device, error) {
	globalMode := len(cSess.SplitInclude) == 0 && len(cSess.SplitInclude6) == 0
	routes := make([]string, 0, len(cSess.SplitInclude)+len(cSess.SplitInclude6))
	for _, r := range cSess.SplitInclude {
		if cidr := utils.IPMaskToCIDR(r); cidr != "" {
			routes = append(routes, cidr)
		}
	}
	if globalMode && len(routes) == 0 {
		routes = append(routes, "0.0.0.0/0")
	}
	for _, r := range cSess.SplitInclude6 {
		routes = append(routes, r)
	}
	if cSess.VPNAddress6 != "" && globalMode && len(cSess.SplitInclude6) == 0 {
		routes = append(routes, "::/0")
	}
	excludes := make([]string, 0, len(cSess.SplitExclude)+len(cSess.SplitExclude6))
	for _, r := range cSess.SplitExclude {
		if cidr := utils.IPMaskToCIDR(r); cidr != "" {
			excludes = append(excludes, cidr)
		}
	}
	excludes = append(excludes, cSess.SplitExclude6...)
	if cidr, err := localNetworkCIDR(); err == nil {
		excludes = append(excludes, cidr)
	}

	cfg := androidVPNConfig{
		Address:      cSess.VPNAddress,
		Mask:         cSess.VPNMask,
		Address6:     cSess.VPNAddress6,
		MTU:          cSess.MTU,
		DNS:          cSess.DNS,
		DNS6:         cSess.DNS6,
		Routes:       routes,
		Excludes:     excludes,
		TunnelAllDNS: cSess.TunnelAllDNS || globalMode,
	}
	if !cfg.TunnelAllDNS && len(cSess.SplitDNS) == 0 {
		cfg.DNS = nil
		cfg.DNS6 = nil
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	fd, err := platform.OpenVPN(string(data))
	if err != nil {
		return nil, err
	}
	return CreateFromFile(os.NewFile(uintptr(fd), "remlink-tun"), cSess.MTU)
}

func localNetworkCIDR() (string, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()
	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || addr.IP == nil {
		return "", errors.New("无本地 IPv4 地址")
	}
	ip := addr.IP.To4()
	if ip == nil {
		return "", errors.New("无本地 IPv4 地址")
	}
	return ip.String() + "/32", nil
}
