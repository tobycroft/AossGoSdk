package AossGoSdk

import (
	"strings"
	"testing"
)

const (
	v3PickupTestMD5    = "0123456789abcdef0123456789abcdef"
	v3PickupTestSecret = "test-secret"
	v3PickupTestEnd    = int64(4102444800)
	// 与 AossTGW app/v3/file/file_test.go 及 PHP SDK Pickup 共用的跨端向量：
	// sign = md5("4102444800|0123456789abcdef0123456789abcdef|test-secret")
	v3PickupTestCode = "NDEwMjQ0NDgwMHwwMTIzNDU2Nzg5YWJjZGVmMDEyMzQ1Njc4OWFiY2RlZnw5N2MxYTE5YzM2OGIxN2IwZDE5ODQxNTY4ZDViNDFjOQ"
)

func TestV3PickupCodeVector(t *testing.T) {
	if got := V3PickupCode(v3PickupTestMD5, v3PickupTestEnd, v3PickupTestSecret); got != v3PickupTestCode {
		t.Fatalf("V3PickupCode = %q, want %q", got, v3PickupTestCode)
	}
	if got := V3PickupCode(strings.ToUpper(v3PickupTestMD5), v3PickupTestEnd, v3PickupTestSecret); got != v3PickupTestCode {
		t.Fatalf("uppercase md5 changed code: %q", got)
	}
	client := NewV3File(v3PickupTestSecret, "https://cdn.example.com")
	if got := client.PickupCode(v3PickupTestMD5, v3PickupTestEnd); got != v3PickupTestCode {
		t.Fatalf("client.PickupCode = %q, want %q", got, v3PickupTestCode)
	}
	wantURL := "https://cdn.example.com/file/" + v3PickupTestCode + ".jpg"
	if got := client.FileURL(v3PickupTestMD5, "jpg", v3PickupTestEnd); got != wantURL {
		t.Fatalf("client.FileURL = %q, want %q", got, wantURL)
	}
	if got := V3FileURL("", v3PickupTestMD5, ".png", v3PickupTestEnd, v3PickupTestSecret); got != baseUrl+"/file/"+v3PickupTestCode+".png" {
		t.Fatalf("default base URL mismatch: %q", got)
	}
	if got := client.FileURL(v3PickupTestMD5, ".svg", v3PickupTestEnd); got != "https://cdn.example.com/file/"+v3PickupTestCode {
		t.Fatalf("unsafe suffix should be stripped: %q", got)
	}
	for _, bad := range []string{"", "not-md5", strings.Repeat("g", 32)} {
		if got := V3PickupCode(bad, v3PickupTestEnd, v3PickupTestSecret); got != "" {
			t.Fatalf("invalid md5 %q accepted: %q", bad, got)
		}
	}
	if V3PickupCode(v3PickupTestMD5, 0, v3PickupTestSecret) != "" ||
		V3PickupCode(v3PickupTestMD5, v3PickupTestEnd, "") != "" {
		t.Fatal("invalid end/secret accepted")
	}
}
