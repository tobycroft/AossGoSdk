package AossGoSdk

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

type ASMS struct {
	Name  string
	Token string
}

func (self *ASMS) Sms_send(phone any, quhao, text, ip any) (err error) {
	ts := time.Now().Unix()
	phoneText := strings.TrimSpace(anyToString(phone))
	textValue := strings.TrimSpace(anyToString(text))
	quhaoText := strings.TrimSpace(anyToString(quhao))
	if quhaoText == "" {
		quhaoText = "86"
	}
	fields := []string{self.Name, anyToString(ts), phoneText, quhaoText, textValue}
	var payload strings.Builder
	payload.WriteString("v2")
	for _, field := range fields {
		payload.WriteString(fmt.Sprintf("|%d:%s", len(field), field))
	}
	canonical := payload.String()
	mac := hmac.New(sha256.New, []byte(self.Token))
	_, _ = mac.Write([]byte(canonical))
	sign := hex.EncodeToString(mac.Sum(nil))
	param := map[string]any{
		"phone": phoneText,
		"quhao": quhaoText,
		"text":  textValue,
		"ip":    ip,
		"ts":    ts,
		"name":  self.Name,
		"sign":  sign,
	}
	rets := aossPostFormAny(baseUrl+"/v1/sms/single/push", nil, param, nil, nil)
	var rs ret_std
	err = rets.RetJson(&rs)
	if rs.Code == 0 {
		return nil
	} else {
		return errors.New(rs.Echo)
	}
}

func anyToString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	default:
		return fmt.Sprint(v)
	}
}
