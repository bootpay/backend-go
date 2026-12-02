package bootpay

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

type resellerCaptured struct {
	method  string
	path    string
	rawPath string
	query   url.Values
	rawBody []byte
	header  http.Header
}

func resellerMockAPI(t *testing.T, captured *resellerCaptured, respond func(*http.Request) *http.Response) *Api {
	t.Helper()
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		captured.method = req.Method
		captured.path = req.URL.Path
		captured.rawPath = req.URL.EscapedPath()
		captured.query = req.URL.Query()
		captured.header = req.Header.Clone()
		captured.rawBody = nil
		if req.Body != nil {
			captured.rawBody, _ = io.ReadAll(req.Body)
		}
		if respond != nil {
			return respond(req), nil
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
			Header:     http.Header{"Content-Type": []string{"application/json"}},
		}, nil
	})}
	return NewAPIWithClientKey("ck", "sk", client, "development")
}

// 34개 메서드의 HTTP 메서드 · 경로 · 쿼리 · 본문 · 헤더를 한 표로 검증한다(네트워크 없음).
func TestResellerRequestShapes(t *testing.T) {
	type tc struct {
		name   string
		call   func(api *Api) (APIResponse, error)
		method string
		path   string
		query  url.Values
		body   map[string]interface{} // nil 이면 본문이 없어야 한다
		header map[string]string
	}
	sandbox := true
	cases := []tc{
		{"CreateSeller", func(a *Api) (APIResponse, error) {
			return a.CreateSeller(ResellerSellerCreateParams{
				PrimaryKey: "pk_1", CompanyName: "회사", Email: "a@b.com", ManagerName: "담당",
				Project:   &ResellerProject{Name: "프로젝트", Real: "실물"},
				Resources: []ResellerResource{{Pg: "nicepay", Method: "card", Sandbox: &sandbox}},
			})
		}, "POST", "/v2/reseller/seller", url.Values{}, map[string]interface{}{
			"primary_key": "pk_1", "company_name": "회사", "email": "a@b.com", "manager_name": "담당",
			"project":   map[string]interface{}{"name": "프로젝트", "real": "실물"},
			"resources": []interface{}{map[string]interface{}{"pg": "nicepay", "method": "card", "sandbox": true}},
		}, nil},
		{"ListSellers", func(a *Api) (APIResponse, error) { return a.ListSellers(&ResellerPageParams{Page: 2, Limit: 50}) },
			"GET", "/v2/reseller/seller", url.Values{"page": {"2"}, "limit": {"50"}}, nil, nil},
		{"ListSellersNoParams", func(a *Api) (APIResponse, error) { return a.ListSellers(nil) },
			"GET", "/v2/reseller/seller", url.Values{}, nil, nil},
		{"LookupSeller", func(a *Api) (APIResponse, error) { return a.LookupSeller("p 1") },
			"GET", "/v2/reseller/seller/p 1", url.Values{}, nil, nil},
		{"UpdateSeller", func(a *Api) (APIResponse, error) {
			return a.UpdateSeller("p1", ResellerSellerUpdateParams{CompanyName: StringPtr("새 상호"), BizTel: StringPtr("")})
		}, "PUT", "/v2/reseller/seller/p1", url.Values{}, map[string]interface{}{"company_name": "새 상호", "biz_tel": ""}, nil},
		{"LookupResellerMe", func(a *Api) (APIResponse, error) { return a.LookupResellerMe() },
			"GET", "/v2/reseller/me", url.Values{}, nil, nil},
		{"ListSellerApps", func(a *Api) (APIResponse, error) {
			return a.ListSellerApps(ResellerSellerAppListParams{ProviderId: "p1", Limit: 10})
		}, "GET", "/v2/reseller/seller/app", url.Values{"provider_id": {"p1"}, "limit": {"10"}}, nil, nil},
		{"LookupSellerApp", func(a *Api) (APIResponse, error) { return a.LookupSellerApp("a1") },
			"GET", "/v2/reseller/seller/app/a1", url.Values{}, nil, nil},
		{"CreateSellerApp", func(a *Api) (APIResponse, error) {
			return a.CreateSellerApp(ResellerSellerAppCreateParams{ProviderId: "p1"})
		}, "POST", "/v2/reseller/seller/app", url.Values{}, map[string]interface{}{"provider_id": "p1"}, nil},
		{"RetrySellerAppCommerce", func(a *Api) (APIResponse, error) { return a.RetrySellerAppCommerce("a1") },
			"PUT", "/v2/reseller/seller/app/commerce/a1", url.Values{}, nil, nil},
		{"LookupCommerceWebhook", func(a *Api) (APIResponse, error) { return a.LookupCommerceWebhook("a1") },
			"GET", "/v2/reseller/seller/app/commerce/a1/webhook", url.Values{}, nil, nil},
		{"UpdateCommerceWebhookOff", func(a *Api) (APIResponse, error) {
			return a.UpdateCommerceWebhook("a1", ResellerCommerceWebhookParams{Url: StringPtr("")})
		}, "PUT", "/v2/reseller/seller/app/commerce/a1/webhook", url.Values{}, map[string]interface{}{"url": ""}, nil},
		{"UpdateCommerceWebhook", func(a *Api) (APIResponse, error) {
			return a.UpdateCommerceWebhook("a1", ResellerCommerceWebhookParams{Url: StringPtr("https://x.com/h"), Events: []string{"order.done"}})
		}, "PUT", "/v2/reseller/seller/app/commerce/a1/webhook", url.Values{},
			map[string]interface{}{"url": "https://x.com/h", "events": []interface{}{"order.done"}}, nil},
		{"ListSellerAppPaymentMethods", func(a *Api) (APIResponse, error) { return a.ListSellerAppPaymentMethods("a1") },
			"GET", "/v2/reseller/seller/app/a1/payment-methods", url.Values{}, nil, nil},
		{"ListPgs", func(a *Api) (APIResponse, error) { return a.ListPgs("nicepay") },
			"GET", "/v2/reseller/pgs", url.Values{"pg": {"nicepay"}}, nil, nil},
		{"ListPgsAll", func(a *Api) (APIResponse, error) { return a.ListPgs("") },
			"GET", "/v2/reseller/pgs", url.Values{}, nil, nil},
		{"UpdateSellerAppPaymentLock", func(a *Api) (APIResponse, error) { return a.UpdateSellerAppPaymentLock("a1", false) },
			"PUT", "/v2/reseller/seller/app/a1/payment-lock", url.Values{}, map[string]interface{}{"locked": false}, nil},
		{"LookupResellerBilling", func(a *Api) (APIResponse, error) {
			return a.LookupResellerBilling(&ResellerBillingParams{SAt: "2026-11-01", EAt: "2026-11-30", Page: 1})
		}, "GET", "/v2/reseller/billing", url.Values{"s_at": {"2026-11-01"}, "e_at": {"2026-11-30"}, "page": {"1"}}, nil, nil},
		{"ListSellerAppKeyChains", func(a *Api) (APIResponse, error) { return a.ListSellerAppKeyChains("a1") },
			"GET", "/v2/reseller/seller/app/key-chain/a1", url.Values{}, nil, nil},
		{"CreateSellerAppKeyChain", func(a *Api) (APIResponse, error) {
			return a.CreateSellerAppKeyChain(ResellerKeyChainCreateParams{AppId: "a1", Target: "pg", Name: "k", IsSupervisor: BoolPtr(false), ApiScopes: []string{"s1"}})
		}, "POST", "/v2/reseller/seller/app/key-chain", url.Values{}, map[string]interface{}{
			"app_id": "a1", "target": "pg", "name": "k", "is_supervisor": false, "api_scopes": []interface{}{"s1"},
		}, nil},
		{"RevokeSellerAppKeyChain", func(a *Api) (APIResponse, error) { return a.RevokeSellerAppKeyChain("k1", "a1", "commerce") },
			"DELETE", "/v2/reseller/seller/app/key-chain/k1", url.Values{"app_id": {"a1"}, "target": {"commerce"}}, nil, nil},
		{"ListKeyChainScopes", func(a *Api) (APIResponse, error) { return a.ListKeyChainScopes("pg") },
			"GET", "/v2/reseller/scopes", url.Values{"target": {"pg"}}, nil, nil},
		{"ReissueSellerAppKeys", func(a *Api) (APIResponse, error) { return a.ReissueSellerAppKeys("a1", "commerce") },
			"POST", "/v2/reseller/seller/app/keys/reissue", url.Values{}, map[string]interface{}{"app_id": "a1", "target": "commerce"}, nil},
		{"UpdateSellerPaymentResources", func(a *Api) (APIResponse, error) {
			return a.UpdateSellerPaymentResources("a1", []ResellerResource{{Pg: "nicepay", Method: "card", Status: "off"}})
		}, "PATCH", "/v2/reseller/seller/app/resource/a1", url.Values{}, map[string]interface{}{
			"resources": []interface{}{map[string]interface{}{"pg": "nicepay", "method": "card", "status": "off"}},
		}, nil},
		{"MemberInvite", func(a *Api) (APIResponse, error) {
			return a.MemberInvite(ResellerMemberInviteParams{AppId: "a1", Email: "m@b.com", ProviderLevel: "none"})
		}, "POST", "/v2/reseller/invite", url.Values{}, map[string]interface{}{"app_id": "a1", "email": "m@b.com", "provider_level": "none"}, nil},
		{"CreateOnboardingSession", func(a *Api) (APIResponse, error) {
			return a.CreateOnboardingSession("p1", ResellerOnboardingSessionParams{Kind: "pg_join", AllowedPgs: []string{"nicepay"}, Prefill: map[string]interface{}{"company_name": "회사"}})
		}, "POST", "/v2/reseller/seller/p1/onboarding/session", url.Values{}, map[string]interface{}{
			"kind": "pg_join", "allowed_pgs": []interface{}{"nicepay"}, "prefill": map[string]interface{}{"company_name": "회사"},
		}, nil},
		{"ListSellerOnboardings", func(a *Api) (APIResponse, error) { return a.ListSellerOnboardings("p1", "o1") },
			"GET", "/v2/reseller/seller/p1/onboarding", url.Values{"onboarding_id": {"o1"}}, nil, nil},
		{"SubmitSellerOnboarding", func(a *Api) (APIResponse, error) {
			return a.SubmitSellerOnboarding("p1", ResellerOnboardingParams{
				PgAlias:    "nicepay",
				Agreements: []ResellerAgreement{{Code: "pg_terms", Version: 3, AgreedAt: "2026-12-01T10:00:00+09:00", Ip: "1.2.3.4"}},
				SellerType: IntPtr(3), RealType: IntPtr(0), CompanyName: "회사",
				Extra:          map[string]interface{}{"bank_code": "004", "company_name": "무시"},
				IdempotencyKey: "idem-1",
			})
		}, "POST", "/v2/reseller/seller/p1/onboarding", url.Values{}, map[string]interface{}{
			"pg_alias": "nicepay", "seller_type": float64(3), "real_type": float64(0), "company_name": "회사", "bank_code": "004",
			"agreements": []interface{}{map[string]interface{}{"code": "pg_terms", "version": float64(3), "agreed_at": "2026-12-01T10:00:00+09:00", "ip": "1.2.3.4"}},
		}, map[string]string{"Idempotency-Key": "idem-1"}},
		{"UpdateSellerOnboarding", func(a *Api) (APIResponse, error) {
			return a.UpdateSellerOnboarding("p1", "o1", ResellerOnboardingParams{
				Agreements:            []ResellerAgreement{{Code: "pg_terms", Version: 3, AgreedAt: "t", Ip: "1.2.3.4", Signer: &ResellerAgreementSigner{Name: "홍"}}},
				RemoveBusinessLicense: BoolPtr(true),
			})
		}, "PUT", "/v2/reseller/seller/p1/onboarding/o1", url.Values{}, map[string]interface{}{
			"remove_business_license": true,
			"agreements": []interface{}{map[string]interface{}{"code": "pg_terms", "version": float64(3), "agreed_at": "t", "ip": "1.2.3.4",
				"signer": map[string]interface{}{"name": "홍"}}},
		}, nil},
		{"CreateSellerFileGrant", func(a *Api) (APIResponse, error) {
			return a.CreateSellerFileGrant("p1", ResellerFileGrantParams{Kind: "business_license"})
		}, "POST", "/v2/reseller/seller/p1/files/grant", url.Values{}, map[string]interface{}{"kind": "business_license"}, nil},
		{"ListAgreements", func(a *Api) (APIResponse, error) { return a.ListAgreements("pg_terms", "privacy_third_party") },
			"GET", "/v2/reseller/agreements", url.Values{"codes": {"pg_terms,privacy_third_party"}}, nil, nil},
		{"ListOnboardingDocuments", func(a *Api) (APIResponse, error) { return a.ListOnboardingDocuments("p1", "o1") },
			"GET", "/v2/reseller/seller/p1/onboarding/o1/documents", url.Values{}, nil, nil},
		{"LookupResellerWebhook", func(a *Api) (APIResponse, error) { return a.LookupResellerWebhook() },
			"GET", "/v2/reseller/webhook", url.Values{}, nil, nil},
		{"UpdateResellerWebhook", func(a *Api) (APIResponse, error) {
			return a.UpdateResellerWebhook(ResellerWebhookParams{Url: StringPtr("https://x.com/r"), Events: []string{"seller.activated"}, RotateSecret: BoolPtr(true)})
		}, "PUT", "/v2/reseller/webhook", url.Values{}, map[string]interface{}{
			"url": "https://x.com/r", "events": []interface{}{"seller.activated"}, "rotate_secret": true,
		}, nil},
		{"LinkAlimtalkChannel", func(a *Api) (APIResponse, error) { return a.LinkAlimtalkChannel("ksp1", []string{"a1", "a2"}) },
			"POST", "/v2/reseller/alimtalk/channel/link", url.Values{}, map[string]interface{}{"ksp_id": "ksp1", "app_ids": []interface{}{"a1", "a2"}}, nil},
		{"TestDestroyProvider", func(a *Api) (APIResponse, error) { return a.TestDestroyProvider("p1") },
			"DELETE", "/v2/reseller/test/seller/p1", url.Values{}, nil, nil},
	}

	basic := "Basic " + base64.StdEncoding.EncodeToString([]byte("ck:sk"))
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			captured := &resellerCaptured{}
			api := resellerMockAPI(t, captured, nil)
			res, err := c.call(api)
			if err != nil {
				t.Fatal(err)
			}
			if res["ok"] != true || res["http_status"] != 200 {
				t.Fatalf("response mismatch: %+v", res)
			}
			if captured.method != c.method {
				t.Fatalf("method: got %s want %s", captured.method, c.method)
			}
			if captured.path != c.path {
				t.Fatalf("path: got %s want %s", captured.path, c.path)
			}
			if !reflect.DeepEqual(captured.query, c.query) {
				t.Fatalf("query: got %v want %v", captured.query, c.query)
			}
			if captured.header.Get("Authorization") != basic {
				t.Fatalf("authorization: %s", captured.header.Get("Authorization"))
			}
			if c.body == nil {
				if len(captured.rawBody) != 0 {
					t.Fatalf("body must be empty: %s", captured.rawBody)
				}
			} else {
				got := map[string]interface{}{}
				if err := json.Unmarshal(captured.rawBody, &got); err != nil {
					t.Fatalf("body decode: %v (%s)", err, captured.rawBody)
				}
				if !reflect.DeepEqual(got, c.body) {
					t.Fatalf("body:\n got %v\nwant %v", got, c.body)
				}
			}
			for k, v := range c.header {
				if captured.header.Get(k) != v {
					t.Fatalf("header %s: got %q want %q", k, captured.header.Get(k), v)
				}
			}
			if c.header == nil && captured.header.Get("Idempotency-Key") != "" {
				t.Fatalf("unexpected Idempotency-Key")
			}
		})
	}
}

