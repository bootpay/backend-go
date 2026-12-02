package bootpay

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// 마켓플레이스(리셀러) API — /v2/reseller/*
// 리셀러 본인의 client_key/secret_key 로 만든 클라이언트(NewAPIWithClientKey)에서 부른다.
// 하위 가맹점의 키(application_id/private_key)로는 부르지 않는다.
// 가맹점 생성 · 프로젝트 생성은 10초 가까이 걸릴 수 있어, 그 두 호출만 Timeout 을 15초 이상으로 늘려 보낸다.
// @comment_by ehowlsla

// resellerCreateMinTimeout 은 CreateSeller · CreateSellerApp 에만 적용하는 최소 Timeout 이다.
const resellerCreateMinTimeout = 15 * time.Second

// ResellerResource 는 resources[] 원소다. Status 는 결제수단 갱신(UpdateSellerPaymentResources)에서만 받는다.
type ResellerResource struct {
	Pg       string            `json:"pg"`
	Method   string            `json:"method"`
	Sandbox  *bool             `json:"sandbox,omitempty"`
	Resource map[string]string `json:"resource,omitempty"`
	Status   string            `json:"status,omitempty"`
}

// ResellerProject 는 가맹점 생성 때 함께 만들 프로젝트다. 비우면 서버 기본값.
type ResellerProject struct {
	Name     string `json:"name,omitempty"`
	Unit     string `json:"unit,omitempty"`
	Real     string `json:"real,omitempty"`
	Timezone string `json:"timezone,omitempty"`
	Desc     string `json:"desc,omitempty"`
}

// ResellerSellerCreateParams — POST reseller/seller
type ResellerSellerCreateParams struct {
	PrimaryKey  string             `json:"primary_key"`
	CompanyName string             `json:"company_name"`
	Email       string             `json:"email"`
	OwnerName   string             `json:"owner_name,omitempty"`
	ManagerName string             `json:"manager_name,omitempty"`
	RegistNo    string             `json:"regist_no,omitempty"`
	Phone       string             `json:"phone,omitempty"`
	Homepage    string             `json:"homepage,omitempty"`
	Zip         string             `json:"zip,omitempty"`
	Address1    string             `json:"address1,omitempty"`
	Address2    string             `json:"address2,omitempty"`
	SendEmail   *bool              `json:"send_email,omitempty"`
	Project     *ResellerProject   `json:"project,omitempty"`
	Resources   []ResellerResource `json:"resources,omitempty"`
}

// ResellerSellerUpdateParams — PUT reseller/seller/:provider_id
// 보낸 키만 바뀐다. nil 은 보내지 않고, StringPtr("") 는 그 값을 비운다(company_name 제외).
type ResellerSellerUpdateParams struct {
	CompanyName            *string `json:"company_name,omitempty"`
	Email                  *string `json:"email,omitempty"`
	RegistNo               *string `json:"regist_no,omitempty"`
	OwnerName              *string `json:"owner_name,omitempty"`
	ManagerName            *string `json:"manager_name,omitempty"`
	Phone                  *string `json:"phone,omitempty"`
	Homepage               *string `json:"homepage,omitempty"`
	Zip                    *string `json:"zip,omitempty"`
	Address1               *string `json:"address1,omitempty"`
	Address2               *string `json:"address2,omitempty"`
	MailOrderSalesNumber   *string `json:"mail_order_sales_number,omitempty"`
	InformationManagerName *string `json:"information_manager_name,omitempty"`
	BizTel                 *string `json:"biz_tel,omitempty"`
	BizEmail               *string `json:"biz_email,omitempty"`
}

// ResellerPageParams — 목록 page/limit. 0 이면 보내지 않는다(서버 기본 1 · 20).
type ResellerPageParams struct {
	Page  int
	Limit int
}

// ResellerSellerAppListParams — GET reseller/seller/app
type ResellerSellerAppListParams struct {
	ProviderId string
	Page       int
	Limit      int
}

