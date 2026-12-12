package neteasex19

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// 这台机器/这部手机的 DNS 未必能解析网易的登录域名。
//
// 两个真实场景：
//  1. Android：Go 在 android/arm64 上默认走纯 Go 解析器，它只读 /etc/resolv.conf，
//     而 Android 根本没有这个文件（DNS 由 netd 管），于是所有域名都回
//     `dial tcp: lookup mgbsdk.matrix.netease.com: no such host`；
//  2. 家用路由/运营商 DNS 把 mgb-apisix.matrix.ntes53.netease.com 这个 CNAME 当不存在。
//
// 所以这里给 Transport 加一层兜底：系统解析失败时，先直连公共 DNS（UDP 53），
// 再退 DoH（TCP 443，IP 直连，不依赖 DNS 本身）。TLS 的 SNI/Host 仍然用原始域名，
// 只是把 IP 换掉，对上层完全透明。

var (
	// 公共 DNS（UDP 53）：国内优先，失败再退国际
	fallbackDNSServers = []string{
		"223.5.5.5:53",    // 阿里
		"119.29.29.29:53", // 腾讯
		"1.1.1.1:53",      // Cloudflare
		"8.8.8.8:53",      // Google
	}
	// DoH：IP 直连，不需要先解析域名
	dohEndpoints = []string{
		"https://223.5.5.5/resolve?name=%s&type=A",
		"https://1.1.1.1/dns-query?name=%s&type=A",
		"https://8.8.8.8/resolve?name=%s&type=A",
	}
)

// systemLookup 默认用系统解析器；测试里可以替换成「必定失败」。
var systemLookup = func(ctx context.Context, host string) ([]string, error) {
	return net.DefaultResolver.LookupHost(ctx, host)
}

type dnsCacheEntry struct {
	ips []string
	at  time.Time
}

var (
	dnsCacheMu sync.Mutex
	dnsCache   = map[string]dnsCacheEntry{}
)

const dnsCacheTTL = 5 * time.Minute

// fallbackResolver 用公共 DNS 做解析，绕开系统 resolv.conf。
func fallbackResolver() *net.Resolver {
	dialer := &net.Dialer{Timeout: 4 * time.Second}
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var lastErr error
			for _, srv := range fallbackDNSServers {
				conn, err := dialer.DialContext(ctx, network, srv)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			if lastErr == nil {
				lastErr = errors.New("没有可用的备用 DNS")
			}
			return nil, lastErr
		},
	}
}

// lookupHostResilient：缓存 → 系统解析 → 公共 DNS → DoH。
func lookupHostResilient(ctx context.Context, host string) ([]string, error) {
	if ip := net.ParseIP(host); ip != nil {
		return []string{host}, nil
	}
	if ips, ok := readDNSCache(host); ok {
		return ips, nil
	}
	var sysErr error
	if ips, err := systemLookup(ctx, host); err == nil && len(ips) > 0 {
		writeDNSCache(host, ips)
		return ips, nil
	} else {
		sysErr = err
	}
	if ips, err := fallbackResolver().LookupHost(ctx, host); err == nil && len(ips) > 0 {
		writeDNSCache(host, ips)
		return ips, nil
	}
	if ips, err := lookupViaDoH(ctx, host); err == nil && len(ips) > 0 {
		writeDNSCache(host, ips)
		return ips, nil
	} else if sysErr != nil {
		return nil, fmt.Errorf("解析 %s 失败（系统 DNS 与公共 DNS/DoH 都不通）：%w", host, sysErr)
	}
	return nil, fmt.Errorf("解析 %s 失败：公共 DNS 与 DoH 都没有返回地址", host)
}

func readDNSCache(host string) ([]string, bool) {
	dnsCacheMu.Lock()
	defer dnsCacheMu.Unlock()
	e, ok := dnsCache[host]
	if !ok || time.Since(e.at) > dnsCacheTTL {
		return nil, false
	}
	return e.ips, true
}

func writeDNSCache(host string, ips []string) {
	dnsCacheMu.Lock()
	defer dnsCacheMu.Unlock()
	dnsCache[host] = dnsCacheEntry{ips: ips, at: time.Now()}
}

