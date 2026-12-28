package session

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"remlink-client/base"
)

// 认证完成响应下发的 profile 清单
type ProfileManifest struct {
	URI  string `xml:"uri"`
	Hash string `xml:"hash"`
	Host string `xml:"-"` // 认证完成时的网关，避免异步拉取时读到新连接的地址
}

// profile 中的网关条目：别名为 HostName，地址为 HostAddress
type HostEntry struct {
	Name    string
	Address string
}

type anyConnectProfile struct {
	Entries []profileHostEntry `xml:"ServerList>HostEntry"`
}

type profileHostEntry struct {
	Name    string `xml:"HostName"`
	Address string `xml:"HostAddress"`
}

// 按清单拉取 profile，校验内容哈希后返回网关列表
func FetchProfileHosts(m ProfileManifest) ([]HostEntry, error) {
	if m.URI == "" {
		return nil, nil
	}
	u, err := url.Parse(m.URI)
	if err != nil || u.IsAbs() || u.Host != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("profile 地址不是本站相对路径")
	}
	p := u.Path
	if !strings.HasPrefix(p, "/") || strings.Contains(p, "..") || strings.Contains(p, "//") {
		return nil, errors.New("profile 路径不合法")
	}
	host := m.Host
	if host == "" {
		host = BaseURL()
	}
	req, err := http.NewRequest(http.MethodGet, host+p, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "remlink-client")
	resp, err := PortalPublicClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("profile 返回 " + resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
	if err != nil {
		return nil, err
	}
	if len(body) > 1<<20 {
		return nil, errors.New("profile 内容过大")
	}
	if m.Hash != "" {
		sum := sha1.Sum(body)
		if !strings.EqualFold(hex.EncodeToString(sum[:]), m.Hash) {
			return nil, errors.New("profile 内容与清单哈希不一致")
		}
	}
	var prof anyConnectProfile
	if err := xml.Unmarshal(body, &prof); err != nil {
		return nil, err
	}
	out := make([]HostEntry, 0, len(prof.Entries))
	for _, e := range prof.Entries {
		name := strings.TrimSpace(e.Name)
		addr := strings.TrimSpace(e.Address)
		if name == "" || addr == "" {
			continue
		}
		v, err := url.Parse(addr)
		if err != nil || v.Scheme != "https" || v.Host == "" || v.User != nil || v.RawQuery != "" || v.Fragment != "" {
			base.Warn("profile 网关地址不合法，已跳过: ", addr)
			continue
		}
		out = append(out, HostEntry{Name: name, Address: addr})
	}
	return out, nil
}