// ResellerSellerAppCreateParams — POST reseller/seller/app. 빈 값은 보내지 않아 서버 기본값(기본프로젝트 · KRW · 비실물 · Asia/Seoul)을 쓴다.
type ResellerSellerAppCreateParams struct {
	ProviderId string             `json:"provider_id"`
	Name       string             `json:"name,omitempty"`
	Desc       string             `json:"desc,omitempty"`
	Unit       string             `json:"unit,omitempty"`
	Real       string             `json:"real,omitempty"`
	Timezone   string             `json:"timezone,omitempty"`
	Resources  []ResellerResource `json:"resources,omitempty"`
}

// ResellerCommerceWebhookParams — PUT reseller/seller/app/commerce/:app_id/webhook
// Url 은 필수다 — nil 이면 요청 없이 error, StringPtr("") 는 웹훅을 끈다. Events 가 nil 이면 보내지 않는다(서버 기본 = 전부).
type ResellerCommerceWebhookParams struct {
	Url    *string  `json:"url"`
	Events []string `json:"events,omitempty"`
}

// ResellerBillingParams — GET reseller/billing
type ResellerBillingParams struct {
	SAt   string
	EAt   string
	Page  int
	Limit int
}

// ResellerKeyChainCreateParams — POST reseller/seller/app/key-chain
type ResellerKeyChainCreateParams struct {
	AppId        string   `json:"app_id"`
	Target       string   `json:"target"`
	Name         string   `json:"name"`
	IsSupervisor *bool    `json:"is_supervisor,omitempty"`
	ApiScopes    []string `json:"api_scopes,omitempty"`
	ExpiresAt    string   `json:"expires_at,omitempty"`
}

// ResellerMemberInviteParams — POST reseller/invite. invite_type 은 보내지 않는다.
type ResellerMemberInviteParams struct {
	AppId         string `json:"app_id"`
	Email         string `json:"email"`
	Level         string `json:"level,omitempty"`
	ProviderLevel string `json:"provider_level,omitempty"`
}

// ResellerBrand — 등록 폼 브랜드
type ResellerBrand struct {
	Name    string `json:"name,omitempty"`
	LogoUrl string `json:"logo_url,omitempty"`
}

// ResellerOnboardingSessionParams — POST reseller/seller/:provider_id/onboarding/session
type ResellerOnboardingSessionParams struct {
	Kind           string                 `json:"kind"`
	Mode           string                 `json:"mode,omitempty"`
	PgWaitId       string                 `json:"pg_wait_id,omitempty"`
	AllowedPgs     []string               `json:"allowed_pgs,omitempty"`
	AllowedMethods []string               `json:"allowed_methods,omitempty"`
	AppId          string                 `json:"app_id,omitempty"`
	Prefill        map[string]interface{} `json:"prefill,omitempty"`
	Locked         []string               `json:"locked,omitempty"`
	ReturnUrl      string                 `json:"return_url,omitempty"`
	Brand          *ResellerBrand         `json:"brand,omitempty"`
}

// ResellerAgreementSigner — 동의 서명자
type ResellerAgreementSigner struct {
	Name  string `json:"name,omitempty"`
	Phone string `json:"phone,omitempty"`
}

// ResellerAgreement — 약관 동의 증빙 1건
type ResellerAgreement struct {
	Code     string                   `json:"code"`
	Version  int                      `json:"version"`
	AgreedAt string                   `json:"agreed_at"`
	Ip       string                   `json:"ip"`
	Signer   *ResellerAgreementSigner `json:"signer,omitempty"`
}

