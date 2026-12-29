package session

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"testing"
)

const sampleProfile = `<?xml version="1.0" encoding="UTF-8"?>
<AnyConnectProfile xmlns="http://schemas.xmlsoap.org/encoding/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
    <ServerList>
        <HostEntry>
            <HostName>主服务器</HostName>
            <HostAddress>https://vpn.zh.example.com:59527</HostAddress>
        </HostEntry>
        <HostEntry>
            <HostName>备服务器</HostName>
            <HostAddress>https://vpn.example.com:59527</HostAddress>
        </HostEntry>
    </ServerList>
</AnyConnectProfile>`

func TestProfileManifestParsing(t *testing.T) {
	var dtd DTD
	data := `<?xml version="1.0" encoding="UTF-8"?>
<config-auth client="vpn" type="complete" aggregate-auth-version="2">
    <session-id>1</session-id>
    <session-token>1@abc</session-token>
    <auth id="success">
        <banner></banner>
        <message id="0" param1="" param2=""></message>
    </auth>
    <capabilities><crypto-supported>ssl-dhe</crypto-supported></capabilities>
    <config client="vpn" type="private">
        <vpn-base-config><server-cert-hash>deadbeef</server-cert-hash></vpn-base-config>
        <opaque is-for="vpn-client"></opaque>
        <vpn-profile-manifest>
            <vpn rev="1.0">
                <file type="profile" service-type="user">
                    <uri>/profile.xml</uri>
                    <hash type="sha1">abc123</hash>
                </file>
            </vpn>
        </vpn-profile-manifest>
    </config>
</config-auth>`
	if err := xml.Unmarshal([]byte(data), &dtd); err != nil {
		t.Fatal(err)
	}
	if dtd.Config.Profile.URI != "/profile.xml" || dtd.Config.Profile.Hash != "abc123" {
		t.Fatalf("profile 清单解析失败: %+v", dtd.Config.Profile)
	}
}

func TestFetchProfileHosts(t *testing.T) {
	sum := sha1.Sum([]byte(sampleProfile))
	hash := hex.EncodeToString(sum[:])
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/profile.xml" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(sampleProfile))
	}))
	defer srv.Close()

	entries, err := FetchProfileHosts(ProfileManifest{URI: "/profile.xml", Hash: hash, Host: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name != "主服务器" || entries[1].Address != "https://vpn.example.com:59527" {
		t.Fatalf("带命名空间的 profile 解析失败: %+v", entries)
	}
	if _, err := FetchProfileHosts(ProfileManifest{URI: "/profile.xml", Hash: "mismatch", Host: srv.URL}); err == nil {
		t.Fatal("哈希不一致时应拒绝")
	}
	for _, uri := range []string{"https://evil.example/profile.xml", "/../profile.xml", "//profile.xml"} {
		if _, err := FetchProfileHosts(ProfileManifest{URI: uri, Hash: hash, Host: srv.URL}); err == nil {
			t.Fatalf("不应接受 profile 地址 %s", uri)
		}
	}
}
