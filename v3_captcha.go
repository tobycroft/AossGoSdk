package AossGoSdk

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/png"

	"github.com/bytedance/sonic"
)

// V3 验证码开放接口（AossTGW /v3/captcha/*）Go 客户端。
//
// 鉴权采用 V3 凭证信封（见 v3_envelope.go），请求头 X-Aoss-Ts / X-Aoss-Kid /
// X-Aoss-Auth，secret 不明文传输。生成接口返回 JSON，图片位于 data 的
// image 字段（data URI），答案只保存在服务端。
//
// 支持的类型：text / number / letters / chinese / math / gif / gif_character /
// dynamic / click / slide。V3CaptchaConfig 覆盖 TuuzCaptcha.Config 的所有字段，
// V3CaptchaOptions 另含 code_type / fast / strips / delay_ms / tolerance / second。

// V3Captcha V3 验证码客户端。零值可用，BaseUrl 为空时回退 SDK 公用地址。
type V3Captcha struct {
	Secret  string
	BaseUrl string
}

// NewV3Captcha 创建 V3 验证码客户端。endpoint 留空时复用 SDK 公用地址。
func NewV3Captcha(secret, endpoint string) *V3Captcha {
	if endpoint == "" {
		endpoint = baseUrl
	}
	return &V3Captcha{Secret: secret, BaseUrl: endpoint}
}

// V3CaptchaConfig 对应 TuuzCaptcha.Config。
// 指针字段用于区分“未设置”与显式 false / 0，未设置时由服务端使用默认值。
type V3CaptchaConfig struct {
	Length     int      `json:"length,omitempty"`
	CodeSet    string   `json:"code_set,omitempty"`
	Expire     int      `json:"expire,omitempty"`
	UseZh      *bool    `json:"use_zh,omitempty"`
	ZhSet      string   `json:"zh_set,omitempty"`
	UseImgBg   *bool    `json:"use_img_bg,omitempty"`
	FontSize   int      `json:"font_size,omitempty"`
	UseCurve   *bool    `json:"use_curve,omitempty"`
	UseNoise   *bool    `json:"use_noise,omitempty"`
	Fontttf    string   `json:"fontttf,omitempty"`
	Bg         []int    `json:"bg,omitempty"`
	ImageH     int      `json:"image_h,omitempty"`
	ImageW     int      `json:"image_w,omitempty"`
	Alpha      int      `json:"alpha,omitempty"`
	Math       *bool    `json:"math,omitempty"`
	Dynamic    *bool    `json:"dynamic,omitempty"`
	UseDistort *bool    `json:"use_distort,omitempty"`
	Frames     int      `json:"frames,omitempty"`
	Fps        int      `json:"fps,omitempty"`
	Visibility *float64 `json:"visibility,omitempty"`
}

// V3Bool / V3Float 便于构造 V3CaptchaConfig 中的指针字段。
func V3Bool(value bool) *bool        { return &value }
func V3Float(value float64) *float64 { return &value }

// V3CaptchaOptions 是 TuuzCaptcha 配置项之外的 V3 参数。
type V3CaptchaOptions struct {
	Config    V3CaptchaConfig
	CodeType  string // text / number / letters / chinese / math
	Fast      bool   // GIF 持久化模式加快帧间隔
	Strips    int    // GIF 每帧竖条数量，默认 4
	DelayMS   int    // 逐帧字符 GIF 每帧停留毫秒数，默认 1000
	Tolerance int    // 点击/滑动校验容差，默认 22 / 4
	Second    int    // 校验时限制的有效期（秒），不得超过 expire
}

// V3CaptchaData 是 /v3/captcha/create 返回的 data 字段。
type V3CaptchaData struct {
	Kind         string `json:"kind"`
	Image        string `json:"image"`
	Mime         string `json:"mime"`
	Tip          string `json:"tip"`
	TargetsCount int    `json:"targets_count"`
	BgWidth      int    `json:"bg_width"`
	BgHeight     int    `json:"bg_height"`
	Block        string `json:"block"`
	Y            int    `json:"y"`
	BlockWidth   int    `json:"block_width"`
	BlockHeight  int    `json:"block_height"`
	BlockSize    int    `json:"block_size"`
	ExpiresIn    int    `json:"expires_in"`
}

