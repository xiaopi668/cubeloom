package neteasex19

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// failingTransport 让网络请求立刻失败，测试不碰真实网关。
type failingTransport struct{ err error }

func (f failingTransport) RoundTrip(*http.Request) (*http.Response, error) { return nil, f.err }

func TestPeCoreCandidatesOverride(t *testing.T) {
	t.Setenv("FB_PE_CORE", "https://g79obtcore.minecraft.cn/")
	got := peCoreCandidates(context.Background(), http.DefaultClient)
	if len(got) != 1 || got[0] != "https://g79obtcore.minecraft.cn" {
		t.Fatalf("FB_PE_CORE 覆盖失效: %#v", got)
	}
}

// 8443 在部分网络会被 TLS 层断开，所以默认先试 443，再回落到服务器列表里的 :8443。
func TestPeCoreCandidatesOrder(t *testing.T) {
	t.Setenv("FB_PE_CORE", "")
	// 服务器列表拿不到（离线）时应退回 peCoreFallback
	client := &http.Client{Transport: failingTransport{err: errors.New("offline")}}
	got := peCoreCandidates(context.Background(), client)
	want := []string{peCoreWebFallback, peCoreFallback}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("候选顺序不对: got %#v want %#v", got, want)
	}
}

func TestPeTransportErrorHints(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"eof", io.EOF, "TLS 握手"},
		{"unexpected-eof", io.ErrUnexpectedEOF, "TLS 握手"},
		{"refused", errors.New("dial tcp 1.2.3.4:8443: connect: connection refused"), "端口被拒绝"},
		{"timeout", errors.New("context deadline exceeded"), "连接超时"},
		{"dns", errors.New("dial tcp: lookup g79obtcore.minecraft.cn: no such host"), "DNS 解析失败"},
	}
	for _, c := range cases {
		got := peTransportError("https://g79obtcore.minecraft.cn:8443", c.err).Error()
		if !strings.Contains(got, c.want) {
			t.Fatalf("%s: 期望包含 %q，实际 %q", c.name, c.want, got)
		}
		if !strings.Contains(got, "g79obtcore.minecraft.cn:8443") {
			t.Fatalf("%s: 错误里要带出目标地址，实际 %q", c.name, got)
		}
	}
}