// ResellerOnboardingParams — PG 신청서 접수(SubmitSellerOnboarding) · 보완(UpdateSellerOnboarding) 본문.
// 빈 값은 보내지 않는다(보완은 보낸 칸만 바뀐다). 숫자 칸(SellerType · RealType)은 0 도 의미가 있어 pointer 다.
// 표에 없는 신청서 칸(service_name · bank_code · expect_mid …)은 Extra 에 넣는다.
type ResellerOnboardingParams struct {
	PgAlias               string                 `json:"pg_alias,omitempty"`
	Agreements            []ResellerAgreement    `json:"agreements,omitempty"`
	FileIds               []string               `json:"file_ids,omitempty"`
	BusinessLicense       map[string]interface{} `json:"business_license,omitempty"`
	RemoveBusinessLicense *bool                  `json:"remove_business_license,omitempty"`
	CompanyName           string                 `json:"company_name,omitempty"`
	SellerType            *int                   `json:"seller_type,omitempty"`
	RegistNo              string                 `json:"regist_no,omitempty"`
	CorpRegNo             string                 `json:"corp_reg_no,omitempty"`
	OwnerName             string                 `json:"owner_name,omitempty"`
	BusinessType          string                 `json:"business_type,omitempty"`
	BusinessItem          string                 `json:"business_item,omitempty"`
	BizEmail              string                 `json:"biz_email,omitempty"`
	BizTel                string                 `json:"biz_tel,omitempty"`
	Name                  string                 `json:"name,omitempty"`
	Email                 string                 `json:"email,omitempty"`
	Phone                 string                 `json:"phone,omitempty"`
	SiteUrl               string                 `json:"site_url,omitempty"`
	RealType              *int                   `json:"real_type,omitempty"`
	Extra                 map[string]interface{} `json:"-"`
	// IdempotencyKey 는 접수(SubmitSellerOnboarding)에서만 Idempotency-Key 헤더로 보낸다.
	IdempotencyKey string `json:"-"`
}

// MarshalJSON 은 Extra 의 칸을 본문에 합친다. 이름이 겹치면 구조체 필드가 우선한다.
func (p ResellerOnboardingParams) MarshalJSON() ([]byte, error) {
	type plain ResellerOnboardingParams
	raw, err := json.Marshal(plain(p))
	if err != nil || len(p.Extra) == 0 {
		return raw, err
	}
	merged := map[string]interface{}{}
	for k, v := range p.Extra {
		merged[k] = v
	}
	// UseNumber 로 풀어야 2^53 을 넘는 숫자가 float64 로 깎이지 않는다.
	fields := map[string]interface{}{}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&fields); err != nil {
		return nil, err
	}
	for k, v := range fields {
		merged[k] = v
	}
	return json.Marshal(merged)
}

// ResellerFileGrantParams — POST reseller/seller/:provider_id/files/grant
type ResellerFileGrantParams struct {
	Kind  string `json:"kind"`
	AppId string `json:"app_id,omitempty"`
}

// ResellerWebhookParams — PUT reseller/webhook. 보낸 값으로 설정 전체를 바꾼다.
// Url 은 필수다 — nil 이면 요청 없이 error, StringPtr("") 는 끈다. 비밀만 바꿀 때도 지금 Url · Events 를 함께 넣는다.
type ResellerWebhookParams struct {
	Url          *string  `json:"url"`
	Events       []string `json:"events,omitempty"`
	RotateSecret *bool    `json:"rotate_secret,omitempty"`
}

// ResellerDocumentFile 은 서류 원문 내려받기 결과다.
// 성공이면 Data · ContentType · Filename 이 차고 Error 는 nil, 실패면 Error 에 오류 응답이 담긴다(error_code 가 없으면 -100).
// 2xx 라도 Content-Type 이 JSON 이면 파일이 아니라 오류로 본다.
type ResellerDocumentFile struct {
	Data        []byte
	ContentType string
	Filename    string
	HTTPStatus  int
	Error       APIResponse
}

// IntPtr returns a pointer to v (0 을 보내야 하는 숫자 칸용).
func IntPtr(v int) *int {
	return &v
}

func resellerPathSegment(name string, value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return "", errors.New("bootpay: " + name + " is required")
	}
	return url.PathEscape(value), nil
}

func resellerRequired(name string, value string) error {
	if strings.TrimSpace(value) == "" {
		return errors.New("bootpay: " + name + " is required")
	}
	return nil
}

func resellerSetInt(query url.Values, key string, value int) {
	if value != 0 {
		query.Set(key, strconv.Itoa(value))
	}
}

