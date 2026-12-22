package mcpdto

type UploadAssetIn struct {
	BookID        int    `json:"book_id,omitempty" jsonschema:"项目 ID（与 book_identify 二选一）"`
	BookIdentify  string `json:"book_identify,omitempty" jsonschema:"项目 identify"`
	Purpose       string `json:"purpose" jsonschema:"document（正文图）或 cover（封面）"`
	URL           string `json:"url,omitempty" jsonschema:"公网图片地址，与 content_base64 二选一；服务端下载后保存"`
	ContentBase64 string `json:"content_base64,omitempty" jsonschema:"图片 Base64，可带 data:image/...;base64, 前缀，与 url 二选一"`
	Filename      string `json:"filename,omitempty" jsonschema:"文件名；content_base64 时必填，类型以文件头为准"`
	DocumentID    int    `json:"document_id,omitempty" jsonschema:"仅 purpose=document 可选，须属于该项目"`
	Alt           string `json:"alt,omitempty" jsonschema:"说明文字，原样回传，便于写 Markdown"`
	Fit           string `json:"fit,omitempty" jsonschema:"仅 purpose=cover：contain（缺省，完整保留并留白）或 cover（居中裁剪铺满）"`
}

type UploadAssetOut struct {
	Purpose      string `json:"purpose"`
	URL          string `json:"url"`
	Cover        string `json:"cover,omitempty"`
	AttachmentID int    `json:"attachment_id,omitempty"`
	BookID       int    `json:"book_id"`
	BookIdentify string `json:"book_identify"`
	DocumentID   int    `json:"document_id,omitempty"`
	Alt          string `json:"alt,omitempty"`
	SourceURL    string `json:"source_url,omitempty"`
	Fit          string `json:"fit,omitempty"`
}
