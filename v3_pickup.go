package AossGoSdk

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

// V3 取件码本地算法（与 AossTGW app/v3/file/delivery.go 严格对齐）：
//
//	sign = md5(fmt.Sprintf("%d|%s|%s", end, md5, secret))
//	code = base64url(end|md5|sign)
//	url  = {baseUrl}/file/{code}{.ext}
//
// 仅用于「取数据」：客户端凭文件 md5 + 项目 V3 secret 在本地直接拼出临时地址，
// 不必再请求 /v3/file/token/temp_url 或 md5_batch 换取 URL。图片请求到达 Nginx 后，
// auth_request 会调用 AossTGW /v3/file/delivery/check 校验签名、过期时间、
// Bucket 的 file_max_ttl 与软删状态，再由 Nginx 交付真实 path。
//
// 上传 token 不适用本算法，仍必须通过 GetUploadToken / GetUploadUrl 由服务端签发。
// secret 同时是 V3 信封鉴权密钥，下发前请确认可接受「整枚 secret 轮换」的失效粒度。
var (
	v3PickupMD5Pattern = regexp.MustCompile(`^[0-9a-f]{32}$`)
	v3PickupExtPattern = regexp.MustCompile(`^\.[A-Za-z0-9]{1,10}$`)
	// 与 AossTGW app/v3/file/delivery.go 的 unsafeURLExtensions 保持一致，
	// 避免本地拼出会被服务端 403 拒绝的高危后缀。
	v3PickupUnsafeExts = map[string]bool{
		"svg": true, "svgz": true, "html": true, "htm": true, "xhtml": true, "shtml": true,
		"php": true, "php3": true, "php4": true, "php5": true, "php7": true, "php8": true, "phtml": true, "phps": true,
		"js": true, "mjs": true, "cjs": true, "jsx": true, "ts": true, "tsx": true, "vbs": true, "vba": true,
		"jsp": true, "jspx": true, "asp": true, "aspx": true, "asa": true, "cer": true, "cgi": true, "fcgi": true,
		"pl": true, "py": true, "rb": true, "sh": true, "bash": true, "zsh": true, "bat": true, "cmd": true, "ps1": true,
		"exe": true, "msi": true, "com": true, "scr": true, "dll": true, "so": true, "swf": true,
		"css": true, "scss": true, "less": true, "htaccess": true, "htpasswd": true,
	}
)

// V3PickupCode 在本地计算基于 md5 的取件码；输入非法时返回空串。
// end 为秒级 Unix 到期时间戳，必须大于当前时间且不超过目标 Bucket 的 file_max_ttl。
func V3PickupCode(fileMD5 string, end int64, secret string) string {
	md5Value := strings.ToLower(strings.TrimSpace(fileMD5))
	if secret == "" || end <= 0 || !v3PickupMD5Pattern.MatchString(md5Value) {
		return ""
	}
	sum := md5.Sum([]byte(fmt.Sprintf("%d|%s|%s", end, md5Value, secret)))
	payload := fmt.Sprintf("%d|%s|%s", end, md5Value, hex.EncodeToString(sum[:]))
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

// V3FileURL 在本地拼出完整临时取件地址；baseURL 留空时复用 SDK 公用地址。
// ext 可传 ".jpg" 或 "jpg"，非法后缀会被忽略（服务端交付时会再次校验后缀与附件类型）。
func V3FileURL(baseURL, fileMD5, ext string, end int64, secret string) string {
	code := V3PickupCode(fileMD5, end, secret)
	if code == "" {
		return ""
	}
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = baseUrl
	}
	suffix := strings.ToLower(strings.TrimSpace(ext))
	if suffix != "" && !strings.HasPrefix(suffix, ".") {
		suffix = "." + suffix
	}
	if !v3PickupExtPattern.MatchString(suffix) || v3PickupUnsafeExts[strings.TrimPrefix(suffix, ".")] {
		suffix = ""
	}
	return base + "/file/" + code + suffix
}

// PickupCode 用当前 V3File 的 secret 在本地计算取件码。
func (self *V3File) PickupCode(fileMD5 string, end int64) string {
	return V3PickupCode(fileMD5, end, self.Secret)
}

// FileURL 用当前 V3File 的配置在本地计算临时取件地址。
func (self *V3File) FileURL(fileMD5, ext string, end int64) string {
	return V3FileURL(self.v3FileBaseUrl(), fileMD5, ext, end, self.Secret)
}
