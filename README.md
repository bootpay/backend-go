# Bootpay Go Server Side Library

부트페이 공식 Go 라이브러리입니다.

[![Go Reference](https://pkg.go.dev/badge/github.com/bootpay/backend-go/v2.svg)](https://pkg.go.dev/github.com/bootpay/backend-go/v2)

## 목차

- [설치하기](#설치하기)
- [PG API 사용하기](#사용하기)
- [API 목록](#api-목록)
  - [1. 토큰 발급](#1-토큰-발급)
  - [2. 결제 단건 조회](#2-결제-단건-조회)
  - [3. 결제 취소](#3-결제-취소-전액-취소--부분-취소)
  - [4. 자동/빌링/정기 결제](#4-자동빌링정기-결제)
    - [4-1. 카드 빌링키 발급](#4-1-카드-빌링키-발급)
    - [4-2. 계좌 빌링키 발급](#4-2-계좌-빌링키-발급)
    - [4-3. 결제 요청하기](#4-3-결제-요청하기)
    - [4-4. 결제 예약하기](#4-4-결제-예약하기)
    - [4-5. 예약 조회하기](#4-5-예약-조회하기)
    - [4-6. 예약 취소하기](#4-6-예약-취소하기)
    - [4-7. 빌링키 삭제하기](#4-7-빌링키-삭제하기)
    - [4-8. 빌링키 조회하기](#4-8-빌링키-조회하기)
  - [5. 회원 토큰 발급요청](#5-회원-토큰-발급요청)
  - [6. 서버 승인 요청](#6-서버-승인-요청)
  - [7. 본인 인증](#7-본인-인증)
    - [7-1. 본인인증 결과 조회](#7-1-본인인증-결과-조회)
    - [7-2. 본인인증 REST API 요청](#7-2-본인인증-rest-api-요청)
    - [7-3. 본인인증 승인](#7-3-본인인증-승인)
    - [7-4. 본인인증 SMS 재전송](#7-4-본인인증-sms-재전송)
  - [8. 에스크로](#8-에스크로-이용시-pg사로-배송정보-보내기)
  - [9. 현금영수증](#9-현금영수증)
    - [9-1. 현금영수증 발행하기](#9-1-현금영수증-발행하기)
    - [9-2. 현금영수증 발행 취소](#9-2-현금영수증-발행-취소)
    - [9-3. 별건 현금영수증 발행](#9-3-별건-현금영수증-발행)
    - [9-4. 별건 현금영수증 발행 취소](#9-4-별건-현금영수증-발행-취소)
- [Commerce API 사용하기](#10-commerce-api)
  - [10-1. Commerce API 초기화](#10-1-commerce-api-초기화)
  - [10-2. 사용자 관리](#10-2-사용자-관리)
  - [10-3. 상품 관리](#10-3-상품-관리)
  - [10-4. 주문 관리](#10-4-주문-관리)
  - [10-5. 정기구독 관리](#10-5-정기구독-관리)
  - [10-6. 청구서 관리](#10-6-청구서-관리)
  - [10-7. 알림톡](#10-7-알림톡)
  - [10-8. 게시판 (FAQ · 공지사항 · 문의 · 상품평)](#10-8-게시판-faq--공지사항--문의--상품평)
- [11. 마켓플레이스(리셀러) API](#11-마켓플레이스리셀러-api)
- [Example 프로젝트](#example-프로젝트)
- [Documentation](#documentation)
- [기술문의](#기술문의)
- [License](#license)

---

## 설치하기

```bash
go get -u github.com/bootpay/backend-go/v2
```

---

#
## 환경변수 설정

예제와 테스트는 각 SDK 루트의 `.env` 파일을 우선 읽습니다. 먼저 `.env.example`을 복사한 뒤 필요한 키만 변경하세요. `.env`는 gitignore 처리되어 커밋되지 않습니다.

```bash
cp .env.example .env
# BOOTPAY_ENV=production 또는 development
```

주요 변수:

```env
BOOTPAY_ENV=production
BOOTPAY_PG_CLIENT_KEY_PROD=...
BOOTPAY_PG_SECRET_KEY_PROD=...
BOOTPAY_PG_CLIENT_KEY_DEV=...
BOOTPAY_PG_SECRET_KEY_DEV=...
BOOTPAY_COMMERCE_CLIENT_KEY_PROD=...
BOOTPAY_COMMERCE_SECRET_KEY_PROD=...
BOOTPAY_COMMERCE_CLIENT_KEY_PROD=...
BOOTPAY_COMMERCE_SECRET_KEY_PROD=...
```

변수가 없으면 SDK 테스트용 기본값(NodeJS 기준 ck/sk)으로 fallback 합니다.

# 사용하기

```go
import (
    bootpay "github.com/bootpay/backend-go/v2"
)

func main() {
    // 권장: client_key/secret_key 방식
    api := bootpay.NewAPIWithClientKey(
        os.Getenv("BOOTPAY_PG_CLIENT_KEY_PROD"),
        os.Getenv("BOOTPAY_PG_SECRET_KEY_PROD"),
        nil,  // http.Client (nil이면 기본값 사용)
        "",   // mode: "", "development", "test", "stage"
    )
    // legacy application_id/private_key 방식도 NewAPI로 계속 지원됩니다.

    // 토큰 발급
    token, err := api.GetToken()
    if err != nil {
        panic(err)
    }
    fmt.Println(token)
}
```

### 환경 설정

| Mode | Base URL |
|------|----------|
| `""` (기본값) | `https://api.bootpay.co.kr/v2` |
| `"development"` | `https://dev-api.bootpay.co.kr/v2` |
| `"test"` | `https://test-api.bootpay.co.kr/v2` |
| `"stage"` | `https://stage-api.bootpay.co.kr/v2` |

---

## API 목록

### 1. 토큰 발급

부트페이와 서버간 통신을 하기 위해서는 부트페이 서버로부터 토큰을 발급받아야 합니다.
발급된 토큰은 **30분간 유효**하며, 30분이 지날 경우 토큰 발급 함수를 재호출 해주셔야 합니다.

```go
func GetToken(api *bootpay.Api) {
    token, err := api.GetToken()
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(token)
}
```

---

### 2. 결제 단건 조회

결제창 및 정기결제에서 승인/취소된 결제건에 대하여 올바른 결제건인지 서버간 통신으로 결제검증을 합니다.

```go
func GetReceipt(api *bootpay.Api) {
    receiptId := "62afc194e38c300021b345d4"
    receipt, err := api.GetReceipt(receiptId)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(receipt)
}
```

---

### 3. 결제 취소 (전액 취소 / 부분 취소)

`CancelPrice`를 지정하지 않으면 전액취소 됩니다.

**주의사항:**
- 휴대폰 결제의 경우 이월될 경우 이통사 정책상 취소되지 않습니다
- 정산받으실 금액보다 취소금액이 클 경우 PG사 정책상 취소되지 않을 수 있습니다
- 가상계좌의 경우 CMS 특약이 되어있지 않으면 취소되지 않습니다

**부분취소 지원 PG사:** 이니시스, KCP, 다날, 페이레터, 나이스페이, 카카오페이, 페이코

```go
func ReceiptCancel(api *bootpay.Api) {
    payload := bootpay.CancelData{
        ReceiptId:      "62afc3c5cf9f6d001b7d101a",
        CancelId:       fmt.Sprintf("%d", time.Now().UnixMilli()), // 중복 취소 방지용
        CancelUsername: "관리자",
        CancelMessage:  "테스트 결제 취소",
        // CancelPrice:  500,  // 부분 취소시 금액 지정
        // CancelTaxFree: 0,   // 부분 취소시 면세 금액
    }

    result, err := api.ReceiptCancel(payload)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

---

### 4. 자동/빌링/정기 결제

#### 4-1. 카드 빌링키 발급

REST API 방식으로 고객으로부터 카드 정보를 전달하여 PG사에게 빌링키를 발급받습니다.

```go
func GetBillingKey(api *bootpay.Api) {
    payload := bootpay.BillingKeyPayload{
        SubscriptionId:  fmt.Sprintf("%d", time.Now().UnixMilli()),
        Pg:              "nicepay",
        OrderName:       "정기결제 테스트 아이템",
        CardNo:          "5570********1074",
        CardPw:          "**",
        CardExpireYear:  "**",
        CardExpireMonth: "**",
        CardIdentityNo:  "",
    }

    billingKey, err := api.GetBillingKey(payload)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(billingKey)
}
```

#### 4-2. 계좌 빌링키 발급

고객의 계좌 정보로 빌링키 발급을 요청합니다. 출금동의 확인 절차까지 진행해야 빌링키가 발급됩니다.

**Step 1: 빌링키 발급 요청**
```go
func RequestSubscribeAutomaticTransferBillingKey(api *bootpay.Api) {
    payload := bootpay.BillingKeyPayload{
        SubscriptionId:        fmt.Sprintf("%d", time.Now().UnixMilli()),
        Pg:                    "nicepay",
        OrderName:             "정기결제 테스트 아이템",
        Username:              "홍길동",
        AuthType:              "ARS",  // "ARS" 또는 "간편인증"
        BankName:              "국민",
        BankAccount:           "6756123412342472",
        IdentityNo:            "901014",
        CashReceiptType:       "소득공제",  // "소득공제" 또는 "지출증빙"
        CashReceiptIdentityNo: "01012341234",
        Phone:                 "01012341234",
    }

    result, err := api.RequestSubscribeAutomaticTransferBillingKey(payload)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

**Step 2: 출금 동의 확인**
```go
func PublishAutomaticTransferBillingKey(api *bootpay.Api) {
    receiptId := "6655069ca691573f1bb9c28a"

    result, err := api.PublishAutomaticTransferBillingKey(receiptId)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)  // 빌링키 발급됨
}
```

#### 4-3. 결제 요청하기

발급된 빌링키로 원하는 시점에 원하는 금액으로 결제 승인 요청을 합니다.

```go
func RequestSubscribe(api *bootpay.Api) {
    payload := bootpay.SubscribePayload{
        BillingKey: "62afc52dcf9f6d001d7d1035",
        OrderName:  "정기결제 테스트",
        OrderId:    fmt.Sprintf("%d", time.Now().UnixMilli()),
        Price:      1000,
        Items: []bootpay.Item{
            {
                Name:  "테스트 상품",
                Qty:   1,
                Id:    "item_1",
                Price: 1000,
            },
        },
    }

    result, err := api.RequestSubscribe(payload)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 4-4. 결제 예약하기

빌링키 발급 이후 원하는 시점에 결제를 예약할 수 있습니다. (빌링키당 최대 10건)

```go
func ReserveSubscribe(api *bootpay.Api) {
    reserveTime := time.Now().Add(time.Minute * 10).Format("2006-01-02T15:04:05-07:00")

    payload := bootpay.SubscribePayload{
        BillingKey:       "62aff193cf9f6d001a7d10be",
        OrderName:        "정기결제 테스트",
        OrderId:          fmt.Sprintf("%d", time.Now().UnixMilli()),
        ReserveExecuteAt: reserveTime,
        Price:            1000,
    }

    result, err := api.ReserveSubscribe(payload)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 4-5. 예약 조회하기

```go
func ReserveSubscribeLookup(api *bootpay.Api) {
    reserveId := "6490149ca575b40024f0b70d"

    result, err := api.ReserveSubscribeLookup(reserveId)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 4-6. 예약 취소하기

```go
func ReserveCancel(api *bootpay.Api) {
    reserveId := "62aff2a0cf9f6d001a7d10c4"

    result, err := api.ReserveCancelSubscribe(reserveId)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 4-7. 빌링키 삭제하기

발급된 빌링키를 삭제합니다. 삭제하더라도 예약된 결제건은 취소되지 않습니다.

```go
func DestroyBillingKey(api *bootpay.Api) {
    billingKey := "62afc52dcf9f6d001d7d1035"

    result, err := api.DestroyBillingKey(billingKey)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 4-8. 빌링키 조회하기

클라이언트에서 빌링키 발급시, 보안상 클라이언트 이벤트에 빌링키를 전달해주지 않습니다.

**receiptId로 조회:**
```go
func LookupBillingKey(api *bootpay.Api) {
    receiptId := "62afccb3cf9f6d001b7d101d"

    result, err := api.LookupBillingKey(receiptId)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

**billingKey로 조회:**
```go
func LookupBillingKeyByKey(api *bootpay.Api) {
    billingKey := "66542dfb4d18d5fc7b43e1b6"

    result, err := api.LookupBillingKeyByKey(billingKey)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

---

### 5. 회원 토큰 발급요청

ㅇㅇ페이 사용을 위해 가맹점 회원의 토큰을 발급합니다.

```go
func GetUserToken(api *bootpay.Api) {
    payload := bootpay.EasyUserTokenPayload{
        UserId: "user_1234",
        Email:  "test1234@gmail.com",
        Name:   "홍길동",
        Gender: 0,
        Birth:  "19861014",
        Phone:  "01012345678",
    }

    result, err := api.GetUserToken(payload)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

또는 간단하게:

```go
func RequestUserToken(api *bootpay.Api) {
    payload := bootpay.UserTokenRequest{
        UserId: "gosomi1",
        Phone:  "01012345678",
    }

    result, err := api.RequestUserToken(payload)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

---

### 6. 서버 승인 요청

결제승인 방식은 클라이언트 승인 방식과 서버 승인 방식 2가지가 있습니다.

**서버 승인이 필요한 경우:**
1. 100% 안정적인 결제 후 고객 안내가 필요한 경우
2. 단일 트랜잭션 개념이 필요한 경우 (재고 파악이 중요한 커머스)

```go
func ServerConfirm(api *bootpay.Api) {
    receiptId := "62afda41cf9f6d001f7d105f"

    result, err := api.ServerConfirm(receiptId)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

---

### 7. 본인 인증

#### 7-1. 본인인증 결과 조회

다날 본인인증 후 결과값을 조회합니다.

```go
func Certificate(api *bootpay.Api) {
    receiptId := "6285ffa6cf9f6d0022c4346b"

    result, err := api.Certificate(receiptId)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 7-2. 본인인증 REST API 요청

```go
func RequestAuthentication(api *bootpay.Api) {
    authData := bootpay.Authentication{
        Pg:               "다날",
        Method:           "본인인증",
        Username:         "홍길동",
        IdentityNo:       "9001011",  // 생년월일 + 주민번호 뒷 1자리
        Carrier:          "SKT",      // SKT, KT, LGU+, SKT_MVNO, KT_MVNO, LGU+_MVNO
        Phone:            "01012345678",
        SiteUrl:          "https://www.example.com",
        OrderName:        "회원 본인인증",
        AuthenticationId: fmt.Sprintf("%d", time.Now().UnixMilli()),
        ClientIp:         "127.0.0.1",
        AuthenticateType: "sms",  // "sms" 또는 "pass"
    }

    result, err := api.RequestAuthentication(authData)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 7-3. 본인인증 승인

```go
func ConfirmAuthentication(api *bootpay.Api) {
    authParams := bootpay.AuthenticationParams{
        ReceiptId: "636a020d1fc1920373e6d8ff",
        Otp:       "613026",
    }

    result, err := api.ConfirmAuthentication(authParams)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 7-4. 본인인증 SMS 재전송

```go
func RealarmAuthentication(api *bootpay.Api) {
    authParams := bootpay.AuthenticationParams{
        ReceiptId: "636a020d1fc1920373e6d8ff",
    }

    result, err := api.RealarmAuthentication(authParams)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

---

### 8. 에스크로 이용시 PG사로 배송정보 보내기

현금 거래에 한해 구매자의 안전거래를 보장하는 매매보호서비스입니다.

**지원 PG사:** 이니시스, KCP

```go
func ShippingStart(api *bootpay.Api) {
    shipping := bootpay.Shipping{
        ReceiptId:      "628ae7ffd01c7e001e9b6066",
        ReceiptUrl:     "https://example.com/receipt",
        TrackingNumber: "123456789",
        DeliveryCorp:   "CJ대한통운",
        ShippingPrepayment: true,  // 선불 여부
        ShippingDay:    3,         // 배송일
        User: bootpay.ShippingUser{
            Username: "홍길동",
            Phone:    "01012345678",
            Address:  "서울특별시 종로구",
            Zipcode:  "03000",
        },
        Company: bootpay.ShippingCompany{
            Name:    "부트페이",
            Phone:   "02-1234-5678",
            Zipcode: "06000",
            Addr1:   "서울특별시 강남구",
            Addr2:   "테헤란로 123",
        },
    }

    result, err := api.PutShippingStart(shipping)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

---

### 9. 현금영수증

#### 9-1. 현금영수증 발행하기

부트페이 API를 통해 결제된 건에 대하여 현금영수증을 발행합니다.

```go
func RequestCashReceiptByBootpay(api *bootpay.Api) {
    cashReceipt := bootpay.CashReceiptData{
        ReceiptId:       "62e0f11f1fc192036b1b3c92",
        Username:        "홍길동",
        Email:           "test@bootpay.co.kr",
        Phone:           "01012345678",
        IdentityNo:      "01012345678",
        CashReceiptType: "소득공제",  // "소득공제" 또는 "지출증빙"
    }

    result, err := api.RequestCashReceiptByBootpay(cashReceipt)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 9-2. 현금영수증 발행 취소

```go
func RequestCashReceiptCancelByBootpay(api *bootpay.Api) {
    cancelData := bootpay.CancelData{
        ReceiptId:      "62e0f11f1fc192036b1b3c92",
        CancelUsername: "관리자",
        CancelMessage:  "고객 요청으로 취소",
    }

    result, err := api.RequestCashReceiptCancelByBootpay(cancelData)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 9-3. 별건 현금영수증 발행

부트페이 결제와 상관없이 현금영수증을 발행합니다.

`Pg` 는 선택값입니다. 비워두면 요청 바디에서 빠지고, 서버가 프로젝트에 설정된 기본 PG 로 발행합니다.

```go
func RequestCashReceipt(api *bootpay.Api) {
    purchasedAt := time.Now().Format("2006-01-02T15:04:05-07:00")

    cashReceipt := bootpay.CashReceiptData{
        Pg:              "토스",  // 생략 가능 — 미지정 시 기본 PG 로 발행
        Price:           1000,
        OrderName:       "테스트 상품",
        CashReceiptType: "소득공제",
        IdentityNo:      "01012345678",
        OrderId:         fmt.Sprintf("%d", time.Now().UnixMilli()),
        PurchasedAt:     purchasedAt,
        Currency:        "KRW",
    }

    result, err := api.RequestCashReceipt(cashReceipt)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

#### 9-4. 별건 현금영수증 발행 취소

```go
func RequestCashReceiptCancel(api *bootpay.Api) {
    cancelData := bootpay.CancelData{
        ReceiptId:      "62f4be7f1fc192036f9f4bc6",
        CancelUsername: "관리자",
        CancelMessage:  "고객 요청으로 취소",
    }

    result, err := api.RequestCashReceiptCancel(cancelData)
    if err != nil {
        fmt.Println("error:", err.Error())
        return
    }
    fmt.Println(result)
}
```

---

## 응답 타입

Go SDK는 상세 응답 타입을 제공합니다. `types.go` 파일에서 확인할 수 있습니다:

- `AccessTokenResponse` - 토큰 발급 응답
- `ReceiptResponse` - 결제 정보 응답
- `CertificateResponse` - 본인인증 응답
- `SubscriptionBillingResponse` - 빌링키 응답
- `UserTokenResponse` - 사용자 토큰 응답
- 등...

---

## 10. Commerce API

부트페이 Commerce API를 사용하여 사용자, 상품, 주문, 정기구독 등을 관리할 수 있습니다.

### 10-1. Commerce API 초기화

```go
import (
    commerce "github.com/bootpay/backend-go/v2/commerce"
)

func main() {
    api := commerce.ApiCommerce{}.New(
        os.Getenv("BOOTPAY_COMMERCE_CLIENT_KEY_PROD"),
        os.Getenv("BOOTPAY_COMMERCE_SECRET_KEY_PROD"),
        nil,  // http.Client (nil이면 기본값 사용)
        "production", // mode: "production", "development", "stage"
    )

    // 토큰 발급
    token, err := api.GetToken()
    if err != nil {
        panic(err)
    }
}
```

### 10-2. 사용자 관리

```go
// 사용자 목록 조회
users, err := api.UserList(map[string]interface{}{
    "page":  1,
    "limit": 10,
})

// 사용자 상세 조회
user, err := api.UserDetail("USER_ID")

// 회원가입
newUser, err := api.UserJoin(map[string]interface{}{
    "login_id": "test@example.com",
    "login_pw": "password123",
    "name":     "홍길동",
    "email":    "test@example.com",
    "phone":    "010-1234-5678",
})

// 사용자 정보 수정
updatedUser, err := api.UserUpdate(map[string]interface{}{
    "user_id": "USER_ID",
    "name":    "수정된 이름",
})
```

### 10-3. 상품 관리

```go
// 상품 목록 조회
products, err := api.ProductList(map[string]interface{}{
    "page":  1,
    "limit": 10,
})

// 상품 생성
product, err := api.ProductCreate(map[string]interface{}{
    "name":        "테스트 상품",
    "price":       10000,
    "description": "상품 설명",
})

// 상품 상세 조회
productDetail, err := api.ProductDetail("PRODUCT_ID")

// 상품 수정
updatedProduct, err := api.ProductUpdate(map[string]interface{}{
    "product_id": "PRODUCT_ID",
    "name":       "수정된 상품명",
    "price":      15000,
})
```

### 10-4. 주문 관리

```go
// 주문 목록 조회
orders, err := api.OrderList(map[string]interface{}{
    "page":  1,
    "limit": 10,
})

// 주문 상세 조회
order, err := api.OrderDetail("ORDER_ID")

// 월별 주문 조회
monthOrders, err := api.OrderMonth("USER_GROUP_ID", "2024-12")
```

### 10-5. 정기구독 관리

```go
// 정기구독 목록 조회
subscriptions, err := api.OrderSubscriptionList(nil)

// 정기구독 상세 조회
subscription, err := api.OrderSubscriptionDetail("ORDER_SUBSCRIPTION_ID")

// 정기구독 일시정지
err = api.OrderSubscriptionPause(map[string]interface{}{
    "order_subscription_id": "ORDER_SUBSCRIPTION_ID",
    "pause_days":            30,
    "reason":                "일시정지 사유",
})

// 정기구독 재개
err = api.OrderSubscriptionResume(map[string]interface{}{
    "order_subscription_id": "ORDER_SUBSCRIPTION_ID",
})

// 정기구독 해지
err = api.OrderSubscriptionTermination(map[string]interface{}{
    "order_subscription_id": "ORDER_SUBSCRIPTION_ID",
    "reason":                "해지 사유",
})
```

### 10-6. 청구서 관리

```go
// 청구서 목록 조회
invoices, err := api.InvoiceList(nil)

// 청구서 생성
invoice, err := api.InvoiceCreate(map[string]interface{}{
    "user_id": "USER_ID",
    "amount":  50000,
    "title":   "청구서 제목",
})

// 청구서 알림 전송
err = api.InvoiceNotify("INVOICE_ID", []int{1, 2}) // 1: SMS, 2: Email
```

### 10-7. 알림톡

Commerce API 인스턴스(`NewCommerceAPI`)의 알림톡 모듈로 발신프로필 등록부터 템플릿 검수, 발송, 결과 조회까지 처리합니다.

> ⚠️ 알림톡은 **샌드박스가 없습니다.** 발송·OTP·발신프로필 등록·템플릿 등록은 모두 실제로 나가고 과금됩니다.
> 알림톡 API 는 `Idempotency-Key` 헤더를 읽지 않습니다 — 멱등은 발송의 `ref_id` 로만 성립합니다.

```go
api := bootpay.NewCommerceAPI(clientKey, secretKey, nil, "production")

// 발신프로필(카카오채널) 등록 — 카테고리 조회 → OTP → 등록
categories, err := api.AlimtalkSender.Categories()
_, err = api.AlimtalkSender.Otp(bootpay.AlimtalkSenderOtpParams{
    YellowId: "@부트페이", Phone: "01012345678",
})
sender, err := api.AlimtalkSender.Create(bootpay.AlimtalkSenderCreateParams{
    Otp: "123456", YellowId: "@부트페이", Phone: "01012345678", CategoryCode: "001001",
})

// 공식 템플릿 (부트페이가 미리 승인받아 둔 카탈로그 — 검수 없이 즉시 발송 가능)
official, err := api.AlimtalkOfficial.List(&bootpay.AlimtalkOfficialListParams{Keyword: "주문"})

// 자체 템플릿 — 초안 생성 후 확인하고 등록/검수하는 것을 권장
draft, err := api.AlimtalkTemplate.Create(bootpay.AlimtalkTemplateCreateParams{
    KspId:    "KSP_ID",
    Name:     "주문완료 안내",
    Content:  "#{user_name}님, 주문이 완료되었습니다.",
    Register: bootpay.BoolPtr(false), // ⚠️ 생략하면 생성 즉시 카카오에 실제 등록됩니다
})
_, err = api.AlimtalkTemplate.Register("TEMPLATE_ID")
_, err = api.AlimtalkTemplate.Inspect("TEMPLATE_ID") // ⚠️ 검수 요청은 취소할 수 없습니다

// 발송 — ref_id 가 멱등 키입니다
receipt, err := api.AlimtalkSend.Send(bootpay.AlimtalkSendParams{
    TemplateCode: "TEMPLATE_CODE",
    To:           "01012345678",
    Variables:    map[string]interface{}{"user_name": "홍길동"},
    RefId:        "order-20260827-0001",
    Fallback:     bootpay.BoolPtr(true), // 미지정(nil)이면 프로젝트 기본값을 따릅니다
    // 이 건의 결과 웹훅만 받을 주소입니다 (https 만 허용, 주면 프로젝트 웹훅 설정 대신 이 주소로만 갑니다)
    WebhookUrl: "https://example.com/hooks/alimtalk",
})

// 벌크 발송 (1요청 = N수신자)
_, err = api.AlimtalkSend.Bulk(bootpay.AlimtalkSendBulkParams{
    TemplateCode: "TEMPLATE_CODE",
    Recipients: []bootpay.AlimtalkSendRecipient{
        {To: "01011112222", RefId: "bulk-0001", Variables: map[string]interface{}{"user_name": "홍길동"}},
    },
    WebhookUrl: "https://example.com/hooks/alimtalk", // 요청 단위 하나입니다 (수신자별 아님)
})

// 발송 결과 · 집계
messages, err := api.AlimtalkMessage.List(&bootpay.AlimtalkMessageListParams{Status: "success"})
stats, err := api.AlimtalkMessage.Stats("2026-08-01", "2026-08-27")
detail, err := api.AlimtalkMessage.Detail("RECEIPT_ID")

// 수신거부 (발송 판정과 같은 기준 — 전역 차단은 조회만 되고 해제되지 않습니다)
_, err = api.AlimtalkOptout.Check(bootpay.AlimtalkOptoutCheckParams{Phones: []string{"01012345678"}})
_, err = api.AlimtalkOptout.Create(bootpay.AlimtalkOptoutCreateParams{Phone: "01012345678"})

// 알림톡 전용 웹훅 (⚠️ 주문·구독 통합 웹훅과 별개입니다)
_, err = api.AlimtalkWebhook.Update(bootpay.AlimtalkWebhookUpdateParams{
    Url:    "https://example.com/alimtalk-hook", // https 만 허용
    Events: []int{301, 302, 310, 311},
    // 건별 재시도 횟수입니다 (1~25, 기본 10). 생략하면 기존 값을 유지합니다
    RetryCount: 15,
})
```

### 10-8. 게시판 (FAQ · 공지사항 · 문의 · 상품평)

FAQ · 공지사항 · 1:1 문의 · 상품문의 · 상품평을 다룹니다.
같은 경로를 **고객 모드와 운영자 모드가 나눠 씁니다** — 조회는 `Supervisor` 로 고르고,
등록·수정·삭제 중 운영자 전용(FAQ·공지, 답변·답글)은 항상 `supervisor` 로 나갑니다.

> ⚠️ `Supervisor` 를 빠뜨리면 운영자 조회가 고객 모드로 나가 비공개 글이 빠진 응답이 옵니다(에러가 아닙니다).
> 회원 식별은 `UserId`(Bootpay 회원 `_id` 또는 외부 회원 ID) · `LoginId` · `UserJwt` 중 하나를 씁니다.

```go
api := bootpay.NewCommerceAPI(clientKey, secretKey, nil, "production")

// FAQ · 공지사항 — page/limit 은 미지정 시 1/20 으로 나갑니다
faqs, err := api.Faq.List(&bootpay.FaqListParams{Keyword: "배송"})
_, err = api.Faq.List(&bootpay.FaqListParams{View: "all", Supervisor: true}) // 비공개 포함
_, err = api.Faq.Create(bootpay.FaqCreateParams{Title: "배송 문의", Content: "본문"})
_, err = api.Notice.Create(bootpay.NoticeCreateParams{
    Title: "점검 안내", Content: "본문",
    IsNotice: bootpay.BoolPtr(true), // 미지정(nil)이면 서버 기본값을 따릅니다
})
// Images 는 보내면 목록 전체를 교체합니다 — 빈 슬라이스는 "모두 삭제" 입니다
_, err = api.Notice.Update(bootpay.NoticeUpdateParams{NoticeId: "NOTICE_ID", Images: []interface{}{}})

// 1:1 문의 — Answered 는 true 답변완료 / false 미답변 / nil 전체
inquiries, err := api.Inquiry.List(&bootpay.InquiryListParams{UserJwt: memberJwt, Answered: bootpay.BoolPtr(false)})
_, err = api.Inquiry.Create(bootpay.InquiryCreateParams{
    Content: "배송이 언제 되나요?", UserJwt: memberJwt, ProductId: "PRODUCT_ID",
})
// 제목을 지우려면 빈 문자열을 명시합니다 (미지정 nil 은 그대로 둡니다)
_, err = api.Inquiry.Update(bootpay.InquiryUpdateParams{
    InquiryId: "INQUIRY_ID", UserJwt: memberJwt, Title: bootpay.StringPtr(""),
})
_, err = api.Inquiry.Answer("INQUIRY_ID", "답변 본문입니다") // supervisor 전용

// 상품문의 — 회원 또는 비회원(GuestName + GuestPassword)
_, err = api.ProductQna.Create(bootpay.ProductQnaCreateParams{
    ProductId: "PRODUCT_ID", Content: "재입고 되나요?",
    GuestName: "홍길동", GuestPassword: "1234", IsSecret: bootpay.BoolPtr(true),
})
// ⚠️ 비회원 비밀번호는 쿼리가 아니라 본문으로 나갑니다 (접근로그 노출 방지)
_, err = api.ProductQna.Delete(bootpay.ProductQnaDeleteParams{ProductQnaId: "QNA_ID", GuestPassword: "1234"})
_, err = api.ProductQna.Answer("QNA_ID", "곧 재입고 예정입니다") // supervisor 전용

// 상품평 — OrderId 는 구매확정 주문, Images 는 URL 최대 5개(파일 업로드는 지원하지 않습니다)
_, err = api.ProductReview.Create(bootpay.ProductReviewCreateParams{
    OrderId: "ORDER_ID", ProductId: "PRODUCT_ID", Rating: 5, Content: "잘 쓰고 있습니다",
    Images:  []interface{}{"https://example.com/review1.png"},
    UserJwt: memberJwt,
})
_, err = api.ProductReview.Delete(bootpay.ProductReviewDeleteParams{
    ProductReviewId: "REVIEW_ID", Reason: "광고성 후기", Supervisor: true,
})
_, err = api.ProductReview.Reply("REVIEW_ID", "소중한 후기 감사합니다") // supervisor 전용
```

> 상품 상세의 공개 상품평 목록은 기존 `GET /v1/products/{id}/reviews` 를 씁니다.
> `ProductReview.List` 는 회원 본인 또는 운영자 시점의 목록입니다.

---

### 10-9. 뱅크알람 입금대기 (무통장 입금 자동 확인)

가맹점 서버가 아직 입금되지 않은 주문을 등록하면, 판매자 폰의 입금 알림 중 **금액 · 입금자명**이 맞는 것을
뱅크알람이 그 주문에 연결해 입금을 확인하고 입금 웹훅으로 알립니다.
전부 supervisor 전용이며, 인스턴스 role과 무관하게 `BOOTPAY-ROLE: supervisor`로 나갑니다.
알림톡 메시지 호스트가 아닌 커머스 호스트의 `/v1/sdk/deposits`를 사용합니다.

```go
// api := bootpay.NewCommerceAPI(clientKey, secretKey, nil, "production")
// 키는 환경변수에서 읽습니다. 각 호출의 err를 확인하세요.

// 판매자 입금 계좌 목록 — 첫 계좌가 대표 계좌(primary: true)
accounts, err := api.Deposit.Accounts()
if err != nil { return err }
_ = accounts // 응답은 기존 커머스 메서드와 같은 map 형식입니다.

// 웹훅 서명 비밀값 발급 — 원문은 이 응답에서만 받습니다. 다시 부르면 바뀝니다.
secret, err := api.Deposit.WebhookSecret()
if err != nil { return err }
_ = secret // 비밀값은 안전하게 저장하고 로그에 남기지 마세요.

// 같은 MerchantOrderId로 같은 금액·입금자명·계좌를 다시 보내면 기존 주문을 돌려줍니다.
// 하나라도 다르면 18110(BANK_DEPOSIT_MERCHANT_ID_CONFLICT)으로 거절됩니다.
order, err := api.Deposit.Create(bootpay.DepositCreateParams{
    MerchantOrderId: "ORDER_1234",
    Price:          15000,
    Depositor:      "홍길동", // 은행 입금 알림과 맞춰 볼 이름
    BuyerName:      "홍길동", // 미지정시 입금자명
    BuyerEmail:     "buyer@example.com", // 입금 안내·확인 메일 (무료)
    // AccountId: "계좌 목록의 id", // 미지정시 대표 계좌
    WebhookUrl: "https://example.com/hooks/deposit", // 비밀값 먼저 발급(18131)
    // 구매자 알림톡 (유료) — BuyerPhone 필수, Link는 https
    // BuyerPhone: "01012345678",
    // Notify: &bootpay.DepositNotifyParams{
    //     DepositGuide: bootpay.BoolPtr(true), DepositPaid: bootpay.BoolPtr(false),
    //     Link: "https://example.com/orders/ORDER_1234",
    // },
    // IdempotencyKey: "my-create-key", // 미지정시 매 호출 새 UUID
})
if err != nil { return err }
_ = order

// 가맹점 주문번호 또는 부트페이 주문번호 — 경로 구분자는 자동 인코딩됩니다.
order, err = api.Deposit.Detail("ORDER_1234") // awaiting · paid · expired · cancelled
if err != nil { return err }
order, err = api.Deposit.Cancel("ORDER_1234") // 이미 닫힌 주문은 그대로 반환
if err != nil { return err }
```

선택 필드는 미지정시 본문에서 빠집니다. `Notify`의 불리언은 `BoolPtr(false)`로 명시적 `false`를 보냅니다.
`WebhookSecret("my-secret-key")`, `Cancel("ORDER_1234", "my-cancel-key")`도 멱등키를 지정할 수 있습니다.
응답 구조체는 `CommerceDeposit`, `DepositAccountsResponse`, `DepositWebhookSecretResponse`를 제공합니다.

> 입금 웹훅은 `X-Bootpay-Signature: sha256=HMAC_SHA256(secret, "{X-Bootpay-Timestamp}.{raw_body}")`로 서명됩니다.
> 다시 발급해도 이미 만든 웹훅 작업은 이전 비밀값으로 서명됩니다.
> 이벤트 코드는 `BANK_DEPOSIT_WEBHOOK_EVENT_*` 상수(400~407)를 참고하세요.

사용 예제는 [ExampleDepositModule](./commerce_example_test.go), 오프라인 계약 테스트는
[commerce_deposit_mock_test.go](./commerce_deposit_mock_test.go)를 참고하세요.

---

### 10-10. 입점사 지급 요청

가맹점 지정 금액(`manual`) 정산 방식의 쇼핑몰이 입점사와 지급액을 정해 지급 원장에 등록합니다.
실제 송금은 등록 즉시가 아니라 부트페이 배치가 약 5분 간격으로 처리합니다.
전부 supervisor 전용이며, 인스턴스 role과 무관하게 `BOOTPAY-ROLE: supervisor`로 나갑니다.

```go
// 같은 MerchantPayoutId로 다시 보내면 처음 만든 항목을 그대로 돌려줍니다.
payout, err := api.Payout.Create(bootpay.PayoutCreateParams{
    SubSellerId:     "SUB_SELLER_ID", // PG 판매자 등록을 마친 입점사
    Amount:          150000,           // 1원 이상 정수
    MerchantPayoutId: "PAYOUT_20261112_001",
    OrderNumber:     "ORDER_1234",    // 선택
    PayoutDate:      "2026-11-20",    // 선택, YYYY-MM-DD (미지정시 오늘)
})
if err != nil { return err }
_ = payout

// MerchantPayoutId 또는 지급 항목 id로 조회합니다.
payout, err = api.Payout.Detail("PAYOUT_20261112_001")
if err != nil { return err }

// 최근 생성 순입니다. 서버의 bare array 응답은 기존 관례대로 result["data"] 배열에 담깁니다.
payouts, err := api.Payout.List(&bootpay.PayoutListParams{
    Status: bootpay.PAYOUT_STATUS_READY, SubSellerId: "SUB_SELLER_ID",
    From: "2026-11-01", To: "2026-11-30", Page: 1, Limit: 20,
})
if err != nil { return err }
_ = payouts
```

상태는 `ready`, `held`, `sending`, `requested`, `processing`, `succeeded`, `failed`, `cancelled`, `unknown`, `void`입니다.
`Create`의 `IdempotencyKey`, `Detail`의 두 번째 인자, `ListParams.IdempotencyKey`로 멱등키를 지정할 수 있고 미지정시 매 호출 새로 생성합니다.
응답 항목 구조체는 nullable `OrderNumber`, `LastCode`, `LastMessage`를 포함한 `CommercePayout`입니다.

사용 예제는 [ExamplePayoutModule](./commerce_example_test.go), 오프라인 계약 테스트는
[commerce_payout_mock_test.go](./commerce_payout_mock_test.go)를 참고하세요.

---

더 자세한 Commerce API 사용 예제는 [commerce_test](./commerce_test) 디렉토리를 참고해주세요.

---

## 11. 마켓플레이스(리셀러) API

리셀러가 하위 가맹점 · 프로젝트 · 결제수단 · 키 · PG 신청서를 다루는 `/v2/reseller/*` API 입니다.
**리셀러 본인의 client_key/secret_key** 로 만든 클라이언트(`NewAPIWithClientKey`)에서 부릅니다 — 하위 가맹점의 키로는 부르지 않습니다.
가맹점 생성 · 프로젝트 생성은 10초 가까이 걸릴 수 있어, `CreateSeller` · `CreateSellerApp` 은 `http.Client` 의 `Timeout` 이 15초보다 짧으면(0 = 무제한은 그대로) 그 호출에만 15초를 씁니다. 클라이언트 설정 자체는 바뀌지 않습니다.

| 묶음 | 메서드 |
|---|---|
| 가맹점 | `CreateSeller` · `ListSellers` · `LookupSeller` · `UpdateSeller` · `LookupResellerMe` · `TestDestroyProvider`(개발 환경 전용) |
| 프로젝트 | `ListSellerApps` · `LookupSellerApp` · `CreateSellerApp` · `RetrySellerAppCommerce` · `MemberInvite` |
| 커머스 웹훅 | `LookupCommerceWebhook` · `UpdateCommerceWebhook` |
| 결제수단 | `ListPgs` · `ListSellerAppPaymentMethods` · `UpdateSellerPaymentResources`(PATCH) · `UpdateSellerAppPaymentLock` |
| 키 | `ListSellerAppKeyChains` · `CreateSellerAppKeyChain` · `RevokeSellerAppKeyChain` · `ListKeyChainScopes` · `ReissueSellerAppKeys` |
| PG 신청(온보딩) | `CreateOnboardingSession` · `ListSellerOnboardings` · `SubmitSellerOnboarding` · `UpdateSellerOnboarding` · `CreateSellerFileGrant` · `ListAgreements` · `ListOnboardingDocuments` · `DownloadOnboardingDocument` |
| 리셀러 웹훅 · 알림톡 | `LookupResellerWebhook` · `UpdateResellerWebhook` · `LinkAlimtalkChannel` · `LookupResellerBilling` |

```go
reseller := bootpay.NewAPIWithClientKey(os.Getenv("RESELLER_CLIENT_KEY"), os.Getenv("RESELLER_SECRET_KEY"),
    &http.Client{Timeout: 20 * time.Second}, "production")

// 하위 가맹점 + 기본 프로젝트 + 첫 결제수단(테스트 모드)
seller, err := reseller.CreateSeller(bootpay.ResellerSellerCreateParams{
    PrimaryKey:  "my-seller-001",
    CompanyName: "부트상점",
    Email:       "owner@example.com",
    Project:     &bootpay.ResellerProject{Name: "부트상점", Real: "실물"},
    Resources:   []bootpay.ResellerResource{{Pg: "nicepay", Method: "card", Sandbox: bootpay.BoolPtr(true)}},
})
if err == nil {
    fmt.Println(seller["provider_id"])
}

// 웹훅 Url 은 필수입니다. nil 이면 요청 없이 error, StringPtr("") 는 웹훅을 끕니다.
_, err = reseller.UpdateResellerWebhook(bootpay.ResellerWebhookParams{
    Url:    bootpay.StringPtr("https://example.com/hooks/reseller"),
    Events: []string{"seller.activated"},
})

// 보낸 필드만 바뀝니다. StringPtr("") 는 그 값을 비웁니다.
_, err = reseller.UpdateSeller("PROVIDER_ID", bootpay.ResellerSellerUpdateParams{
    BizTel: bootpay.StringPtr("0212345678"),
})

// 서류 원문은 file.Data(바이트)로 옵니다. 실패면(2xx 라도 JSON 이면) file.Error 에 오류 응답이 담깁니다.
// 서버가 준 파일 이름은 경로로 쓰지 말고 이름만 떼어 씁니다.
file, err := reseller.DownloadOnboardingDocument("PROVIDER_ID", "ONBOARDING_ID", "business_license")
if err == nil && file.Error == nil {
    _ = os.WriteFile(filepath.Join("downloads", filepath.Base(file.Filename)), file.Data, 0600)
}
```

- 응답은 다른 PG 메서드처럼 `APIResponse`(map + `http_status`)입니다. `ListAgreements` 처럼 최상위가 배열이면 `result["data"]` 에 담깁니다.
- `TestDestroyProvider` 는 성공 본문이 비어 있어 `http_status` 만 담긴 맵을 돌려줍니다.
- `SubmitSellerOnboarding` 은 `params.IdempotencyKey` 를 `Idempotency-Key` 헤더로 보냅니다. 표에 없는 신청서 칸은 `params.Extra` 에 넣습니다.
- `UpdateResellerWebhook` 은 보낸 값으로 설정 전체를 바꿉니다. 비밀만 바꿀 때도 지금 `Url` · `Events` 를 함께 넣습니다.
- `UpdateCommerceWebhook` · `UpdateResellerWebhook` 의 `Url` 은 `*string` 입니다. 빠뜨려서 웹훅이 꺼지는 일을 막으려고 nil 은 error 로 돌려주고, 끄려면 `bootpay.StringPtr("")` 를 넘깁니다.
- `UpdateSellerOnboarding` 은 `params.IdempotencyKey` 를 보내지 않습니다(접수에서만 씁니다).

오프라인 계약 테스트는 [reseller_mock_test.go](./reseller_mock_test.go)를 참고하세요.

---

## Example 프로젝트

[적용 샘플 프로젝트](https://github.com/bootpay/backend-go-example)를 참조해주세요.

---

## Documentation

- [부트페이 결제 개발문서](https://developers.bootpay.ai)
- [부트페이 커머스 개발문서](https://commerce.bootpay.ai)

---

## 기술문의

[부트페이 홈페이지](https://www.bootpay.ai)에서 문의해주세요!

---

## License

[MIT License](https://opensource.org/licenses/MIT)
