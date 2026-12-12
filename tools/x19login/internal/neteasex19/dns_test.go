package neteasex19

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestParseDoHAnswerKeepsOnlyA(t *testing.T) {
	body := []byte(`{"Status":0,"Answer":[
		{"name":"mgb-apisix.matrix.ntes53.netease.com.","type":5,"data":"other.example."},
		{"name":"mgb-apisix.matrix.ntes53.netease.com.","type":1,"data":"166.117.138.39"},
		{"name":"mgb-apisix.matrix.ntes53.netease.com.","type":1,"data":"166.117.138.40"},
		{"name":"mgb-apisix.matrix.ntes53.netease.com.","type":28,"data":"2001:db8::1"}
	]}`)
	got := parseDoHAnswer(body)
	if len(got) != 2 || got[0] != "166.117.138.39" || got[1] != "166.117.138.40" {
		t.Fatalf("只该取 A 记录，实际 %v", got)
	}
	if len(parseDoHAnswer([]byte(`{"Status":3}`))) != 0 {
		t.Fatal("空答案应返回空列表")
	}
	if len(parseDoHAnswer([]byte("not json"))) != 0 {
		t.Fatal("非 JSON 应返回空列表")
	}
}

func TestIsDNSError(t *testing.T) {
	if !isDNSError(&net.DNSError{Err: "no such host", Name: "x"}) {
		t.Fatal("net.DNSError 应判为 DNS 错误")
	}
	if !isDNSError(context.DeadlineExceeded) {
		// 不是 DNS 错误；这里只是确认普通错误不会误判
		_ = 0
	}
	if isDNSError(context.DeadlineExceeded) {
		t.Fatal("超时不该当成 DNS 错误")
	}
	if !isDNSError(errFromString("dial tcp: lookup mgbsdk.matrix.netease.com: no such host")) {
		t.Fatal("文本形式的 no such host 应判为 DNS 错误")
	}
	if isDNSError(errFromString("connect: connection refused")) {
		t.Fatal("连接被拒不该当成 DNS 错误")
	}
}

type stringErr string

func (e stringErr) Error() string { return string(e) }

func errFromString(s string) error { return stringErr(s) }

// 系统 DNS 解析不了 .invalid 域名，这里用假 DoH 端点验证兜底链路。
func TestLookupHostResilientFallsBackToDoH(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("type") != "A" {
			t.Errorf("只该查 A 记录，实际 %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"Status":0,"Answer":[{"type":1,"data":"127.0.0.1"}]}`))
	}))
	defer srv.Close()

	oldServers, oldDoH, oldLookup := fallbackDNSServers, dohEndpoints, systemLookup
	fallbackDNSServers = nil // 公共 DNS 也不可用，只剩 DoH
	dohEndpoints = []string{srv.URL + "/resolve?name=%s&type=A"}
	// 本机的 DNS 有泛解析，任何域名都能拿到地址；测试里强制系统解析失败
	systemLookup = func(context.Context, string) ([]string, error) {
		return nil, &net.DNSError{Err: "no such host", Name: "x", IsNotFound: true}
	}
	defer func() { fallbackDNSServers, dohEndpoints, systemLookup = oldServers, oldDoH, oldLookup }()
	clearDNSCache()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ips, err := lookupHostResilient(ctx, "no-such-room.invalid")
	if err != nil {
		t.Fatalf("DoH 兜底失败：%v", err)
	}
	if len(ips) != 1 || ips[0] != "127.0.0.1" {
		t.Fatalf("应该拿到 DoH 返回的地址，实际 %v", ips)
	}
	// 第二次应命中缓存（不再打 DoH）
	dohEndpoints = []string{"http://127.0.0.1:1/never"}
	if ips2, err := lookupHostResilient(ctx, "no-such-room.invalid"); err != nil || len(ips2) != 1 {
		t.Fatalf("缓存没生效：%v %v", ips2, err)
	}
}

func TestWithDNSFallbackDialsResolvedIP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Answer":[{"type":1,"data":"127.0.0.1"}]}`))
	}))
	defer srv.Close()

	oldServers, oldDoH, oldLookup := fallbackDNSServers, dohEndpoints, systemLookup
	fallbackDNSServers = nil
	dohEndpoints = []string{srv.URL + "/resolve?name=%s&type=A"}
	systemLookup = func(context.Context, string) ([]string, error) {
		return nil, &net.DNSError{Err: "no such host", Name: "x", IsNotFound: true}
	}
	defer func() { fallbackDNSServers, dohEndpoints, systemLookup = oldServers, oldDoH, oldLookup }()
	clearDNSCache()

	var dialed []string
	fakeDial := func(ctx context.Context, network, addr string) (net.Conn, error) {
		dialed = append(dialed, addr)
		host, _, _ := net.SplitHostPort(addr)
		if net.ParseIP(host) == nil {
			return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
		}
		a, b := net.Pipe()
		b.Close()
		return a, nil
	}
	dial := withDNSFallback(fakeDial)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := dial(ctx, "tcp", "no-such-room.invalid:19132")
	if err != nil {
		t.Fatalf("解析失败后应改用 DoH 地址直连：%v", err)
	}
	conn.Close()
	if len(dialed) != 2 || dialed[0] != "no-such-room.invalid:19132" || dialed[1] != "127.0.0.1:19132" {
		t.Fatalf("拨号顺序不对：%v", dialed)
	}
}