func resellerSetString(query url.Values, key string, value string) {
	if value != "" {
		query.Set(key, value)
	}
}

// resellerClient 는 Timeout 이 minTimeout 보다 짧으면(0 = 무제한은 그대로) 그 호출에만 쓸 복사본을 돌려준다.
// 복사본은 Transport 를 공유하고, api.client 자체는 바꾸지 않는다.
func (api *Api) resellerClient(minTimeout time.Duration) *http.Client {
	if minTimeout == 0 || api.client.Timeout == 0 || api.client.Timeout >= minTimeout {
		return api.client
	}
	extended := *api.client
	extended.Timeout = minTimeout
	return &extended
}

// resellerSend 는 리셀러 요청을 보내고 원 응답을 돌려준다. GET · DELETE 는 body 를 nil 로 넘겨 본문을 싣지 않는다.
func (api *Api) resellerSend(client *http.Client, method string, path string, query url.Values, body interface{}, headers map[string]string) (*http.Response, error) {
	uri := "/" + path
	if encoded := query.Encode(); encoded != "" {
		uri += "?" + encoded
	}
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewBuffer(payload)
	}
	req, err := api.NewRequest(method, uri, reader)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	return client.Do(req)
}

// resellerDecode 는 JSON 응답을 APIResponse 로 바꾼다. 빈 본문은 빈 맵, 최상위 배열은 data 로 감싼다.
func resellerDecode(res *http.Response) (APIResponse, error) {
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return APIResponse{}, err
	}
	result := APIResponse{}
	if len(bytes.TrimSpace(raw)) > 0 {
		var decoded interface{}
		if json.Unmarshal(raw, &decoded) == nil {
			switch v := decoded.(type) {
			case map[string]interface{}:
				result = v
			case []interface{}:
				result["data"] = v
			}
		}
	}
	result["http_status"] = res.StatusCode
	return result, nil
}

func (api *Api) resellerRequest(method string, path string, query url.Values, body interface{}, headers map[string]string) (APIResponse, error) {
	return api.resellerRequestWith(api.client, method, path, query, body, headers)
}

func (api *Api) resellerRequestWith(client *http.Client, method string, path string, query url.Values, body interface{}, headers map[string]string) (APIResponse, error) {
	res, err := api.resellerSend(client, method, path, query, body, headers)
	if err != nil {
		return APIResponse{}, err
	}
	defer res.Body.Close()
	return resellerDecode(res)
}

// CreateSeller 하위 가맹점 + 기본 프로젝트 + 첫 결제수단을 만든다.
// POST /v2/reseller/seller
func (api *Api) CreateSeller(params ResellerSellerCreateParams) (APIResponse, error) {
	return api.resellerRequestWith(api.resellerClient(resellerCreateMinTimeout), http.MethodPost, "reseller/seller", nil, params, nil)
}

// ListSellers 하위 가맹점 목록.
// GET /v2/reseller/seller
func (api *Api) ListSellers(params *ResellerPageParams) (APIResponse, error) {
	query := url.Values{}
	if params != nil {
		resellerSetInt(query, "page", params.Page)
		resellerSetInt(query, "limit", params.Limit)
	}
	return api.resellerRequest(http.MethodGet, "reseller/seller", query, nil, nil)
}

// LookupSeller 하위 가맹점 조회.
// GET /v2/reseller/seller/:provider_id
func (api *Api) LookupSeller(providerId string) (APIResponse, error) {
	id, err := resellerPathSegment("provider_id", providerId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodGet, "reseller/seller/"+id, nil, nil, nil)
}

// UpdateSeller 하위 가맹점 정보 수정 — 넘긴 필드만 보낸다.
// PUT /v2/reseller/seller/:provider_id
func (api *Api) UpdateSeller(providerId string, params ResellerSellerUpdateParams) (APIResponse, error) {
	id, err := resellerPathSegment("provider_id", providerId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodPut, "reseller/seller/"+id, nil, params, nil)
}

