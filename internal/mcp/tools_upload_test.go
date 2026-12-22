package mcp

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestCoverCropRect(t *testing.T) {
	cases := []struct {
		name string
		in   image.Rectangle
		want image.Rectangle
	}{
		{"方图裁左右", image.Rect(0, 0, 5000, 5000), image.Rect(598, 0, 4402, 5000)},
		{"宽图裁左右", image.Rect(0, 0, 800, 500), image.Rect(210, 0, 590, 500)},
		{"高图裁上下", image.Rect(0, 0, 350, 1000), image.Rect(0, 270, 350, 730)},
		{"比例恰好不裁", image.Rect(0, 0, 700, 920), image.Rect(0, 0, 700, 920)},
		{"Min 非零", image.Rect(100, 50, 1100, 1050), image.Rect(220, 50, 980, 1050)},
		{"小图仍按比例裁", image.Rect(0, 0, 200, 200), image.Rect(24, 0, 176, 200)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := coverCropRect(c.in)
			if got != c.want {
				t.Fatalf("coverCropRect(%v) = %v, want %v", c.in, got, c.want)
			}
			if !got.In(c.in) {
				t.Fatalf("裁剪区域 %v 超出原图 %v", got, c.in)
			}
		})
	}
}

func TestNormalizeCoverFit(t *testing.T) {
	cases := []struct {
		purpose, in, want string
		wantErr           bool
	}{
		{uploadPurposeCover, "", coverFitContain, false},
		{uploadPurposeCover, " Contain ", coverFitContain, false},
		{uploadPurposeCover, "cover", coverFitCover, false},
		{uploadPurposeCover, "stretch", "", true},
		{uploadPurposeDocument, "", "", false},
		{uploadPurposeDocument, "contain", "", true},
	}
	for _, c := range cases {
		got, err := normalizeCoverFit(c.purpose, c.in)
		if (err != nil) != c.wantErr || got != c.want {
			t.Fatalf("normalizeCoverFit(%q, %q) = %q, %v; want %q, err=%v", c.purpose, c.in, got, err, c.want, c.wantErr)
		}
	}
}

func TestContainSize(t *testing.T) {
	cases := []struct{ w, h, ww, wh int }{
		{5000, 5000, 350, 350},
		{800, 300, 350, 131},
		{300, 1000, 138, 460},
		{700, 920, 350, 460},
		{100, 100, 350, 350},
		{10000, 1, 350, 1},
	}
	for _, c := range cases {
		w, h := containSize(c.w, c.h)
		if w != c.ww || h != c.wh {
			t.Fatalf("containSize(%d, %d) = %dx%d, want %dx%d", c.w, c.h, w, h, c.ww, c.wh)
		}
	}
}

func TestRenderCover_Contain(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 200, 200))
	draw.Draw(src, src.Bounds(), image.NewUniform(color.NRGBA{R: 255, A: 255}), image.Point{}, draw.Src)

	png := renderCover(src, coverFitContain, ".png")
	if b := png.Bounds(); b.Dx() != coverWidth || b.Dy() != coverHeight {
		t.Fatalf("尺寸 = %v", b)
	}
	if _, _, _, a := png.At(175, 5).RGBA(); a != 0 {
		t.Fatalf("PNG 留白应透明，alpha=%d", a)
	}
	if r, _, _, a := png.At(175, 230).RGBA(); r>>8 != 255 || a>>8 != 255 {
		t.Fatalf("PNG 中部应为原图红色")
	}

	jpg := renderCover(src, coverFitContain, ".jpg")
	if r, g, _, a := jpg.At(175, 5).RGBA(); r>>8 != 255 || g>>8 != 0 || a>>8 != 255 {
		t.Fatalf("JPEG 留白应为边缘平均色（红），got r=%d g=%d a=%d", r>>8, g>>8, a>>8)
	}
}

func TestEdgeAverageColor_TransparentOverWhite(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	r, g, b, a := edgeAverageColor(src).RGBA()
	if r>>8 != 255 || g>>8 != 255 || b>>8 != 255 || a>>8 != 255 {
		t.Fatalf("全透明边缘应合成为白色，got %d %d %d %d", r>>8, g>>8, b>>8, a>>8)
	}
}

func TestRenderCover_Cover(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 800, 300))
	got := renderCover(src, coverFitCover, ".png")
	if b := got.Bounds(); b.Dx() != coverWidth || b.Dy() != coverHeight {
		t.Fatalf("尺寸 = %v", b)
	}
}

func TestCropCover_Paletted(t *testing.T) {
	img := image.NewPaletted(image.Rect(0, 0, 400, 200), color.Palette{color.White, color.Black})
	got := cropCover(img)
	if b := got.Bounds(); b.Dx() != 152 || b.Dy() != 200 {
		t.Fatalf("调色板图裁剪后尺寸 = %dx%d, want 152x200", b.Dx(), b.Dy())
	}
}
