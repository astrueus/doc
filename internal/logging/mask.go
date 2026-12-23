package logging

// MaskSecret 只保留前 4 个字符，其余替换为 ***，用于日志中的 Token 等凭据。
// 空串原样返回；不足 5 个字符时整体替换为 ***。
func MaskSecret(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	if len(r) <= 4 {
		return "***"
	}
	return string(r[:4]) + "***"
}
