package bootpay

import (
	"encoding/json"
	"testing"
)

func TestInvoiceSendTypeMatchesServer(t *testing.T) {
	if INVOICE_SEND_TYPE_KAKAO != 1 || INVOICE_SEND_TYPE_SMS != 2 || INVOICE_SEND_TYPE_EMAIL != 3 {
		t.Fatalf("invoice send type mismatch: kakao=%d sms=%d email=%d",
			INVOICE_SEND_TYPE_KAKAO, INVOICE_SEND_TYPE_SMS, INVOICE_SEND_TYPE_EMAIL)
	}
}

func TestCommerceNewFieldsJSON(t *testing.T) {
	stock := 0
	useStock := true
	b, _ := json.Marshal(ProductStatusParams{ProductId: "PRD1", Stock: &stock, UseStock: &useStock})
	var status map[string]interface{}
	_ = json.Unmarshal(b, &status)
	if v, ok := status["stock"]; !ok || v.(float64) != 0 {
		t.Fatalf("stock 0 must be sent when set: %s", b)
	}
	if _, ok := status["stock_safe"]; ok {
		t.Fatalf("unset stock_safe must be omitted: %s", b)
	}

	b, _ = json.Marshal(RequestCancelParameter{CancelId: "c-1", CancelPrice: 1000, CancelMessage: "변심", CancelRequester: "관리자"})
	var cancel map[string]interface{}
	_ = json.Unmarshal(b, &cancel)
	for _, k := range []string{"cancel_id", "cancel_price", "cancel_message", "cancel_requester"} {
		if _, ok := cancel[k]; !ok {
			t.Fatalf("%s missing: %s", k, b)
		}
	}

	b, _ = json.Marshal(CommerceProduct{Desc: "상세"})
	var product map[string]interface{}
	_ = json.Unmarshal(b, &product)
	if product["desc"] != "상세" {
		t.Fatalf("desc missing: %s", b)
	}
}