// LookupResellerMe 리셀러 본인 계약 · 웹훅 · 프로젝트 키 조회.
// GET /v2/reseller/me
func (api *Api) LookupResellerMe() (APIResponse, error) {
	return api.resellerRequest(http.MethodGet, "reseller/me", nil, nil, nil)
}

// ListSellerApps 하위 가맹점의 프로젝트 목록.
// GET /v2/reseller/seller/app?provider_id=
func (api *Api) ListSellerApps(params ResellerSellerAppListParams) (APIResponse, error) {
	if err := resellerRequired("provider_id", params.ProviderId); err != nil {
		return APIResponse{}, err
	}
	query := url.Values{}
	query.Set("provider_id", params.ProviderId)
	resellerSetInt(query, "page", params.Page)
	resellerSetInt(query, "limit", params.Limit)
	return api.resellerRequest(http.MethodGet, "reseller/seller/app", query, nil, nil)
}

// LookupSellerApp 프로젝트 조회.
// GET /v2/reseller/seller/app/:app_id
func (api *Api) LookupSellerApp(appId string) (APIResponse, error) {
	id, err := resellerPathSegment("app_id", appId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodGet, "reseller/seller/app/"+id, nil, nil, nil)
}

// CreateSellerApp 하위 가맹점에 프로젝트를 만든다.
// POST /v2/reseller/seller/app
func (api *Api) CreateSellerApp(params ResellerSellerAppCreateParams) (APIResponse, error) {
	return api.resellerRequestWith(api.resellerClient(resellerCreateMinTimeout), http.MethodPost, "reseller/seller/app", nil, params, nil)
}

// RetrySellerAppCommerce 커머스 프로젝트 연결을 다시 시도한다(본문 없음, 멱등).
// PUT /v2/reseller/seller/app/commerce/:app_id
func (api *Api) RetrySellerAppCommerce(appId string) (APIResponse, error) {
	id, err := resellerPathSegment("app_id", appId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodPut, "reseller/seller/app/commerce/"+id, nil, nil, nil)
}

// LookupCommerceWebhook 하위 프로젝트 커머스 웹훅 조회.
// GET /v2/reseller/seller/app/commerce/:app_id/webhook
func (api *Api) LookupCommerceWebhook(appId string) (APIResponse, error) {
	id, err := resellerPathSegment("app_id", appId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodGet, "reseller/seller/app/commerce/"+id+"/webhook", nil, nil, nil)
}

// UpdateCommerceWebhook 하위 프로젝트 커머스 웹훅 설정.
// PUT /v2/reseller/seller/app/commerce/:app_id/webhook
func (api *Api) UpdateCommerceWebhook(appId string, params ResellerCommerceWebhookParams) (APIResponse, error) {
	id, err := resellerPathSegment("app_id", appId)
	if err != nil {
		return APIResponse{}, err
	}
	if params.Url == nil {
		return APIResponse{}, errors.New("bootpay: url is required")
	}
	return api.resellerRequest(http.MethodPut, "reseller/seller/app/commerce/"+id+"/webhook", nil, params, nil)
}

// ListSellerAppPaymentMethods 프로젝트의 결제수단 목록 · 잠금 상태.
// GET /v2/reseller/seller/app/:app_id/payment-methods
func (api *Api) ListSellerAppPaymentMethods(appId string) (APIResponse, error) {
	id, err := resellerPathSegment("app_id", appId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodGet, "reseller/seller/app/"+id+"/payment-methods", nil, nil, nil)
}

// ListPgs 붙일 수 있는 PG · 결제수단 · 필요한 키. pg 를 주면 그 PG 만.
// GET /v2/reseller/pgs
func (api *Api) ListPgs(pg string) (APIResponse, error) {
	query := url.Values{}
	resellerSetString(query, "pg", pg)
	return api.resellerRequest(http.MethodGet, "reseller/pgs", query, nil, nil)
}