func TestResellerPathEscapeAndBlankId(t *testing.T) {
	captured := &resellerCaptured{}
	api := resellerMockAPI(t, captured, nil)
	if _, err := api.LookupSeller("a/b"); err != nil {
		t.Fatal(err)
	}
	if captured.rawPath != "/v2/reseller/seller/a%2Fb" {
		t.Fatalf("path must be escaped: %s", captured.rawPath)
	}
	captured.method = ""
	if _, err := api.LookupSeller(""); err == nil {
		t.Fatal("blank provider_id must fail")
	}
	if _, err := api.RevokeSellerAppKeyChain("k1", "", "pg"); err == nil {
		t.Fatal("blank app_id must fail")
	}
	if captured.method != "" {
		t.Fatal("blank id must not send a request")
	}
}

// 웹훅 Url 은 nil 이면 요청 없이 막고, StringPtr("") 는 "url":"" 로 보낸다(끄기).
func TestResellerWebhookUrlRequired(t *testing.T) {
	captured := &resellerCaptured{}
	api := resellerMockAPI(t, captured, nil)
	if _, err := api.UpdateCommerceWebhook("a1", ResellerCommerceWebhookParams{Events: []string{"order.done"}}); err == nil {
		t.Fatal("nil commerce webhook url must fail")
	}
	if _, err := api.UpdateResellerWebhook(ResellerWebhookParams{RotateSecret: BoolPtr(true)}); err == nil {
		t.Fatal("nil reseller webhook url must fail")
	}
	if captured.method != "" {
		t.Fatal("nil url must not send a request")
	}
	if _, err := api.UpdateResellerWebhook(ResellerWebhookParams{Url: StringPtr("")}); err != nil {
		t.Fatal(err)
	}
	if string(captured.rawBody) != `{"url":""}` {
		t.Fatalf("empty url must be sent: %s", captured.rawBody)
	}
}

