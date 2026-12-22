package mcp

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"git.itopcms.com/astrueus/doc/internal/config"
	"git.itopcms.com/astrueus/doc/internal/dto/mcpdto"
	"git.itopcms.com/astrueus/doc/internal/errs"
	"git.itopcms.com/astrueus/doc/internal/model"
	"git.itopcms.com/astrueus/doc/pkg/cryptil"
	"git.itopcms.com/astrueus/doc/pkg/graphics"
	"github.com/beego/beego/v2/core/logs"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	uploadPurposeDocument = "document"
	uploadPurposeCover    = "cover"

	// coverMaxPixels 限制封面解码像素数，防止小文件解码出超大图耗尽内存。
	coverMaxPixels = 40_000_000

	coverWidth  = 350
	coverHeight = 460

	coverFitContain = "contain"
	coverFitCover   = "cover"
)

type uploadTarget struct {
	member    *model.Member
	bookID    int
	identify  string
	in        mcpdto.UploadAssetIn
	data      []byte
	ext       string
	name      string
	sourceURL string
	fit       string
}

func handleUploadAsset(ctx context.Context, _ *sdkmcp.CallToolRequest, in mcpdto.UploadAssetIn) (*sdkmcp.CallToolResult, mcpdto.UploadAssetOut, error) {
	m := memberFromCtx(ctx)
	if m == nil {
		return toolBizErrorOut[mcpdto.UploadAssetOut](errs.New(errs.CodeUnauthorized, "unauthorized"))
	}
	purpose := strings.TrimSpace(in.Purpose)
	if purpose != uploadPurposeDocument && purpose != uploadPurposeCover {
		return toolBizErrorOut[mcpdto.UploadAssetOut](errs.New(errs.CodeInvalidParam, "purpose must be document or cover"))
	}
	if purpose == uploadPurposeCover && in.DocumentID > 0 {
		return toolBizErrorOut[mcpdto.UploadAssetOut](errs.New(errs.CodeInvalidParam, "document_id only applies to purpose=document"))
	}
	fit, err := normalizeCoverFit(purpose, in.Fit)
	if err != nil {
		return toolBizErrorOut[mcpdto.UploadAssetOut](err)
	}

	bookID, identify, err := resolveBookID(ctx, m, in.BookID, strings.TrimSpace(in.BookIdentify))
	if err != nil {
		return toolBizErrorOut[mcpdto.UploadAssetOut](err)
	}
	if purpose == uploadPurposeDocument {
		err = ensureWritable(ctx, m, bookID)
	} else {
		err = ensureBookMetaWritable(ctx, m, bookID, false)
	}
	if err != nil {
		return toolBizErrorOut[mcpdto.UploadAssetOut](err)
	}

	if purpose == uploadPurposeDocument && in.DocumentID > 0 {
		doc, err := documentRepo().Find(ctx, in.DocumentID)
		if err != nil || doc == nil {
			return toolBizErrorOut[mcpdto.UploadAssetOut](errs.Wrap(errs.CodeNotFound, "document not found", err))
		}
		if doc.BookId != bookID {
			return toolBizErrorOut[mcpdto.UploadAssetOut](errs.New(errs.CodeInvalidParam, "document does not belong to book"))
		}
	}

	data, ext, name, err := loadUploadImage(ctx, in.URL, in.ContentBase64, in.Filename)
	if err != nil {
		return toolBizErrorOut[mcpdto.UploadAssetOut](err)
	}

	t := &uploadTarget{
		member:   m,
		bookID:   bookID,
		identify: identify,
		in:       in,
		data:     data,
		ext:      ext,
		name:     name,
		fit:      fit,
	}
	if strings.TrimSpace(in.URL) != "" {
		t.sourceURL = strings.TrimSpace(in.URL)
	}

	var out mcpdto.UploadAssetOut
	if purpose == uploadPurposeDocument {
		out, err = saveDocumentImage(ctx, t)
	} else {
		out, err = saveBookCover(ctx, t)
	}
	if err != nil {
		return toolBizErrorOut[mcpdto.UploadAssetOut](err)
	}
	return nil, out, nil
}

