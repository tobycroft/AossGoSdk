# 验证码（V3）

V1 验证码客户端 `AossGoSdk.Captcha` 已从 SDK 移除（服务端 `/v1/captcha/*` 亦已下线）。
本版本只保留 V3 验证码：`V3Captcha`，对应 AossTGW 的
`POST /v3/captcha/create` 与 `POST /v3/captcha/verify`。

V3 采用凭证信封鉴权（`X-Aoss-Ts` / `X-Aoss-Kid` / `X-Aoss-Auth`），secret 不明文传输。
生成接口返回 JSON：图片位于 `V3CaptchaData.Image`（data URI），答案只保存在服务端，响应中不会下发。

## 创建客户端

```go
import AossGoSdk "github.com/tobycroft/AossGoSdk"

captcha := AossGoSdk.NewV3Captcha("your-v3-secret", "") // endpoint 留空复用 SDK 公用地址
captcha = AossGoSdk.NewV3Captcha("your-v3-secret", "https://your-aoss-host")
```

## 支持的类型

| 类型 | 生成方法 | 校验方式 |
|------|---------|---------|
| 文本 / 数字 / 字母 / 中文 / 算术 | `Text()` `Number()` `Letters()` `Chinese()` `Math()` | `Check()` / `CheckInTime()` |
| 视觉暂留 GIF | `Gif()` | `Check()` |
| 逐帧字符 GIF | `GifCharacter()` | `Check()` |
| 心理视觉密码 GIF | `Dynamic()` | `Check()` |
| 点击验证码 | `Click()` | `ClickCheck()` |
| 滑块验证码 | `Slide()` | `SlideCheck()` |

`Create()` / `Verify()` 为通用方法，可直接传 `kind`。

## 快速示例

```go
ident := "login_user_123" // 由业务方生成并保证会话唯一

data, err := captcha.Number(ident, AossGoSdk.V3CaptchaOptions{
    Config: AossGoSdk.V3CaptchaConfig{Length: 4, Expire: 300},
})
if err != nil {
    return err
}
// data.Image 为 data:image/png;base64,...，可直接作为 <img src>
// data.DecodeImage() 可解码为 image.Image

// 用户提交 code 后校验
if err := captcha.Check(ident, userCode, AossGoSdk.V3CaptchaOptions{}); err != nil {
    return err
}

// 限制在 120 秒内校验
if err := captcha.CheckInTime(ident, userCode, 120, AossGoSdk.V3CaptchaOptions{}); err != nil {
    return err
}
```

点击与滑块：

```go
data, err := captcha.Click(ident, AossGoSdk.V3CaptchaOptions{})
// data.Tip / data.TargetsCount / data.Image
err = captcha.ClickCheck(ident, []AossGoSdk.V3ClickPoint{{X: 100, Y: 80}, {X: 200, Y: 120}}, AossGoSdk.V3CaptchaOptions{})

data, err = captcha.Slide(ident, AossGoSdk.V3CaptchaOptions{})
// data.Image（背景）/ data.Block（滑块）/ data.Y / data.BlockWidth ...
err = captcha.SlideCheck(ident, 168, AossGoSdk.V3CaptchaOptions{})
```

## 配置与选项

```go
type V3CaptchaConfig struct {
    Length, Expire                         int
    CodeSet, ZhSet, Fontttf                string
    UseZh, UseImgBg, UseCurve, UseNoise    *bool
    Math, Dynamic, UseDistort              *bool
    FontSize, ImageH, ImageW, Alpha        int
    Frames, Fps                            int
    Visibility                             *float64
    Bg                                     []int
}

type V3CaptchaOptions struct {
    Config    V3CaptchaConfig
    CodeType  string // text / number / letters / chinese / math
    Fast      bool
    Strips    int
    DelayMS   int
    Tolerance int
    Second    int
}
```

- 指针字段用于区分“未设置”与显式 `false` / `0`；辅助构造：`V3Bool()` / `V3Float()`。
- 常用默认值：`expire=1800` 秒，`strips=4`，`delay_ms=1000`，文字容差 `22`，滑块容差 `4`。
- `Second` 只在校验时生效，且不得超过 `expire`。

## 方法一览

```go
func (self *V3Captcha) Create(ident, kind string, options V3CaptchaOptions) (V3CaptchaData, error)
func (self *V3Captcha) Verify(ident, kind string, answer any, options V3CaptchaOptions) error
func (self *V3Captcha) Check(ident, code string, options V3CaptchaOptions) error
func (self *V3Captcha) CheckInTime(ident, code string, second int, options V3CaptchaOptions) error
func (self *V3Captcha) ClickCheck(ident string, clicks []V3ClickPoint, options V3CaptchaOptions) error
func (self *V3Captcha) SlideCheck(ident string, x int, options V3CaptchaOptions) error
func (data V3CaptchaData) DecodeImage() (image.Image, error)
func (data V3CaptchaData) DecodeBlock() (image.Image, error)
```

| HTTP 接口 | 用途 |
|-----------|------|
| `POST /v3/captcha/create` | 生成验证码，返回图片 data URI 与元信息 |
| `POST /v3/captcha/verify` | 校验答案；校验成功后答案即失效 |

## 与 IP 授权联动

`/v1/ip/range/auth` 在 IP 不在名单时返回 `-103`，要求先完成验证码。V3 校验通过时，
如果 `ident` 是 IPv4 地址，服务端会为该 IP 记录 1 小时的授权，随后可直接再次调用
`IpRangeAuth()`；其余场景请继续使用普通业务 ident（如会话标识）。

```go
code, err := ipChecker.IpRangeCaptcha("中国", []any{"广东"}, clientIP)
if code == -103 {
    // 生成时 ident 传客户端 IP
    _, err = captcha.Number(clientIP, AossGoSdk.V3CaptchaOptions{})
    // 用户输入后校验
    err = captcha.Check(clientIP, userCode, AossGoSdk.V3CaptchaOptions{})
    // 校验通过后重新判定 IP 授权
    code, err = ipChecker.IpRangeCaptcha("中国", []any{"广东"}, clientIP)
}
```

## 迁移提示

- 旧代码 `&AossGoSdk.Captcha{Token: token}` 需改为 `AossGoSdk.NewV3Captcha(secret, "")`。
- 服务端 `/v1/login/get_captcha`、`/v1/login/get_captcha_64`、`/v1/login/verify_captcha`
  与 `/v1/captcha/*` 一并下线，统一改用 V3 的两个接口。
- V1 的生成方法返回 `image.Image` / `[]byte` / 结构体，V3 统一返回 `V3CaptchaData`，图片在 `Image` 字段。
- V1 的 `CheckInTime()` 签名新增 `options`；`SlideCheck()` / `ClickCheck()` 同理。
- `ident` 仍由调用方生成，同一项目内相同 ident 只会保留最新生成的答案。