func TestResellerSubmitOnboardingWithoutIdempotencyKey(t *testing.T) {
	captured := &resellerCaptured{}
	api := resellerMockAPI(t, captured, nil)
	if _, err := api.SubmitSellerOnboarding("p1", ResellerOnboardingParams{PgAlias: "nicepay"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := captured.header["Idempotency-Key"]; ok {
		t.Fatal("Idempotency-Key must be omitted when blank")
	}
}

func TestResellerEmptyBodyAndArrayResponses(t *testing.T) {
	captured := &resellerCaptured{}
	api := resellerMockAPI(t, captured, func(req *http.Request) *http.Response {
		if strings.Contains(req.URL.Path, "agreements") {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`[{"code":"pg_terms","version":3}]`)), Header: http.Header{}}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("")), Header: http.Header{}}
	})
	res, err := api.TestDestroyProvider("p1")
	if err != nil {
		t.Fatal(err)
	}
	if res["http_status"] != 200 || len(res) != 1 {
		t.Fatalf("empty 200 must be success: %+v", res)
	}
	list, err := api.ListAgreements()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := captured.query["codes"]; ok {
		t.Fatal("codes must be omitted when empty")
	}
	items, ok := list["data"].([]interface{})
	if !ok || len(items) != 1 {
		t.Fatalf("array response must be wrapped in data: %+v", list)
	}
}