// saveDocumentImage 路径与 HttpPath 对齐 Web /api/upload 的图片分支，并登记附件。
func saveDocumentImage(ctx context.Context, t *uploadTarget) (mcpdto.UploadAssetOut, error) {
	fileName := "m_" + cryptil.UniqueId() + "_r" + t.ext
	filePath := filepath.Join(config.WorkingDirectory, "uploads", t.identify, "images", fileName)
	if err := os.MkdirAll(filepath.Dir(filePath), os.ModePerm); err != nil {
		return mcpdto.UploadAssetOut{}, errs.Wrap(errs.CodeInternal, "create upload dir failed", err)
	}
	if err := os.WriteFile(filePath, t.data, 0644); err != nil {
		return mcpdto.UploadAssetOut{}, errs.Wrap(errs.CodeInternal, "save image failed", err)
	}

	relPath := strings.TrimPrefix(filePath, config.WorkingDirectory)
	httpPath := config.URLForWithCdnImage(siteRelativeURL(relPath))

	attachment := model.NewAttachment()
	attachment.BookId = t.bookID
	attachment.DocumentId = t.in.DocumentID
	attachment.FileName = t.name
	attachment.FilePath = relPath
	attachment.FileSize = float64(len(t.data))
	attachment.FileExt = t.ext
	attachment.HttpPath = httpPath
	attachment.CreateAt = t.member.MemberId

	if err := attachmentRepo().Insert(ctx, attachment); err != nil {
		_ = os.Remove(filePath)
		return mcpdto.UploadAssetOut{}, errs.Wrap(errs.CodeInternal, "save attachment failed", err)
	}

	return mcpdto.UploadAssetOut{
		Purpose:      uploadPurposeDocument,
		URL:          httpPath,
		AttachmentID: attachment.AttachmentId,
		BookID:       t.bookID,
		BookIdentify: t.identify,
		DocumentID:   t.in.DocumentID,
		Alt:          uploadAlt(t),
		SourceURL:    t.sourceURL,
	}, nil
}

