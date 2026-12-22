package mcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.itopcms.com/astrueus/doc/internal/errs"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func wantBizCode(t *testing.T, err error, code int) {
	t.Helper()
	b, ok := errs.AsBiz(err)
	if !ok {
		t.Fatalf("want biz error %d, got %v", code, err)
	}
	if b.Code != code {
		t.Fatalf("want code %d, got %d (%s)", code, b.Code, b.Msg)
	}
}

func TestIsPublicIP(t *testing.T) {
	blocked := []string{"127.0.0.1", "10.0.0.1", "172.16.5.4", "192.168.1.1", "169.254.169.254", "0.0.0.0", "100.64.0.1", "::1", "fc00::1", "fe80::1"}
	for _, s := range blocked {
		if isPublicIP(net.ParseIP(s)) {
			t.Errorf("%s should be blocked", s)
		}
	}
	for _, s := range []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111"} {
		if !isPublicIP(net.ParseIP(s)) {
			t.Errorf("%s should be public", s)
		}
	}
}

func TestFetchPublicImageRejectsPrivate(t *testing.T) {
	for _, u := range []string{
		"http://127.0.0.1/a.png",
		"http://10.0.0.1/a.png",
		"http://169.254.169.254/latest/meta-data",
		"http://localhost/a.png",
		"ftp://example.com/a.png",
		"file:///etc/passwd",
	} {
		_, err := fetchPublicImage(context.Background(), u)
		wantBizCode(t, err, errs.CodeInvalidParam)
	}
}

func TestFetchPublicImageRejectsLocalServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(testPNG(t))
	}))
	defer srv.Close()
	_, err := fetchPublicImage(context.Background(), srv.URL+"/a.png")
	wantBizCode(t, err, errs.CodeInvalidParam)
}

func TestDetectImageExt(t *testing.T) {
	ext, err := detectImageExt(testPNG(t))
	if err != nil || ext != ".png" {
		t.Fatalf("png: ext=%q err=%v", ext, err)
	}
	_, err = detectImageExt([]byte("<svg xmlns='http://www.w3.org/2000/svg'></svg>"))
	wantBizCode(t, err, errs.CodeInvalidParam)
	_, err = detectImageExt([]byte{0x01, 0x02, 0x03, 0x04, 0x05})
	wantBizCode(t, err, errs.CodeInvalidParam)
}

func TestLoadUploadImageBase64(t *testing.T) {
	raw := testPNG(t)
	b64 := base64.StdEncoding.EncodeToString(raw)

	data, ext, name, err := loadUploadImage(context.Background(), "", "data:image/png;base64,"+b64, "../demo.jpg")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !bytes.Equal(data, raw) || ext != ".png" || name != "demo.png" {
		t.Fatalf("ext=%q name=%q len=%d", ext, name, len(data))
	}

	_, _, _, err = loadUploadImage(context.Background(), "", b64, "")
	wantBizCode(t, err, errs.CodeInvalidParam)

	_, _, _, err = loadUploadImage(context.Background(), "https://example.com/a.png", b64, "a.png")
	wantBizCode(t, err, errs.CodeInvalidParam)

	_, _, _, err = loadUploadImage(context.Background(), "", "", "")
	wantBizCode(t, err, errs.CodeInvalidParam)

	_, _, _, err = loadUploadImage(context.Background(), "", "!!!not-base64!!!", "a.png")
	wantBizCode(t, err, errs.CodeInvalidParam)
}

func TestLoadUploadImageTooLarge(t *testing.T) {
	big := append(testPNG(t), bytes.Repeat([]byte{0}, mcpImageMaxBytes)...)
	b64 := base64.StdEncoding.EncodeToString(big)
	_, _, _, err := loadUploadImage(context.Background(), "", b64, "big.png")
	wantBizCode(t, err, errs.CodeInvalidParam)
}

func TestNormalizeImageName(t *testing.T) {
	cases := map[string]string{
		"photo.jpeg":             "photo.jpg",
		"":                       "image.jpg",
		"C:\\tmp\\shot.png":      "shot.jpg",
		"/a/b/../c/图示.gif":       "图示.jpg",
		strings.Repeat("x", 300): strings.Repeat("x", 100) + ".jpg",
	}
	for in, want := range cases {
		if got := normalizeImageName(in, ".jpg"); got != want {
			t.Errorf("normalizeImageName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPeekRequestBody(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("12345"))
	body, err := peekRequestBody(r, 5)
	if err != nil || string(body) != "12345" {
		t.Fatalf("exact: body=%q err=%v", body, err)
	}
	r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader("123456"))
	if _, err := peekRequestBody(r, 5); err != errBodyTooLarge {
		t.Fatalf("over: err=%v", err)
	}
}