// UpdateSellerAppPaymentLock 리셀러 결제 설정 잠금.
// PUT /v2/reseller/seller/app/:app_id/payment-lock
func (api *Api) UpdateSellerAppPaymentLock(appId string, locked bool) (APIResponse, error) {
	id, err := resellerPathSegment("app_id", appId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodPut, "reseller/seller/app/"+id+"/payment-lock", nil, map[string]bool{"locked": locked}, nil)
}

// LookupResellerBilling 알림톡 이용료 선불 잔액 · 대납 현황.
// GET /v2/reseller/billing
func (api *Api) LookupResellerBilling(params *ResellerBillingParams) (APIResponse, error) {
	query := url.Values{}
	if params != nil {
		resellerSetString(query, "s_at", params.SAt)
		resellerSetString(query, "e_at", params.EAt)
		resellerSetInt(query, "page", params.Page)
		resellerSetInt(query, "limit", params.Limit)
	}
	return api.resellerRequest(http.MethodGet, "reseller/billing", query, nil, nil)
}

// ListSellerAppKeyChains 프로젝트의 PG · 커머스 키 목록.
// GET /v2/reseller/seller/app/key-chain/:app_id
func (api *Api) ListSellerAppKeyChains(appId string) (APIResponse, error) {
	id, err := resellerPathSegment("app_id", appId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodGet, "reseller/seller/app/key-chain/"+id, nil, nil, nil)
}

// CreateSellerAppKeyChain 키 발급 — 응답의 secret_key 는 이때만 평문이다.
// POST /v2/reseller/seller/app/key-chain
func (api *Api) CreateSellerAppKeyChain(params ResellerKeyChainCreateParams) (APIResponse, error) {
	return api.resellerRequest(http.MethodPost, "reseller/seller/app/key-chain", nil, params, nil)
}

// RevokeSellerAppKeyChain 키 폐기(새 키 없이).
// DELETE /v2/reseller/seller/app/key-chain/:key_chain_id?app_id=&target=
func (api *Api) RevokeSellerAppKeyChain(keyChainId string, appId string, target string) (APIResponse, error) {
	id, err := resellerPathSegment("key_chain_id", keyChainId)
	if err != nil {
		return APIResponse{}, err
	}
	if err := resellerRequired("app_id", appId); err != nil {
		return APIResponse{}, err
	}
	if err := resellerRequired("target", target); err != nil {
		return APIResponse{}, err
	}
	query := url.Values{}
	query.Set("app_id", appId)
	query.Set("target", target)
	return api.resellerRequest(http.MethodDelete, "reseller/seller/app/key-chain/"+id, query, nil, nil)
}

// ListKeyChainScopes 키에 줄 수 있는 범위 목록. target 은 pg · commerce.
// GET /v2/reseller/scopes?target=
func (api *Api) ListKeyChainScopes(target string) (APIResponse, error) {
	if err := resellerRequired("target", target); err != nil {
		return APIResponse{}, err
	}
	query := url.Values{}
	query.Set("target", target)
	return api.resellerRequest(http.MethodGet, "reseller/scopes", query, nil, nil)
}

// ReissueSellerAppKeys 키 재발급 — 기존 키는 바로 막힌다.
// POST /v2/reseller/seller/app/keys/reissue
func (api *Api) ReissueSellerAppKeys(appId string, target string) (APIResponse, error) {
	if err := resellerRequired("app_id", appId); err != nil {
		return APIResponse{}, err
	}
	if err := resellerRequired("target", target); err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodPost, "reseller/seller/app/keys/reissue", nil,
		map[string]string{"app_id": appId, "target": target}, nil)
}

// UpdateSellerPaymentResources 결제수단 붙이기 · 키 교체 · 켜고 끄기(부분 갱신).
// 같은 pg+method 의 resource 는 통째로 덮어쓴다 — 필수 키를 전부 함께 보낸다.
// PATCH /v2/reseller/seller/app/resource/:app_id
func (api *Api) UpdateSellerPaymentResources(appId string, resources []ResellerResource) (APIResponse, error) {
	id, err := resellerPathSegment("app_id", appId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodPatch, "reseller/seller/app/resource/"+id, nil,
		map[string]interface{}{"resources": resources}, nil)
}