func TestResellerDownloadOnboardingDocument(t *testing.T) {
	captured := &resellerCaptured{}
	pdf := "%PDF-1.4 bytes"
	api := resellerMockAPI(t, captured, func(req *http.Request) *http.Response {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(pdf)), Header: http.Header{
			"Content-Type":        {"application/pdf"},
			"Content-Disposition": {`inline; filename="license.pdf"`},
		}}
	})
	file, err := api.DownloadOnboardingDocument("p1", "o1", "business_license")
	if err != nil {
		t.Fatal(err)
	}
	if captured.method != "GET" || captured.path != "/v2/reseller/seller/p1/onboarding/o1/documents/business_license" || len(captured.rawBody) != 0 {
		t.Fatalf("request mismatch: %s %s", captured.method, captured.path)
	}
	if string(file.Data) != pdf || file.ContentType != "application/pdf" || file.Filename != "license.pdf" || file.Error != nil {
		t.Fatalf("file mismatch: %+v", file)
	}

	failing := resellerMockAPI(t, captured, func(req *http.Request) *http.Response {
		return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader(`{"error_code":"PW_BUSINESS_LICENSE_NOT_FOUND","message":"없음"}`)),
			Header: http.Header{"Content-Type": {"application/json; charset=utf-8"}}}
	})
	file, err = failing.DownloadOnboardingDocument("p1", "o1", "business_license")
	if err != nil {
		t.Fatal(err)
	}
	if file.Data != nil || file.Error["error_code"] != "PW_BUSINESS_LICENSE_NOT_FOUND" || file.HTTPStatus != 404 {
		t.Fatalf("error mismatch: %+v", file)
	}
}