// lookupViaDoH 走 HTTPS 上的 DNS（IP 直连，避免「DNS 挂了查 DNS」的死循环）。
func lookupViaDoH(ctx context.Context, host string) ([]string, error) {
	client := &http.Client{
		Timeout: 6 * time.Second,
		Transport: &http.Transport{
			// DoH 端点本身就是 IP，不需要再解析域名
			DisableKeepAlives: true,
		},
	}
	var lastErr error
	for _, tpl := range dohEndpoints {
		u := fmt.Sprintf(tpl, url.QueryEscape(host))
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("Accept", "application/dns-json")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, rerr := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		resp.Body.Close()
		if rerr != nil {
			lastErr = rerr
			continue
		}
		if ips := parseDoHAnswer(body); len(ips) > 0 {
			return ips, nil
		}
		lastErr = fmt.Errorf("%s 没有返回 A 记录", u)
	}
	if lastErr == nil {
		lastErr = errors.New("DoH 端点都不可用")
	}
	return nil, lastErr
}

// parseDoHAnswer 解析阿里/Cloudflare/Google 同一套 JSON 格式：{"Answer":[{"type":1,"data":"1.2.3.4"}]}
func parseDoHAnswer(body []byte) []string {
	var payload struct {
		Answer []struct {
			Type int    `json:"type"`
			Data string `json:"data"`
		} `json:"Answer"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		// 有些节点回 {"Status":0}：没有答案，不算错误
		return nil
	}
	out := make([]string, 0, len(payload.Answer))
	for _, a := range payload.Answer {
		if a.Type != 1 {
			continue // 只取 A 记录
		}
		if ip := net.ParseIP(strings.TrimSpace(a.Data)); ip != nil && ip.To4() != nil {
			out = append(out, a.Data)
		}
	}
	return out
}

// isDNSError 判断错误是不是「域名没解析出来」这一类（只有这类才值得用备用 DNS 重试）。
func isDNSError(err error) bool {
	if err == nil {
		return false
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no such host") ||
		strings.Contains(msg, "server misbehaving") ||
		strings.Contains(msg, "lookup ") ||
		strings.Contains(msg, "temporary failure in name resolution")
}

// resilientTransport 复制默认 Transport，只替换 DialContext：解析失败时换公共 DNS/DoH。
func resilientTransport() *http.Transport {
	base := http.DefaultTransport.(*http.Transport).Clone()
	if base.DialContext == nil {
		base.DialContext = (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	}
	base.DialContext = withDNSFallback(base.DialContext)
	return base
}

// withDNSFallback 包一层 DialContext：解析失败时先换成备用 DNS/DoH 拿到的 IP 再拨。
func withDNSFallback(dial func(ctx context.Context, network, addr string) (net.Conn, error)) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		conn, err := dial(ctx, network, addr)
		if err == nil || !isDNSError(err) {
			return conn, err
		}
		host, port, splitErr := net.SplitHostPort(addr)
		if splitErr != nil {
			return nil, err
		}
		ips, lookupErr := lookupHostResilient(ctx, host)
		if lookupErr != nil {
			return nil, fmt.Errorf("%w（备用 DNS：%v）", err, lookupErr)
		}
		var lastErr error
		for _, ip := range ips {
			conn, derr := dial(ctx, network, net.JoinHostPort(ip, port))
			if derr == nil {
				return conn, nil
			}
			lastErr = derr
		}
		if lastErr == nil {
			lastErr = err
		}
		return nil, lastErr
	}
}

// clearDNSCache 只给测试用：清掉域名解析缓存。
func clearDNSCache() {
	dnsCacheMu.Lock()
	defer dnsCacheMu.Unlock()
	dnsCache = map[string]dnsCacheEntry{}
}

// dnsFriendlyError 把「域名解析不出来」翻译成人能照做的提示。
// 面板里原来只显示 `dial tcp: lookup mgbsdk...: no such host`，用户完全不知道下一步做什么。
func dnsFriendlyError(err error) error {
	if err == nil || !isDNSError(err) {
		return err
	}
	return fmt.Errorf("当前网络解析不了网易登录域名（DNS 不通）：%w；换一个 Wi-Fi/移动网络，或关掉系统「私人 DNS」后重试", err)
}