// saveBookCover 按 fit 处理成 350×460，落到 uploads/{YYYYMM}/，只更新 cover 列。
func saveBookCover(ctx context.Context, t *uploadTarget) (mcpdto.UploadAssetOut, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(t.data))
	if err != nil {
		return mcpdto.UploadAssetOut{}, errs.Wrap(errs.CodeInvalidParam, "decode image failed", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > coverMaxPixels {
		return mcpdto.UploadAssetOut{}, errs.New(errs.CodeInvalidParam, "image dimensions too large")
	}
	img, _, err := image.Decode(bytes.NewReader(t.data))
	if err != nil {
		return mcpdto.UploadAssetOut{}, errs.Wrap(errs.CodeInvalidParam, "decode image failed", err)
	}

	book, err := bookRepo().Find(ctx, t.bookID)
	if err != nil {
		return mcpdto.UploadAssetOut{}, errs.Wrap(errs.CodeNotFound, "book not found", err)
	}

	fileName := "cover_" + strconv.FormatInt(time.Now().UnixNano(), 16) + "_small" + t.ext
	filePath := filepath.Join(config.WorkingDirectory, "uploads", time.Now().Format("200601"), fileName)
	if err := graphics.SaveImage(filePath, renderCover(img, t.fit, t.ext)); err != nil {
		_ = os.Remove(filePath)
		return mcpdto.UploadAssetOut{}, errs.Wrap(errs.CodeInternal, "save cover failed", err)
	}

	oldCover := book.Cover
	book.Cover = config.URLForWithCdnImage(siteRelativeURL(strings.TrimPrefix(filePath, config.WorkingDirectory)))
	if err := bookRepo().Update(ctx, book, "cover"); err != nil {
		_ = os.Remove(filePath)
		return mcpdto.UploadAssetOut{}, errs.Wrap(errs.CodeInternal, "update book cover failed", err)
	}
	removeOldCover(ctx, oldCover, book.BookId)
	logs.Info("MCP 上传项目封面 member_id=%d book_id=%d cover=%s", t.member.MemberId, book.BookId, book.Cover)

	return mcpdto.UploadAssetOut{
		Purpose:      uploadPurposeCover,
		URL:          book.Cover,
		Cover:        book.Cover,
		BookID:       book.BookId,
		BookIdentify: book.Identify,
		Alt:          uploadAlt(t),
		SourceURL:    t.sourceURL,
		Fit:          t.fit,
	}, nil
}

// normalizeCoverFit 校验 fit：仅 purpose=cover 可传，缺省 contain。
func normalizeCoverFit(purpose, fit string) (string, error) {
	fit = strings.ToLower(strings.TrimSpace(fit))
	if purpose != uploadPurposeCover {
		if fit != "" {
			return "", errs.New(errs.CodeInvalidParam, "fit only applies to purpose=cover")
		}
		return "", nil
	}
	switch fit {
	case "":
		return coverFitContain, nil
	case coverFitContain, coverFitCover:
		return fit, nil
	}
	return "", errs.New(errs.CodeInvalidParam, "fit must be contain or cover")
}

// renderCover 生成 350×460 封面：cover 居中裁剪铺满，contain 等比缩放后居中留白。
func renderCover(img image.Image, fit, ext string) image.Image {
	if fit == coverFitCover {
		return graphics.ImageResize(cropCover(img), coverWidth, coverHeight)
	}
	return containCover(img, coverPadColor(img, ext))
}

// containSize 返回 w×h 等比缩放到 coverWidth×coverHeight 以内的最大尺寸。
func containSize(w, h int) (int, int) {
	if w*coverHeight > h*coverWidth {
		return coverWidth, max(1, h*coverWidth/w)
	}
	return max(1, w*coverHeight/h), coverHeight
}

func containCover(img image.Image, bg color.Color) image.Image {
	w, h := containSize(img.Bounds().Dx(), img.Bounds().Dy())
	scaled := graphics.ImageResize(img, w, h)
	dst := image.NewNRGBA(image.Rect(0, 0, coverWidth, coverHeight))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	off := image.Pt((coverWidth-w)/2, (coverHeight-h)/2)
	draw.Draw(dst, image.Rectangle{Min: off, Max: off.Add(image.Pt(w, h))}, scaled, scaled.Bounds().Min, draw.Over)
	return dst
}

// coverPadColor 选留白色：PNG 用透明；JPEG 不支持透明，GIF 编码会量化掉透明，改用边缘平均色。
func coverPadColor(img image.Image, ext string) color.Color {
	if strings.EqualFold(ext, ".png") {
		return color.Transparent
	}
	return edgeAverageColor(img)
}

// edgeAverageColor 返回四周边缘像素的平均色；半透明像素按白底合成。
func edgeAverageColor(img image.Image) color.Color {
	b := img.Bounds()
	var sr, sg, sb, sa, n uint64
	add := func(x, y int) {
		r, g, bl, a := img.At(x, y).RGBA()
		sr, sg, sb, sa = sr+uint64(r), sg+uint64(g), sb+uint64(bl), sa+uint64(a)
		n++
	}
	for x := b.Min.X; x < b.Max.X; x++ {
		add(x, b.Min.Y)
		add(x, b.Max.Y-1)
	}
	for y := b.Min.Y + 1; y < b.Max.Y-1; y++ {
		add(b.Min.X, y)
		add(b.Max.X-1, y)
	}
	if n == 0 {
		return color.White
	}
	white := 0xffff - sa/n
	return color.RGBA64{
		R: uint16(sr/n + white),
		G: uint16(sg/n + white),
		B: uint16(sb/n + white),
		A: 0xffff,
	}
}

// coverCropRect 返回 b 内按 coverWidth:coverHeight 居中的最大区域。
func coverCropRect(b image.Rectangle) image.Rectangle {
	w, h := b.Dx(), b.Dy()
	if w*coverHeight > h*coverWidth {
		cw := h * coverWidth / coverHeight
		x := b.Min.X + (w-cw)/2
		return image.Rect(x, b.Min.Y, x+cw, b.Max.Y)
	}
	ch := w * coverHeight / coverWidth
	y := b.Min.Y + (h-ch)/2
	return image.Rect(b.Min.X, y, b.Max.X, y+ch)
}

// cropCover 按封面比例居中裁剪；图片类型不支持 SubImage 时原样返回。
func cropCover(img image.Image) image.Image {
	s, ok := img.(interface {
		SubImage(r image.Rectangle) image.Image
	})
	if !ok {
		return img
	}
	return s.SubImage(coverCropRect(img.Bounds()))
}

// removeOldCover 与 Web 一致：旧封面不是默认封面、且是站内 /uploads/ 相对路径时才删除。
// 带域名或 CDN 的地址不删（Web 同样删不到）；仍被其它项目引用（如 Book.Copy 的副本）或查询失败时不删。
func removeOldCover(ctx context.Context, oldCover string, bookID int) {
	if oldCover == "" || oldCover == config.GetDefaultCover() || !strings.HasPrefix(oldCover, "/uploads/") {
		return
	}
	uploadsDir := filepath.Join(config.WorkingDirectory, "uploads")
	p := filepath.Join(config.WorkingDirectory, filepath.FromSlash(oldCover))
	if !strings.HasPrefix(p, uploadsDir+string(filepath.Separator)) {
		return
	}
	n, err := bookRepo().CountOtherByCover(ctx, oldCover, bookID)
	if err != nil {
		logs.Warning("查询封面引用失败，保留旧文件 book_id=%d cover=%s: %v", bookID, oldCover, err)
		return
	}
	if n > 0 {
		return
	}
	_ = os.Remove(p)
}

func siteRelativeURL(relPath string) string {
	return "/" + strings.TrimLeft(strings.ReplaceAll(relPath, "\\", "/"), "/")
}

func uploadAlt(t *uploadTarget) string {
	if alt := strings.TrimSpace(t.in.Alt); alt != "" {
		return alt
	}
	return t.name
}