func TestResellerRequiredValues(t *testing.T) {
	captured := &resellerCaptured{}
	api := resellerMockAPI(t, captured, nil)
	calls := map[string]func() (APIResponse, error){
		"ListSellerApps.provider_id":      func() (APIResponse, error) { return api.ListSellerApps(ResellerSellerAppListParams{}) },
		"RevokeSellerAppKeyChain.target":  func() (APIResponse, error) { return api.RevokeSellerAppKeyChain("k1", "a1", "") },
		"ListKeyChainScopes.target":       func() (APIResponse, error) { return api.ListKeyChainScopes(" ") },
		"ReissueSellerAppKeys.app_id":     func() (APIResponse, error) { return api.ReissueSellerAppKeys("", "pg") },
		"ReissueSellerAppKeys.target":     func() (APIResponse, error) { return api.ReissueSellerAppKeys("a1", "") },
		"DownloadOnboardingDocument.kind": func() (APIResponse, error) { _, err := api.DownloadOnboardingDocument("p1", "o1", ""); return nil, err },
		"UpdateSellerOnboarding.onboarding_id": func() (APIResponse, error) {
			return api.UpdateSellerOnboarding("p1", "", ResellerOnboardingParams{})
		},
	}
	for name, call := range calls {
		captured.method = ""
		if _, err := call(); err == nil {
			t.Fatalf("%s: blank value must fail", name)
		}
		if captured.method != "" {
			t.Fatalf("%s: must not send a request", name)
		}
	}
}

