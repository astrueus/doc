package mcp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"git.itopcms.com/astrueus/doc/internal/errs"
)

const (
	mcpImageMaxBytes     = 2 << 20
	mcpImageFetchTimeout = 15 * time.Second
	mcpImageMaxRedirects = 3
)

var errNonPublicAddress = errors.New("non-public address")

// blockedCIDRs 补充 net.IP 判断方法未覆盖的保留网段（CGNAT、基准测试、NAT64 等）。
var blockedCIDRs = mustParseCIDRs(
	"0.0.0.0/8",
	"100.64.0.0/10",
	"192.0.0.0/24",
	"198.18.0.0/15",
	"240.0.0.0/4",
	"64:ff9b::/96",
)

var imageHTTPClient = newImageHTTPClient()

func mustParseCIDRs(cidrs ...string) []*net.IPNet {
	out := make([]*net.IPNet, 0, len(cidrs))
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			panic(err)
		}
		out = append(out, n)
	}
	return out
}

// newImageHTTPClient 返回只允许连接公网地址的下载客户端。
// 拨号时按实际解析出的 IP 校验，防止 DNS 重绑定绕过；不走环境代理。
func newImageHTTPClient() *http.Client {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip := net.ParseIP(host)
			if ip == nil || !isPublicIP(ip) {
				return errNonPublicAddress
			}
			return nil
		},
	}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
	}
	return &http.Client{
		Timeout:   mcpImageFetchTimeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= mcpImageMaxRedirects {
				return fmt.Errorf("stopped after %d redirects", mcpImageMaxRedirects)
			}
			return assertPublicURL(req.Context(), req.URL)
		},
	}
}

func isPublicIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() {
		return false
	}
	for _, n := range blockedCIDRs {
		if n.Contains(ip) {
			return false
		}
	}
	return true
}

// assertPublicURL 校验协议为 http/https，且主机解析出的所有地址都是公网地址。
func assertPublicURL(ctx context.Context, u *url.URL) error {
	if u == nil {
		return errs.New(errs.CodeInvalidParam, "invalid url")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errs.New(errs.CodeInvalidParam, "url must be http or https")
	}
	host := u.Hostname()
	if host == "" {
		return errs.New(errs.CodeInvalidParam, "url host required")
	}
	if ip := net.ParseIP(host); ip != nil {
		if !isPublicIP(ip) {
			return errs.New(errs.CodeInvalidParam, "url host is not a public address")
		}
		return nil
	}
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(addrs) == 0 {
		return errs.Wrap(errs.CodeInvalidParam, "resolve url host failed", err)
	}
	for _, a := range addrs {
		if !isPublicIP(a.IP) {
			return errs.New(errs.CodeInvalidParam, "url host is not a public address")
		}
	}
	return nil
}

// loadUploadImage 从 url 或 content_base64 取得图片字节，按文件头识别类型。
// 返回图片数据、后缀（.png/.jpg/.gif）与用于登记的文件名。
func loadUploadImage(ctx context.Context, rawURL, b64, filename string) ([]byte, string, string, error) {
	rawURL = strings.TrimSpace(rawURL)
	b64 = strings.TrimSpace(b64)
	filename = strings.TrimSpace(filename)
	if (rawURL == "") == (b64 == "") {
		return nil, "", "", errs.New(errs.CodeInvalidParam, "provide exactly one of url or content_base64")
	}

	var (
		data []byte
		err  error
	)
	if rawURL != "" {
		data, err = fetchPublicImage(ctx, rawURL)
		if err == nil && filename == "" {
			if u, e := url.Parse(rawURL); e == nil {
				filename = path.Base(u.Path)
			}
		}
	} else {
		if filename == "" {
			return nil, "", "", errs.New(errs.CodeInvalidParam, "filename required with content_base64")
		}
		data, err = decodeImageBase64(b64)
	}
	if err != nil {
		return nil, "", "", err
	}
	if len(data) == 0 || len(data) > mcpImageMaxBytes {
		return nil, "", "", errs.New(errs.CodeInvalidParam, "image empty or exceeds 2MB")
	}
	ext, err := detectImageExt(data)
	if err != nil {
		return nil, "", "", err
	}
	return data, ext, normalizeImageName(filename, ext), nil
}

func fetchPublicImage(ctx context.Context, rawURL string) ([]byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, errs.Wrap(errs.CodeInvalidParam, "invalid url", err)
	}
	if err := assertPublicURL(ctx, u); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, errs.Wrap(errs.CodeInvalidParam, "invalid url", err)
	}
	resp, err := imageHTTPClient.Do(req)
	if err != nil {
		if errors.Is(err, errNonPublicAddress) {
			return nil, errs.Wrap(errs.CodeInvalidParam, "url host is not a public address", err)
		}
		if b, ok := errs.AsBiz(err); ok {
			return nil, b
		}
		return nil, errs.Wrap(errs.CodeInvalidParam, "download image failed", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errs.New(errs.CodeInvalidParam, fmt.Sprintf("download image failed: status %d", resp.StatusCode))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, mcpImageMaxBytes+1))
	if err != nil {
		return nil, errs.Wrap(errs.CodeInvalidParam, "download image failed", err)
	}
	if len(data) > mcpImageMaxBytes {
		return nil, errs.New(errs.CodeInvalidParam, "image empty or exceeds 2MB")
	}
	return data, nil
}

// decodeImageBase64 解码标准 Base64，允许 data:image/...;base64, 前缀与换行。
func decodeImageBase64(s string) ([]byte, error) {
	if strings.HasPrefix(strings.ToLower(s), "data:") {
		idx := strings.Index(s, ",")
		if idx < 0 {
			return nil, errs.New(errs.CodeInvalidParam, "invalid data url")
		}
		s = s[idx+1:]
	}
	s = strings.Join(strings.Fields(s), "")
	if base64.StdEncoding.DecodedLen(len(s)) > mcpImageMaxBytes+3 {
		return nil, errs.New(errs.CodeInvalidParam, "image empty or exceeds 2MB")
	}
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, errs.Wrap(errs.CodeInvalidParam, "invalid content_base64", err)
	}
	return data, nil
}

// detectImageExt 按文件头识别图片类型，不信任 Content-Type 与 URL 后缀。
func detectImageExt(data []byte) (string, error) {
	switch http.DetectContentType(data) {
	case "image/png":
		return ".png", nil
	case "image/jpeg":
		return ".jpg", nil
	case "image/gif":
		return ".gif", nil
	default:
		return "", errs.New(errs.CodeInvalidParam, "unsupported image type: only png/jpeg/gif")
	}
}

// normalizeImageName 去掉目录部分，并把后缀换成实际识别出的类型。
func normalizeImageName(name, ext string) string {
	name = filepath.Base(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/"))
	base := strings.TrimSuffix(name, filepath.Ext(name))
	if base == "" || base == "." || base == "/" {
		base = "image"
	}
	if len([]rune(base)) > 100 {
		base = string([]rune(base)[:100])
	}
	return base + ext
}