// MemberInvite 하위 프로젝트 멤버 초대.
// POST /v2/reseller/invite
func (api *Api) MemberInvite(params ResellerMemberInviteParams) (APIResponse, error) {
	return api.resellerRequest(http.MethodPost, "reseller/invite", nil, params, nil)
}

// CreateOnboardingSession 등록 폼 세션 — 응답 token 은 이때만 온다.
// POST /v2/reseller/seller/:provider_id/onboarding/session
func (api *Api) CreateOnboardingSession(providerId string, params ResellerOnboardingSessionParams) (APIResponse, error) {
	id, err := resellerPathSegment("provider_id", providerId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodPost, "reseller/seller/"+id+"/onboarding/session", nil, params, nil)
}

// ListSellerOnboardings 신청서 목록(최신 20건). onboardingId 를 주면 그 1건만.
// GET /v2/reseller/seller/:provider_id/onboarding
func (api *Api) ListSellerOnboardings(providerId string, onboardingId string) (APIResponse, error) {
	id, err := resellerPathSegment("provider_id", providerId)
	if err != nil {
		return APIResponse{}, err
	}
	query := url.Values{}
	resellerSetString(query, "onboarding_id", onboardingId)
	return api.resellerRequest(http.MethodGet, "reseller/seller/"+id+"/onboarding", query, nil, nil)
}

// SubmitSellerOnboarding 화면 없이 PG 신청서 접수. params.IdempotencyKey 는 Idempotency-Key 헤더로 간다.
// POST /v2/reseller/seller/:provider_id/onboarding
func (api *Api) SubmitSellerOnboarding(providerId string, params ResellerOnboardingParams) (APIResponse, error) {
	id, err := resellerPathSegment("provider_id", providerId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodPost, "reseller/seller/"+id+"/onboarding", nil, params,
		map[string]string{"Idempotency-Key": params.IdempotencyKey})
}

// UpdateSellerOnboarding 신청서 보완 · 재제출 — 보낸 칸만 바뀐다. Agreements 는 다시 받아 보낸다.
// params.IdempotencyKey 는 쓰지 않는다(접수에서만 헤더로 간다).
// PUT /v2/reseller/seller/:provider_id/onboarding/:onboarding_id
func (api *Api) UpdateSellerOnboarding(providerId string, onboardingId string, params ResellerOnboardingParams) (APIResponse, error) {
	pid, err := resellerPathSegment("provider_id", providerId)
	if err != nil {
		return APIResponse{}, err
	}
	oid, err := resellerPathSegment("onboarding_id", onboardingId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodPut, "reseller/seller/"+pid+"/onboarding/"+oid, nil, params, nil)
}

// CreateSellerFileGrant 사업자등록증 업로드 허가(10분). 업로드는 응답 upload_url 로 따로 한다.
// POST /v2/reseller/seller/:provider_id/files/grant
func (api *Api) CreateSellerFileGrant(providerId string, params ResellerFileGrantParams) (APIResponse, error) {
	id, err := resellerPathSegment("provider_id", providerId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodPost, "reseller/seller/"+id+"/files/grant", nil, params, nil)
}

// ListAgreements 동의 받을 약관. 응답은 최상위 배열이라 결과의 "data" 에 담긴다.
// GET /v2/reseller/agreements?codes=a,b
func (api *Api) ListAgreements(codes ...string) (APIResponse, error) {
	query := url.Values{}
	present := make([]string, 0, len(codes))
	for _, code := range codes {
		if code != "" {
			present = append(present, code)
		}
	}
	resellerSetString(query, "codes", strings.Join(present, ","))
	return api.resellerRequest(http.MethodGet, "reseller/agreements", query, nil, nil)
}