func TestResellerQueryDropsEmptyValues(t *testing.T) {
	captured := &resellerCaptured{}
	api := resellerMockAPI(t, captured, nil)
	if _, err := api.LookupResellerBilling(&ResellerBillingParams{SAt: "", EAt: "2026-11-30"}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(captured.query, url.Values{"e_at": {"2026-11-30"}}) {
		t.Fatalf("query: %v", captured.query)
	}
	if _, err := api.ListSellerOnboardings("p1", ""); err != nil {
		t.Fatal(err)
	}
	if len(captured.query) != 0 {
		t.Fatalf("query: %v", captured.query)
	}
	if _, err := api.ListAgreements("", "pg_terms"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(captured.query, url.Values{"codes": {"pg_terms"}}) {
		t.Fatalf("query: %v", captured.query)
	}
}

func TestResellerDownloadJSONWith2xxIsError(t *testing.T) {
	captured := &resellerCaptured{}
	api := resellerMockAPI(t, captured, func(req *http.Request) *http.Response {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"error_code":"X","message":"파일 아님"}`)),
			Header: http.Header{"Content-Type": {"application/json"}}}
	})
	file, err := api.DownloadOnboardingDocument("p1", "o1", "business_license")
	if err != nil {
		t.Fatal(err)
	}
	if file.Data != nil || file.Error == nil || file.Error["error_code"] != "X" || file.HTTPStatus != 200 {
		t.Fatalf("2xx JSON must be an error: %+v", file)
	}

	noCode := resellerMockAPI(t, captured, func(req *http.Request) *http.Response {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"message":"준비 중","retry_after":3}`)),
			Header: http.Header{"Content-Type": {"application/json"}}}
	})
	file, err = noCode.DownloadOnboardingDocument("p1", "o1", "business_license")
	if err != nil {
		t.Fatal(err)
	}
	if file.Error["error_code"] != -100 || file.Error["message"] != "준비 중" || file.Error["retry_after"] != float64(3) {
		t.Fatalf("missing error_code must become -100: %+v", file.Error)
	}
}