// V3ClickPoint 点击验证码坐标。
type V3ClickPoint struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type v3CaptchaRet struct {
	Code int64           `json:"code"`
	Data json.RawMessage `json:"data"`
	Echo string          `json:"echo"`
}

func (self *V3Captcha) base() string {
	if self.BaseUrl == "" {
		return baseUrl
	}
	return self.BaseUrl
}

func (self *V3Captcha) call(path string, post map[string]any) (V3CaptchaData, error) {
	rets := aossPostFormAny(self.base()+path, nil, post, V3AuthHeaders(self.Secret), nil)
	var resp v3CaptchaRet
	if err := rets.RetJson(&resp); err != nil {
		return V3CaptchaData{}, err
	}
	if resp.Code != 0 {
		if resp.Echo != "" {
			return V3CaptchaData{}, errors.New(resp.Echo)
		}
		return V3CaptchaData{}, fmt.Errorf("验证码接口错误: code %d", resp.Code)
	}
	// 服务端成功响应中 data 可能是空数组（如 verify）或 null，按空数据返回；
	// 先判断 code 再解析 data，避免错误响应里的 data: [] 掩盖真实 echo。
	trimmed := bytes.TrimSpace(resp.Data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("[]")) {
		return V3CaptchaData{}, nil
	}
	var data V3CaptchaData
	if err := sonic.Unmarshal(trimmed, &data); err != nil {
		return V3CaptchaData{}, err
	}
	return data, nil
}

func (options V3CaptchaOptions) post(ident, kind string) (map[string]any, error) {
	encoded, err := sonic.MarshalString(options.Config)
	if err != nil {
		return nil, err
	}
	post := map[string]any{
		"ident":  ident,
		"type":   kind,
		"config": encoded,
	}
	if options.CodeType != "" {
		post["code_type"] = options.CodeType
	}
	if options.Fast {
		post["fast"] = "1"
	}
	if options.Strips > 0 {
		post["strips"] = options.Strips
	}
	if options.DelayMS > 0 {
		post["delay_ms"] = options.DelayMS
	}
	if options.Tolerance > 0 {
		post["tolerance"] = options.Tolerance
	}
	if options.Second > 0 {
		post["second"] = options.Second
	}
	return post, nil
}

// Create 生成验证码：kind 见本文件顶部说明，options 可传全部 TuuzCaptcha 配置项。
func (self *V3Captcha) Create(ident, kind string, options V3CaptchaOptions) (V3CaptchaData, error) {
	post, err := options.post(ident, kind)
	if err != nil {
		return V3CaptchaData{}, err
	}
	return self.call("/v3/captcha/create", post)
}

// Text 生成字母数字静态验证码；如需其它字符集用 options.CodeType 指定。
func (self *V3Captcha) Text(ident string, options V3CaptchaOptions) (V3CaptchaData, error) {
	return self.Create(ident, "text", options)
}

// Number 生成数字静态验证码。
func (self *V3Captcha) Number(ident string, options V3CaptchaOptions) (V3CaptchaData, error) {
	options.CodeType = "number"
	return self.Create(ident, "text", options)
}

// Letters 生成纯字母静态验证码。
func (self *V3Captcha) Letters(ident string, options V3CaptchaOptions) (V3CaptchaData, error) {
	options.CodeType = "letters"
	return self.Create(ident, "text", options)
}

// Chinese 生成中文静态验证码。
func (self *V3Captcha) Chinese(ident string, options V3CaptchaOptions) (V3CaptchaData, error) {
	options.CodeType = "chinese"
	return self.Create(ident, "text", options)
}

// Math 生成算术静态验证码。
func (self *V3Captcha) Math(ident string, options V3CaptchaOptions) (V3CaptchaData, error) {
	options.CodeType = "math"
	return self.Create(ident, "text", options)
}

// Gif 生成视觉暂留 GIF 验证码（code_type / fast / strips 可调）。
func (self *V3Captcha) Gif(ident string, options V3CaptchaOptions) (V3CaptchaData, error) {
	return self.Create(ident, "gif", options)
}

