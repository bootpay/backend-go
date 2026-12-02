package bootpay

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// TestLookupSequentialBillingKeyRequestFormat mock 검증 —
// GET subscribe/sequential_billing_key/{billing_key}?widget_key=&user_id= (QueryEscape 포함)
func TestLookupSequentialBillingKeyRequestFormat(t *testing.T) {
	var capturedURL string
	var capturedMethod string
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			capturedURL = req.URL.String()
			capturedMethod = req.Method
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"billing_key":"bk_1"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}
	api := NewAPIWithClientKey("ck", "sk", client, "development")

	result, err := api.LookupSequentialBillingKey("widget key/1", "bk_1", "user id&2")
	if err != nil {
		t.Fatal(err)
	}

	if capturedMethod != http.MethodGet {
		t.Fatalf("method mismatch: %s", capturedMethod)
	}
	expected := DEVELOPMENT + "/subscribe/sequential_billing_key/bk_1?widget_key=widget+key%2F1&user_id=user+id%262"
	if capturedURL != expected {
		t.Fatalf("URL mismatch:\n got %s\nwant %s", capturedURL, expected)
	}
	if result["billing_key"] != "bk_1" {
		t.Fatalf("response decode mismatch: %+v", result)
	}
}

// TestLookupAutomaticTransferBillingKeyRequestFormat — GET request/subscribe/automatic-transfer/{receipt_id}
func TestLookupAutomaticTransferBillingKeyRequestFormat(t *testing.T) {
	var capturedURL, capturedMethod string
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			capturedURL = req.URL.String()
			capturedMethod = req.Method
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"receipt_id":"r1"}`)), Header: make(http.Header)}, nil
		}),
	}
	api := NewAPIWithClientKey("ck", "sk", client, "development")
	result, err := api.LookupAutomaticTransferBillingKey("r1")
	if err != nil {
		t.Fatal(err)
	}
	if capturedMethod != http.MethodGet || capturedURL != DEVELOPMENT+"/request/subscribe/automatic-transfer/r1" {
		t.Fatalf("mismatch: %s %s", capturedMethod, capturedURL)
	}
	if result["receipt_id"] != "r1" {
		t.Fatalf("decode mismatch: %+v", result)
	}
}

// TestRequestAutomaticTransferIdentityNameFallback — username 은 identity_name 으로 보낸다
func TestRequestAutomaticTransferIdentityNameFallback(t *testing.T) {
	var body string
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			b, _ := io.ReadAll(req.Body)
			body = string(b)
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{}`)), Header: make(http.Header)}, nil
		}),
	}
	api := NewAPIWithClientKey("ck", "sk", client, "development")
	_, err := api.RequestSubscribeAutomaticTransferBillingKey(BillingKeyPayload{Username: "홍길동", TransferType: "batch"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, `"identity_name":"홍길동"`) || strings.Contains(body, `"username":"홍길동"`) || !strings.Contains(body, `"transfer_type":"batch"`) {
		t.Fatalf("body mismatch: %s", body)
	}
}
