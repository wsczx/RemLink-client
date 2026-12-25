package base

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCredentialsRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())

	server := "https://vpn.example.com"
	want := SavedCredentials{Group: "研发", Username: "alice", Password: "s3cr3t-pwd"}
	if err := SaveCredentials(server, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadCredentials(server)
	if err != nil {
		t.Fatal(err)
	}
	if *got != want {
		t.Fatalf("got %+v, want %+v", *got, want)
	}

	p, err := credPath()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), want.Password) || strings.Contains(string(data), want.Username) {
		t.Fatal("凭据文件含明文")
	}

	if err := ClearCredentials(server); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCredentials(server); err == nil {
		t.Fatal("清除后仍可读到凭据")
	}

	if err := SaveCredentials(server, want); err != nil {
		t.Fatal(err)
	}
	if err := ClearAllCredentials(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(p)); err != nil {
		t.Fatal(err)
	}
	if err := ClearAllCredentials(); err != nil {
		t.Fatal(err)
	}
}

func TestListCredentials(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())

	if err := SaveCredentials("https://b.example.com", SavedCredentials{Group: "运维", Username: "bob", Password: "p1"}); err != nil {
		t.Fatal(err)
	}
	if err := SaveCredentials("https://a.example.com", SavedCredentials{Group: "研发", Username: "alice", Password: "p2"}); err != nil {
		t.Fatal(err)
	}
	list, err := ListCredentials()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Server != "https://a.example.com" || list[1].Username != "bob" {
		t.Fatalf("unexpected list: %+v", list)
	}
	if err := ClearCredentials("https://a.example.com"); err != nil {
		t.Fatal(err)
	}
	list, err = ListCredentials()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Server != "https://b.example.com" {
		t.Fatalf("unexpected list after clear: %+v", list)
	}
}