// GifCharacter 生成逐帧字符 GIF 验证码（delay_ms 可调）。
func (self *V3Captcha) GifCharacter(ident string, options V3CaptchaOptions) (V3CaptchaData, error) {
	return self.Create(ident, "gif_character", options)
}

// Dynamic 生成心理视觉密码（时间积分）GIF：frames / fps / visibility / use_distort 可调。
func (self *V3Captcha) Dynamic(ident string, options V3CaptchaOptions) (V3CaptchaData, error) {
	return self.Create(ident, "dynamic", options)
}

// Click 生成中文点击验证码；校验容差由 options.Tolerance 设置。
func (self *V3Captcha) Click(ident string, options V3CaptchaOptions) (V3CaptchaData, error) {
	return self.Create(ident, "click", options)
}

// Slide 生成滑块验证码；校验容差由 options.Tolerance 设置。
func (self *V3Captcha) Slide(ident string, options V3CaptchaOptions) (V3CaptchaData, error) {
	return self.Create(ident, "slide", options)
}

// Verify 校验验证码：text/gif/dynamic 传字符串答案，click 传 []V3ClickPoint，
// slide 传 x 坐标（int）。answer 传 JSON 字符串时按 clicks 处理。
func (self *V3Captcha) Verify(ident, kind string, answer any, options V3CaptchaOptions) error {
	post, err := options.post(ident, kind)
	if err != nil {
		return err
	}
	switch kind {
	case "click":
		switch typed := answer.(type) {
		case []V3ClickPoint:
			raw, marshalErr := sonic.MarshalString(typed)
			if marshalErr != nil {
				return marshalErr
			}
			post["clicks"] = raw
		case string:
			post["clicks"] = typed
		default:
			raw, marshalErr := sonic.MarshalString(answer)
			if marshalErr != nil {
				return marshalErr
			}
			post["clicks"] = raw
		}
	case "slide":
		post["x"] = answer
	default:
		post["code"] = answer
	}
	_, err = self.call("/v3/captcha/verify", post)
	return err
}

// Check 校验文字/GIF 验证码（不限时）。
func (self *V3Captcha) Check(ident, code string, options V3CaptchaOptions) error {
	return self.Verify(ident, "text", code, options)
}

// CheckInTime 校验文字/GIF 验证码并限制有效期（秒）。
func (self *V3Captcha) CheckInTime(ident, code string, second int, options V3CaptchaOptions) error {
	options.Second = second
	return self.Verify(ident, "text", code, options)
}

// ClickCheck 校验点击验证码。
func (self *V3Captcha) ClickCheck(ident string, clicks []V3ClickPoint, options V3CaptchaOptions) error {
	return self.Verify(ident, "click", clicks, options)
}

// SlideCheck 校验滑块验证码。
func (self *V3Captcha) SlideCheck(ident string, x int, options V3CaptchaOptions) error {
	return self.Verify(ident, "slide", x, options)
}

// DecodeImage 把 data URI 解码为图片（PNG/GIF）。
func (data V3CaptchaData) DecodeImage() (image.Image, error) {
	const prefix = "base64,"
	idx := bytes.Index([]byte(data.Image), []byte(prefix))
	if idx < 0 {
		return nil, errors.New("验证码图片不是有效的 data URI")
	}
	raw, err := base64.StdEncoding.DecodeString(data.Image[idx+len(prefix):])
	if err != nil {
		return nil, err
	}
	if data.Mime == "image/gif" {
		return gif.Decode(bytes.NewReader(raw))
	}
	return png.Decode(bytes.NewReader(raw))
}

// DecodeBlock 把滑块 data URI 解码为图片。
func (data V3CaptchaData) DecodeBlock() (image.Image, error) {
	const prefix = "base64,"
	idx := bytes.Index([]byte(data.Block), []byte(prefix))
	if idx < 0 {
		return nil, errors.New("滑块图片不是有效的 data URI")
	}
	raw, err := base64.StdEncoding.DecodeString(data.Block[idx+len(prefix):])
	if err != nil {
		return nil, err
	}
	return png.Decode(bytes.NewReader(raw))
}
