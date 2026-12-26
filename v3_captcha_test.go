package AossGoSdk

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestV3CaptchaCallErrorKeepsEchoWhenDataIsArray(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"code":500,"data":[],"echo":"数据库错误"}`))
	}))
	defer server.Close()

	client := NewV3Captcha("secret", server.URL)
	_, err := client.GifCharacter("ident-1", V3CaptchaOptions{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "数据库错误" {
		t.Fatalf("err = %q, want %q", err.Error(), "数据库错误")
	}
}

func TestV3CaptchaCallVerifySuccessWithEmptyArrayData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":0,"data":[],"echo":"成功"}`))
	}))
	defer server.Close()

	client := NewV3Captcha("secret", server.URL)
	if err := client.Check("ident-1", "1234", V3CaptchaOptions{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestV3CaptchaCallCreateSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":0,"data":{"kind":"gif_character","image":"data:image/gif;base64,AAAA","mime":"image/gif","expires_in":300},"echo":"成功"}`))
	}))
	defer server.Close()

	client := NewV3Captcha("secret", server.URL)
	data, err := client.GifCharacter("ident-1", V3CaptchaOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.Kind != "gif_character" || data.Image == "" || data.ExpiresIn != 300 {
		t.Fatalf("unexpected data: %+v", data)
	}
}