// CreateSeller · CreateSellerApp 만 Timeout 을 15초로 늘리고, 다른 호출과 api.client 는 그대로 둔다.
func TestResellerCreateTimeout(t *testing.T) {
	remaining := func(timeout time.Duration, call func(api *Api)) (time.Duration, bool, *http.Client) {
		var left time.Duration
		var has bool
		client := &http.Client{Timeout: timeout, Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			var deadline time.Time
			deadline, has = req.Context().Deadline()
			if has {
				left = time.Until(deadline)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{}`)), Header: http.Header{}}, nil
		})}
		call(NewAPIWithClientKey("ck", "sk", client, "development"))
		return left, has, client
	}

	for name, call := range map[string]func(api *Api){
		"CreateSeller":    func(api *Api) { _, _ = api.CreateSeller(ResellerSellerCreateParams{PrimaryKey: "p"}) },
		"CreateSellerApp": func(api *Api) { _, _ = api.CreateSellerApp(ResellerSellerAppCreateParams{ProviderId: "p"}) },
	} {
		left, has, client := remaining(5*time.Second, call)
		if !has || left < 14*time.Second || left > 15*time.Second {
			t.Fatalf("%s: deadline must be ~15s, got %v (has=%v)", name, left, has)
		}
		if client.Timeout != 5*time.Second {
			t.Fatalf("%s: api client timeout must not change: %v", name, client.Timeout)
		}
		left, has, _ = remaining(30*time.Second, call)
		if !has || left < 29*time.Second {
			t.Fatalf("%s: longer timeout must be kept, got %v", name, left)
		}
		if _, has, _ = remaining(0, call); has {
			t.Fatalf("%s: zero timeout must stay unlimited", name)
		}
	}

	left, has, _ := remaining(5*time.Second, func(api *Api) { _, _ = api.ListSellers(nil) })
	if !has || left > 5*time.Second {
		t.Fatalf("other calls keep the client timeout, got %v", left)
	}
}

func TestResellerOnboardingExtraKeepsLargeNumbers(t *testing.T) {
	captured := &resellerCaptured{}
	api := resellerMockAPI(t, captured, nil)
	big := int64(9007199254740993) // 2^53 + 1
	if _, err := api.SubmitSellerOnboarding("p1", ResellerOnboardingParams{
		PgAlias: "nicepay", Extra: map[string]interface{}{"bank_code": "004"},
		BusinessLicense: map[string]interface{}{"seq": big},
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(captured.rawBody), `"seq":9007199254740993`) {
		t.Fatalf("large number must be kept: %s", captured.rawBody)
	}
}