// ListOnboardingDocuments 신청서에 받은 서류 목록.
// GET /v2/reseller/seller/:provider_id/onboarding/:onboarding_id/documents
func (api *Api) ListOnboardingDocuments(providerId string, onboardingId string) (APIResponse, error) {
	pid, err := resellerPathSegment("provider_id", providerId)
	if err != nil {
		return APIResponse{}, err
	}
	oid, err := resellerPathSegment("onboarding_id", onboardingId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodGet, "reseller/seller/"+pid+"/onboarding/"+oid+"/documents", nil, nil, nil)
}

// DownloadOnboardingDocument 서류 원문 내려받기. 성공 본문은 파일 바이트(Data), 실패는 오류 응답(Error).
// GET /v2/reseller/seller/:provider_id/onboarding/:onboarding_id/documents/:kind
func (api *Api) DownloadOnboardingDocument(providerId string, onboardingId string, kind string) (ResellerDocumentFile, error) {
	pid, err := resellerPathSegment("provider_id", providerId)
	if err != nil {
		return ResellerDocumentFile{}, err
	}
	oid, err := resellerPathSegment("onboarding_id", onboardingId)
	if err != nil {
		return ResellerDocumentFile{}, err
	}
	k, err := resellerPathSegment("kind", kind)
	if err != nil {
		return ResellerDocumentFile{}, err
	}
	res, err := api.resellerSend(api.client, http.MethodGet, "reseller/seller/"+pid+"/onboarding/"+oid+"/documents/"+k, nil, nil,
		map[string]string{"Accept": "*/*"})
	if err != nil {
		return ResellerDocumentFile{}, err
	}
	defer res.Body.Close()
	contentType := res.Header.Get("Content-Type")
	file := ResellerDocumentFile{ContentType: contentType, HTTPStatus: res.StatusCode}
	if res.StatusCode < 200 || res.StatusCode >= 300 || strings.Contains(strings.ToLower(contentType), "json") {
		file.Error, err = resellerDecode(res)
		if err == nil {
			if _, ok := file.Error["error_code"]; !ok {
				file.Error["error_code"] = -100
			}
		}
		return file, err
	}
	file.Data, err = io.ReadAll(res.Body)
	if err != nil {
		return ResellerDocumentFile{}, err
	}
	if _, params, perr := mime.ParseMediaType(res.Header.Get("Content-Disposition")); perr == nil {
		file.Filename = params["filename"]
	}
	return file, nil
}

// LookupResellerWebhook 리셀러 웹훅 설정 조회.
// GET /v2/reseller/webhook
func (api *Api) LookupResellerWebhook() (APIResponse, error) {
	return api.resellerRequest(http.MethodGet, "reseller/webhook", nil, nil, nil)
}

// UpdateResellerWebhook 리셀러 웹훅 설정 — 보낸 값으로 전체를 바꾼다.
// PUT /v2/reseller/webhook
func (api *Api) UpdateResellerWebhook(params ResellerWebhookParams) (APIResponse, error) {
	if params.Url == nil {
		return APIResponse{}, errors.New("bootpay: url is required")
	}
	return api.resellerRequest(http.MethodPut, "reseller/webhook", nil, params, nil)
}

// LinkAlimtalkChannel 리셀러 알림톡 채널을 하위 프로젝트(1~20개)에 연결한다.
// POST /v2/reseller/alimtalk/channel/link
func (api *Api) LinkAlimtalkChannel(kspId string, appIds []string) (APIResponse, error) {
	return api.resellerRequest(http.MethodPost, "reseller/alimtalk/channel/link", nil,
		map[string]interface{}{"ksp_id": kspId, "app_ids": appIds}, nil)
}

// TestDestroyProvider 테스트로 만든 하위 가맹점 삭제 — 개발 환경 전용, 전체 권한 키만. 성공 본문은 비어 있다.
// DELETE /v2/reseller/test/seller/:provider_id
func (api *Api) TestDestroyProvider(providerId string) (APIResponse, error) {
	id, err := resellerPathSegment("provider_id", providerId)
	if err != nil {
		return APIResponse{}, err
	}
	return api.resellerRequest(http.MethodDelete, "reseller/test/seller/"+id, nil, nil, nil)
}
