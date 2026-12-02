### Unreleased

- 마켓플레이스(리셀러) API 34종 추가 — `/v2/reseller/*` (`reseller.go`). 리셀러 본인의 client_key/secret_key 클라이언트에서 부른다.
  가맹점(`CreateSeller` · `ListSellers` · `LookupSeller` · `UpdateSeller` · `LookupResellerMe` · `TestDestroyProvider`), 프로젝트 · 초대,
  커머스 웹훅, 결제수단(`UpdateSellerPaymentResources` 는 PATCH) · 잠금, 키 발급 · 폐기 · 재발급 · 범위, PG 신청(온보딩) · 약관 · 서류, 리셀러 웹훅, 알림톡 채널 연결, 알림톡 대납 현황.
- GET · DELETE 는 본문 없이 쿼리로 보내고, 선택 인자는 넘긴 값만 직렬화한다(부분 갱신은 pointer 필드 — `StringPtr("")` 로 비우기).
- GET · DELETE 쿼리에서 빈 문자열 · 0 · 빈 목록은 뺀다. 필수값(경로 id, `ListSellerApps` 의 provider_id, 키 폐기 · 재발급의 app_id · target, `ListKeyChainScopes` 의 target)이 비면 요청 없이 error 를 돌려준다.
- `DownloadOnboardingDocument` 는 `ResellerDocumentFile`(`Data` 바이트 · Content-Type · 파일 이름, 실패면 `Error`)을 돌려준다. 2xx 라도 JSON 응답이면 `Error` 로 담고, `error_code` 가 없으면 -100 을 채운다. 빈 본문 200 은 성공, 최상위 배열 응답은 `data` 에 담는다.
- `CreateSeller` · `CreateSellerApp` 은 클라이언트 `Timeout` 이 15초 미만(0 제외)이면 그 호출에만 15초짜리 복사본(같은 Transport)을 쓴다. 클라이언트 설정은 바뀌지 않는다.
- `IntPtr` 헬퍼 추가(0 을 보내야 하는 숫자 칸용).
- `UpdateCommerceWebhook` · `UpdateResellerWebhook` 의 `Url` 은 `*string` — nil 이면 요청 없이 error(빠뜨려 `"url":""` 로 웹훅이 꺼지는 일 방지), `StringPtr("")` 는 끄기.

### 2.12.0

- 동작 변경: 청구서 발송 타입 상수를 서버 값에 맞췄다 — 알림톡 1 · 문자 2. 이전에는 SMS 1 · 알림톡 2 로 뒤바뀌어 SMS 를 고르면 알림톡이 나갔다. PUSH(4) 는 청구서 발송에 쓰이지 않아(서버가 무시) deprecated.
- 상품 `Desc`(서버가 읽는 `desc`) 필드 추가. 기존 `Description` 은 그대로 둔다.
- 주문 취소 `RequestCancelParameter` 에 `CancelId` · `CancelPrice` · `CancelTaxFreePrice` · `CancelMessage` · `CancelRequester` 추가.
- 상품 상태 변경 `ProductStatusParams` 에 재고 필드(`UseStock` · `Stock` · `UseStockSafe` · `StockSafe` · `UseOptionStock`) 추가.

### 2.11.0

#### 엔드포인트별 `BOOTPAY-ROLE` 고정

role 을 안 싣던 Commerce 메서드가 인스턴스 role(`AsManager()` 등)을 그대로 실어, 서버가 받지 않는 role 이면 401 `API_ROLE_NOT_SUPPORT(-50)` 로 실패했다.
서버 검증 규칙대로 모든 Commerce 메서드가 인스턴스 role 과 무관하게 고정 role 을 보낸다(`Idempotency-Key` 동작은 그대로).

- `user`: 쿠폰 내려받기, 장바구니 주문 미리보기, 카테고리 조회, 주문·구독 조회, 포인트, 상품 조회, 회원·회원그룹 조회/수정, 스토어, 쇼핑몰 회원 API(`commerceMallHeaders`)
- `supervisor`: 정기결제 청구서 수정(`OrderSubscriptionBill.Update`), 웹훅 테스트(`Webhook.SendTest`)
- `user_or_supervisor`(인스턴스가 supervisor 일 때만 supervisor, 그 외 user): 쿠폰 목록·다운로드 가능 목록, 주문 취소 신청, 청구서 상세
- 이미 role 을 명시하던 엔드포인트는 기존 동작을 그대로 둔다 — supervisor 인스턴스여도 바뀌지 않는다. 청구서 목록은 user, 구독 요청 목록·상세는 `project_id` 가 있을 때만 supervisor(그 외 user), 게시판 상세·상품문의 삭제는 `supervisor` 인자가 true 일 때만 supervisor.

#### 쇼핑몰 SDK 버전 헤더를 패키지 버전과 일치

`BOOTPAY-SDK-VERSION` 이 `COMMERCE_SDK_VERSION`(1.0.0)을 보내 패키지 버전(`SDK_VERSION`)과 어긋났다. `COMMERCE_SDK_VERSION` 이름은 유지하되 `SDK_VERSION` 값을 쓴다.

#### 청구서 `Detail` · `Notify` 에 멱등 키 가변 인자

`Invoice.Detail(invoiceId, idempotencyKey ...string)` · `Invoice.Notify(invoiceId, sendTypes, idempotencyKey ...string)` — 지정하지 않으면 종전처럼 자동 생성한다.

#### 빈 id 로 상세 메서드를 부르면 목록이 돌아오던 문제 수정 (ruby `79594ea` parity)

`Order.Detail("")` 처럼 id 가 비면 경로가 `orders/` · `orders//purchases` 가 되어 서버가 목록·다른 엔드포인트로 라우팅해
오류 없이 엉뚱한 응답이 왔다. 이제 Commerce 공용 요청(`Get`·`Post`·`Put`·`Delete` 및 헤더 지정 요청)과 원문 응답 요청(`getRaw`)은
경로(쿼리 제외)가 비었거나 `/` 로 끝나거나 `//` 를 포함하면 요청을 보내지 않고 `요청 경로에 빈 id 가 있습니다: <경로>` 에러를 돌려준다.

#### 주문 발송 정보 조회·발송처리 추가 (ruby `b762095` parity)

- `Order.Purchases(orderNumber, idempotencyKey ...string)` — `GET /v1/orders/{order_number}/purchases`. 발주(배송) 단위 운송장·택배사·배송추적 상태·이력을 조회한다.
- `Order.UpdatePurchases(OrderPurchasesUpdateParams)` — `PUT /v1/orders/{order_number}/purchases`. 발주 단위 상태·운송장을 갱신한다(한 번에 최대 50건, 경로 주문에 딸리지 않은 `order_purchase_number` 가 섞이면 요청 전체가 `ORDER_PURCHASE_NOT_FOUND`).
- 두 메서드 모두 `BOOTPAY-ROLE` 을 `user` 로 고정하고 `Idempotency-Key` 를 싣는다(미지정시 자동 생성).

### 2.10.1

#### 청구서 생성 `BOOTPAY-ROLE` 을 user 로 고정 (nodejs `40b5d45` parity)

`Invoice.Create(invoice, idempotencyKey ...string)` 가 인스턴스 role 을 그대로 실어, manager·supervisor 로 둔 인스턴스에서 부르면
401 `API_ROLE_NOT_SUPPORT(-50)` 로 실패했다. 서버 스코프는 `user:invoice_create` 뿐이다(dev 실측: user 만 스코프 통과).
이제 list·detail·notify 와 같이 항상 `user` 로 보내고 `Idempotency-Key` 를 싣는다(미지정시 자동 생성). 인스턴스 role 은 바뀌지 않는다.

#### 입금대기 `Deposit.Accounts` · `Deposit.Detail` 에 멱등 키 가변 인자 (봇 sync `7f68796b`)

`Accounts(idempotencyKey ...string)` · `Detail(depositId, idempotencyKey ...string)` — 지정하지 않으면 종전처럼 자동 생성한다.

### 2.10.0

#### 뱅크알람 입금대기 API 5종 — `Deposit`

가맹점 서버가 입금대기 주문을 등록하면 금액·입금자명이 맞는 은행 입금 알림을
뱅크알람이 연결하고 입금 웹훅으로 알린다. NodeJS 2.15.0과 같은 계약이다.

- `Deposit.Accounts()` — `GET /v1/sdk/deposits/accounts`. 판매자 계좌 목록(첫 계좌가 대표).
- `Deposit.WebhookSecret(key...)` — `POST /v1/sdk/deposits/webhook_secret`. 빈 객체로 비밀값을 발급하며 원문은 이 응답에서만 준다.
- `Deposit.Create(params)` — `POST /v1/sdk/deposits`. 가맹점 주문번호·금액·입금자명 필수,
  주문명·메모·구매자 정보(이메일 포함)·계좌·웹훅·구매자 알림톡 선택.
- `Deposit.Detail(id)` / `Deposit.Cancel(id, key...)` — `GET` / `DELETE /v1/sdk/deposits/{id}`.
  가맹점 주문번호 또는 부트페이 주문번호를 경로 세그먼트로 인코딩한다.
  빈 id 는 상위 경로를 때리지 않도록 요청 전에 에러를 돌려준다(게시판 모듈과 같은 규칙).
- 모든 요청은 인스턴스 role 변경 없이 supervisor로 전송한다. 멱등키 미지정 시 호출마다 UUID를 생성한다.
  Create는 `IdempotencyKey`, WebhookSecret·Cancel은 선택 인자로 지정할 수 있다.
- 요청·응답 타입과 `BANK_DEPOSIT_WEBHOOK_EVENT_*`(400~407) 상수를 추가했다.
  미지정 선택 필드는 생략하며 알림 옵션의 명시적 `false`는 보존한다.
- mock transport 계약 테스트와 `ExampleDepositModule` 사용 예제를 추가했다.

#### 입점사 지급 요청 API 3종 — `Payout`

가맹점 지정 금액(`manual`) 정산 방식의 쇼핑몰이 입점사와 지급액을 정해 지급 원장에 등록한다. 실제 송금은 부트페이 배치가 한다.

- `Payout.Create(params)` — `POST /v1/sdk/payouts`. `sub_seller_id` · `amount` · `merchant_payout_id` 필수, `order_number` · `payout_date`(YYYY-MM-DD) 선택.
  같은 `merchant_payout_id` 재호출은 처음 항목을 돌려준다.
- `Payout.Detail(id, key...)` — `GET /v1/sdk/payouts/{id}`. id는 `merchant_payout_id` 또는 지급 항목 id이며 경로 세그먼트로 인코딩한다.
- `Payout.List(params)` — `GET /v1/sdk/payouts`. `status` · `sub_seller_id` · `from` · `to` · `page` · `limit` 필터를 선택적으로 보낸다.
  서버의 bare array 응답은 기존 Commerce API 관례대로 `data` 배열로 감싸 반환한다.
- 전부 supervisor scope(`payout_*`)라 인스턴스 role과 무관하게 `BOOTPAY-ROLE: supervisor`로 나간다.
  `Idempotency-Key`는 미지정 시 매 호출 자동 생성하며 세 메서드 모두 호출자가 지정할 수 있다.
- 응답 타입 `CommercePayout`과 상태 타입 `PayoutStatus`, mock transport 계약 테스트, `ExamplePayoutModule`을 추가했다.

#### 상품 등록·수정·삭제·상태변경 `BOOTPAY-ROLE` manager → user (봇 sync `9a8bb2bf`)

`Product.Create` · `Update` · `Delete` · `Status`가 `BOOTPAY-ROLE: manager`로 나가던 것을 `user`로 바꿨다.
서버 스코프는 `user:product_*`만 있어 manager로 보내면 401 `API_ROLE_NOT_SUPPORT(-50)`로 막혔다. 인스턴스 role은 바꾸지 않는다.

#### 알림톡 웹훅 설정에 재시도 횟수(`RetryCount`) 추가

`AlimtalkWebhook.Update` 에 `retry_count` 를 실을 수 있다(26-09-30).
전달 실패한 웹훅을 **건별로 몇 번까지 다시 보낼지**를 정한다.

- `AlimtalkWebhookUpdateParams.RetryCount` — 1~25, 서버 기본 10.
  범위 밖이면 `11304` 로 거부된다.
- 미지정(`0`)이면 `omitempty` 로 아예 실리지 않고 **기존 값이 그대로 유지**된다 —
  URL·이벤트만 고치려고 호출했다가 재시도 횟수가 기본값으로 되돌아가는 일이 없다.

회귀 방지로 `TestCommerceAlimtalkWebhookUpdateBody` 가 지정 시 전송과
미지정 시 키 부재를 함께 단정한다.

### 2.9.0

#### 커머스 게시판 API 27종 추가 (FAQ · 공지사항 · 1:1 문의 · 상품문의 · 상품평)

Ruby SDK 의 `commerce api 추가` 와 같은 계약으로 게시판 5개 모듈을 붙였다.
`NewCommerceAPI` 인스턴스의 `Faq` · `Notice` · `Inquiry` · `ProductQna` · `ProductReview` 로 쓴다.

| 모듈 | 메서드 | 엔드포인트 |
|------|--------|-----------|
| `Faq` | `List` · `Detail` · `Create` · `Update` · `Delete` | `/v1/faqs[/{id}]` |
| `Notice` | `List` · `Detail` · `Create` · `Update` · `Delete` | `/v1/notices[/{id}]` |
| `Inquiry` | `List` · `Detail` · `Create` · `Update` · `Delete` · `Answer` | `/v1/inquiries[/{id}[/answer]]` |
| `ProductQna` | `List` · `Detail` · `Create` · `Update` · `Delete` · `Answer` | `/v1/product-qnas[/{id}[/answer]]` |
| `ProductReview` | `List` · `Detail` · `Create` · `Update` · `Delete` · `Reply` | `/v1/reviews[/{id}[/reply]]` |

핵심 계약:

- **같은 경로를 고객 모드와 운영자 모드가 나눠 쓴다.** 조회 계열은 `Supervisor` 로 `BOOTPAY-ROLE` 을
  `user` / `supervisor` 중에 고르고, 등록·수정·삭제 중 운영자 전용(FAQ·공지 전체, 답변·답글)은
  항상 `supervisor` 로 나간다. ⚠️ 인스턴스 기본 role 에 맡기면 운영자 조회가 조용히 고객 모드로 나가
  비공개 글이 빠진 응답을 받는다(에러가 아니라 눈에 띄지 않는다).
- 회원 식별은 `UserId`(Bootpay 회원 `_id` 또는 외부 회원 ID) · `LoginId` · `UserJwt` 중 하나다.
  `UserJwt` 는 값이 있을 때만 `Bootpay-User-JWT` 헤더로 붙는다.
- `page` / `limit` 은 미지정 시 `1` / `20` 으로 **항상** 전송된다(Ruby 기본값과 동일).
- `Images` 는 3-state 다 — `nil` 그대로 둠 / `[]interface{}{}` 모두 삭제 / 값 통째 교체.
  `omitempty` 가 빈 슬라이스를 지워 "전부 삭제" 를 표현할 수 없으므로 태그에서 빼고
  `boardPayload` 가 `nil` 여부로만 판단해 붙인다. 항목은 URL 문자열 또는 `{"url": ...}` 맵이다.
- `IsDisplay` · `IsNotice` · `IsSecret` 는 explicit false 가 "끔" 이라 pointer type 이다 (`BoolPtr`).
- `InquiryUpdateParams.Title` 은 빈 문자열이 **제목 삭제**라서 `*string` 이다 — 새 헬퍼 `StringPtr` 추가.
- 삭제 요청은 자리가 다르다. **상품문의**는 `guest_password` 를 **본문**으로 보내고(쿼리는 접근로그에
  비밀번호가 남는다), **1:1 문의·상품평**은 회원 식별값·사유를 **쿼리**로 보낸다.
- 식별자가 비면 요청 전에 에러로 막는다 — `DELETE /v1/faqs/` 가 컬렉션 경로로 해석되는 사고 방지.

`Inquiry.Answer` · `ProductQna.Answer` · `ProductReview.Reply` 는 답변이 없으면 만들고 있으면 바꾼다.
응답은 답변·답글이 반영된 원본 객체다.

⚠️ 상품 상세의 공개 상품평 목록은 기존 `GET /v1/products/{id}/reviews` 를 쓴다 —
`ProductReview.List`(`/v1/reviews`)는 회원 본인 또는 운영자 시점의 목록이다.

테스트: `commerce_board_mock_test.go` 가 27종 method·uri·role 계약, `Bootpay-User-JWT` 부착 조건,
images 3-state, explicit false 플래그, 제목 삭제, 삭제 파라미터 위치, Idempotency-Key, 빈 id 가드를 단정한다.

### 2.8.4

#### 알림톡 발송에 건별 결과 웹훅 주소(`WebhookUrl`) 추가

`AlimtalkSend.Send` / `AlimtalkSend.Bulk` 에 `webhook_url` 을 실을 수 있다(26-09-21).
주면 발송 성공·실패·문자 대체발송·예약취소 웹훅이 **이 주소로만** 간다 —
프로젝트 웹훅 설정(`AlimtalkWebhook.Update`)은 그 요청에 한해 쓰이지 않는다.

- `AlimtalkSendParams.WebhookUrl` — 이 건의 결과 웹훅 주소
- `AlimtalkSendBulkParams.WebhookUrl` — **요청 단위 하나**다. 수신자별이 아니라 최상위에 실리고,
  이 요청으로 나간 모든 수신자 건의 결과 웹훅이 그 주소로 간다.

제약:

- `https` 만 허용하며 2,000자를 넘으면 `3028` 로 거부된다. 벌크는 형식이 틀리면 **요청 전체**가 거부된다.
- 서명은 프로젝트 시크릿으로 한다. 시크릿만 필요하면 웹훅 설정 없이
  `AlimtalkWebhook.RotateSecret` 으로 발급받을 수 있다.
- ⚠️ 같은 `RefId` 로 이미 접수·성공한 건을 다시 요청하면 멱등 처리로 기존 접수가 그대로 돌아오고
  새 주소는 무시된다.

미지정이면 `omitempty` 로 아예 실리지 않는다 — 빈 문자열이 나가면 서버가 `3028` 로 거부하기 때문이다.
회귀 방지로 `TestCommerceAlimtalkSendWebhookUrl` 이 미지정 시 키 부재, 지정 시 전송,
벌크에서 수신자별이 아닌 요청 단위 전송을 단정한다.

### 2.8.3

#### 알림톡 API 를 메시지 API 호스트로 이전 (⚠️ 옛 주소는 410)

알림톡 API(`/alimtalk/*`)는 26-09-18 부터 커머스 API(`api.bootapi.com/v1`)가 아니라
**메시지 API**(경로에 `/v1` 없음)가 받는다. 경로·파라미터·응답은 그대로이고 호스트만 다르다.
옛 주소(`/v1/alimtalk/*`)는 410 으로 응답한다.

| mode | 알림톡 (`/alimtalk/*`) | 그 외 커머스 API |
|------|----------------------|-----------------|
| development | `https://dev-m.bootapi.com` | `https://dev-api.bootapi.com/v1` |
| stage | `https://stage-m.bootapi.com` | `https://stage-api.bootapi.com/v1` |
| production | `https://message.bootapi.com` | `https://api.bootapi.com/v1` |

- `COMMERCE_MESSAGE_DEVELOPMENT` · `COMMERCE_MESSAGE_STAGE` · `COMMERCE_MESSAGE_PRODUCTION` 상수 추가
- `CommerceApi.SetMessageApiUrl(url)` 추가 — 알림톡 호스트만 바꾼다(커머스 API 주소는 그대로)
- 요청 경로가 `alimtalk` 으로 시작하면 메시지 호스트로 보낸다 (`apiBaseUrl`). 알림톡 모듈 메서드 시그니처는 변경 없음
- 테스트: 35종 엔드포인트 계약을 메시지 호스트 기준으로 갱신하고, 모드별 라우팅·`SetMessageApiUrl` 검증(`TestCommerceAlimtalkRoutesToMessageHost`)을 추가

### 2.8.2

#### 템플릿 버튼 필드명을 등록 API 계약에 맞춤 (⚠️ 버튼이 있는 템플릿 등록이 항상 실패하던 버그)

`AlimtalkTemplateButton` 이 **발송 포맷 키**를 템플릿 **등록** API 에 보내고 있었다.
서버(`normalize_buttons`)는 `linkType`·`linkMo`·`linkPc`·`linkIos`·`linkAnd` 만 읽으므로
`type`·`url_mobile`·`url_pc`·`scheme_ios`·`scheme_android` 는 전부 버려지고,
`linkType` 이 빈 값이 되어 `validate_buttons!` 가 **"지원하지 않는 버튼 타입입니다"** 로 거부했다.
즉 버튼을 하나라도 넣으면 `AlimtalkTemplate.Create` / `Update` 가 **항상 실패**했다.

| 필드 | 변경 전 (발송 포맷) | 변경 후 (등록 포맷) |
|------|--------------------|--------------------|
| `Type` | `type` | `LinkType` → `linkType` |
| `UrlMobile` | `url_mobile` | `LinkMo` → `linkMo` |
| `UrlPc` | `url_pc` | `LinkPc` → `linkPc` |
| `SchemeIos` | `scheme_ios` | `LinkIos` → `linkIos` |
| `SchemeAndroid` | `scheme_android` | `LinkAnd` → `linkAnd` |

- `Ordering int` 추가 — 종전에는 `Extra` 로만 넣을 수 있었다.
- 등록/발송 키가 다르다는 사실을 구조체 주석에 명시했다 (서버 `Const::ALIMTALK_BUTTON_LINK_SPEC` 기준).
- 회귀 방지: `TestCommerceAlimtalkTemplateCreateBody` 가 `linkType`·`linkMo` 전송을 단정하고,
  발송 포맷 키(`type`·`url_mobile`)가 **실리지 않는지**도 함께 단정한다.
  종전 테스트는 `button["type"] == "WL"` 을 단정해 이 버그를 통과시키고 있었다.

**하위호환**: `AlimtalkTemplateButton` 은 2.8.0 에서 추가됐고 Go modules 에 배포된 적이 없다
(레지스트리 최신은 2.7.0). 따라서 이 필드명 변경의 영향을 받는 기존 사용자는 없다.
버튼을 자유형식 맵으로 넘기던 경로(`Extra`)는 그대로 동작한다.

### 2.8.1

Ruby SDK `c716a1f` (현금 영수증 use_default_pg 옵션 추가) 반영. **계약 확인 + 테스트 고정**으로,
기존 시그니처·JSON 바디·엔드포인트는 불변이다.

Ruby 는 `request_cash_receipt` 의 `pg:` 를 필수 키워드에서 선택(`pg: nil`)으로 바꿨다 — PG 를 지정하지
않으면 서버가 프로젝트 기본 PG 로 현금영수증을 발행한다. Go 는 `CashReceiptData.Pg` 가 처음부터
`json:"pg,omitempty"` 라 값을 비우면 키 자체가 빠지므로 **동작은 이미 동일**했다. Ruby 는 `null` 을 싣고
Go 는 키를 생략하지만, 서버는 둘 다 "미지정"으로 읽는다.

바뀐 계약이 조용히 되돌아가지 않도록 아래를 추가했다.

- `CashReceiptData.Pg` 에 선택값이라는 근거 주석 (`cash.go`)
- `pg_cash_receipt_mock_test.go` — `Pg` 미지정 시 바디에 `pg` 키가 없고 나머지 필드는 그대로 실리는지,
  지정 시에는 그대로 실리는지, 결제건 발행(`request/receipt/cash/publish`)도 같은지 검증
- README 9-3 에 `Pg` 생략 가능 표기

### 2.8.0

Ruby SDK `8f1ee1e` (알림톡 v1 API 35종 SDK 메서드 추가) 반영. **순수 추가**로, 기존 모듈·시그니처·JSON 바디는 불변이다.

Commerce API 인스턴스(`NewCommerceAPI`)에 알림톡 모듈 7개를 붙였다. 발신프로필(카카오채널) 등록부터
템플릿 검수, 발송, 결과 조회, 수신거부, 전용 웹훅까지 알림톡 v1 API 전 계열을 덮는다.

| 모듈 | 엔드포인트 | 메서드 |
| --- | --- | --- |
| `AlimtalkSender` | `/v1/alimtalk/categories` · `/senders` 계열 | `Categories` `Otp` `Create` `List` `Detail` `Release` `VariableExamples` |
| `AlimtalkTemplate` | `/v1/alimtalk/templates` 계열 | `List` `Create` `Detail` `Update` `Delete` `Register` `Inspect` `Export` `Image` `HighlightImage` |
| `AlimtalkOfficial` | `/v1/alimtalk/official` 계열 | `List` `Recommend` `Detail` |
| `AlimtalkSend` | `/v1/alimtalk/send` 계열 | `Send` `Bulk` `Cancel` |
| `AlimtalkMessage` | `/v1/alimtalk/messages` 계열 | `List` `Stats` `Detail` |
| `AlimtalkOptout` | `/v1/alimtalk/optouts` 계열 | `List` `Create` `Check` `Release` |
| `AlimtalkWebhook` | `/v1/alimtalk/webhook` 계열 | `Detail` `Update` `Test` `RotateSecret` `Deliveries` |

#### ⚠️ 실제 부작용 — 샌드박스가 없다

`AlimtalkSend.Send` / `Bulk` 은 **실제로 카카오톡이 발송되고 과금된다.** `AlimtalkSender.Otp` 는 채널
관리자폰으로 문자를 실제 발송하고, `AlimtalkSender.Create` 는 카카오에 발신프로필을 실제 등록한다.
`AlimtalkTemplate.Inspect` 는 카카오 검수 요청이라 **취소할 수 없다.**

#### Idempotency-Key 를 붙이지 않는다

다른 Commerce 모듈은 `commerceRoleHeaders` 로 `Idempotency-Key` 를 자동 생성해 싣지만, 알림톡 모듈은
전용 `alimtalkHeaders()` 를 쓴다 — 알림톡 API 는 이 헤더를 **읽지 않기 때문**이다. 멱등은 발송의 `ref_id`
로만 성립한다. 습관대로 붙이면 서버가 주지 않는 보장을 SDK 가 광고하는 꼴이 된다.
`BOOTPAY-ROLE` 은 인스턴스 role 과 무관하게 항상 `user` 다 (알림톡 스코프 키가 전부 `user:alimtalk_*`).

#### tri-state 필드는 pointer 다 — `bootpay.BoolPtr(false)`

`omitempty` 는 `false` 를 지운다. 그런데 아래 값들은 **미지정(nil)과 false 의 의미가 다르다.**
값 타입으로 뒀다면 "껐는데 그대로 동작하는" 조용한 실패가 된다.

- `AlimtalkSendParams.Fallback` / `AlimtalkSendBulkParams.Fallback` — nil 이면 프로젝트 기본값,
  `false` 는 문자(LMS) 대체발송을 명시적으로 끈다. (켜면 발신번호가 없을 때 3030 으로 거부된다)
- `AlimtalkTemplateCreateParams.Register` — ⚠️ **nil 이면 생성 즉시 대행사·카카오에 실제 등록된다.**
  초안만 만들려면 반드시 `BoolPtr(false)` 를 넘긴다.
- `AlimtalkTemplate.Detail(id, sync)` — ⚠️ 서버 기본값이 **true** 라 nil 로 두면 조회만 해도 벤더
  동기화가 일어난다. 초안 조회에는 `BoolPtr(false)` 를 권장한다.
- `AlimtalkWebhookUpdateParams.Enabled`, `AlimtalkTemplateExportParams.IncludeContent`,
  `AlimtalkSender.Detail(id, sync)` 도 같은 이유로 pointer 다.

포인터를 인라인으로 만들기 위해 `bootpay.BoolPtr(v bool) *bool` 를 추가했다.

#### CSV 응답은 파싱하지 않고 원문으로 돌려준다 (`AlimtalkTemplate.Export`)

`decodeCommerceBody` 는 본문을 무조건 JSON 으로 파싱한다. 그래서 `format=csv` 를 그대로 태우면
**성공한 요청이 파싱 에러로 보고되어** 원인을 찾을 수 없게 된다. 원문 경로(`CommerceApi.getRaw`)를
따로 두고, csv 일 때만 그쪽으로 보낸다 — 결과는 `{"body": "<원문>", "content_type": "..."}` 다.
서버 기본 format 은 csv 지만 **SDK 기본값은 json** 으로 둔다 (Ruby SDK 와 동일한 선택).

#### 그 밖의 계약 정합

- `AlimtalkOfficialListParams.Keyword` 는 쿼리 키 **`q`** 로 나간다. 서버가 `q` 를 먼저 보고 없으면
  `keyword` 를 보는데, 정본 키로 보내야 의도한 경로를 탄다.
- `AlimtalkTemplateCreateParams` / `UpdateParams` / `AlimtalkTemplateButton` 에 `Extra`
  (Ruby `**attrs` 대응)를 뒀다. 타입 필드가 같은 이름의 Extra 키를 이긴다.
  ⚠️ 템플릿 수정은 **부분 수정이 아니다** — 보내지 않은 필드는 nil 로 덮어써진다.
  이미지 삭제처럼 **빈 값을 명시적으로** 보내야 할 때는 `Extra: {"storage_image_url": ""}` 를 쓴다
  (`omitempty` 가 빈 문자열을 지우기 때문).
- 이미지 업로드(`Image` · `HighlightImage`)는 multipart/form-data 이며 writer 가 만든 boundary 를
  유지한다. ⚠️ 두 엔드포인트는 **규격이 다르다** — 본문 이미지는 가로 500px 이상 2:1,
  하이라이트 썸네일은 가로 108px 이상 1:1 이다.
- 알림톡 웹훅은 **주문·구독 통합 웹훅과 완전히 별개다.** 기존 `Webhook.SendTest` 는 주문 웹훅용이고,
  `AlimtalkWebhook.Test` 는 알림톡 웹훅용이다.
- 공식 템플릿 채택(`alimtalk_official_adopt`)은 서버에서 비활성화되어 SDK 에도 두지 않았다.
  `AlimtalkSender.Create` 가 그룹키 등록까지 처리하므로 따로 채택할 것이 없다.

### 2.7.0

#### `product.list` 의 조회 필터를 서버 실제 계약에 맞춤

서버(`v1/products_controller#index`)가 읽는 것은 **page · limit · keyword · category_id · ex_uid · sort** 뿐인데,
``Product.List()`` 은 정작 그중 `category_id` · `ex_uid` · `sort` 를 **보내지 않고**, 서버가 읽지 않는
`type` · `period_type` · `s_at` · `e_at` · `category_code` 만 보내고 있었다.
필터가 걸린 줄 알았는데 전체 목록이 돌아오는, `member_type` → `membership_type` 과 같은 조용한 실패였다.

- ``ProductListParams`` 에 **`CategoryId` / `ExUid` / `Sort`** 추가 — 서버가 읽는 값이라 이제 실제로 필터가 걸린다.
- 서버가 읽지 않는 `type` / `period_type` / `s_at` / `e_at` / `category_code` 는 **전송은 그대로 유지**하되(기존 호출 보호) 무시된다는 경고를 문서에 달았다.
  `type` 은 서버의 상품 타입 필터가 문자열(`subscription`/`discount`/`normal`)이라 이 숫자 필드와 값 체계 자체가 다르다.
- `MallProductListParams` 는 `CategoryId` / `ExUid` / `Sort` 를 **임베디드 `ProductListParams` 와 바깥 양쪽에** 들고 있다.
  Go 는 composite literal 에서 승격 필드를 지정할 수 없어(`MallProductListParams{CategoryId: ...}` 컴파일 에러),
  기존 호출을 깨지 않으려면 바깥 필드를 남겨야 했다. `Products()` 는 **바깥 값을 우선하고 비어 있으면 임베디드 값으로 폴백**한다.
- ⚠️ `keyword` 는 **26-08-26 서버 변경부터** 실제로 적용된다 (그 이전 배포본에서는 무시된다).
  같은 라운드에서 `GET /v1/products` 의 `sort` 가 항상 무시되던 서버 버그도 함께 고쳤다 — SDK 쪽 변경은 없다.


Ruby SDK `d4c8989` (sdk 누락된 파라미터 추가) 반영. 서버는 이미 읽고 있었으나 SDK 에 인자가 없어 쓸 수 없던 파라미터를 채운다. 기존 시그니처·JSON 바디는 불변 — 단, 회원 등급 필터의 쿼리 키는 정정됐다(아래).

#### 주문 목록 (`Order.List`)

- `OrderListParams.OrderSubscriptionIds` / `SubscriptionBillingType` 은 이미 지원 중이라 변경 없다. Ruby 와 같이 `order_subscription_ids` 는 콤마로 join 되고, 빈 배열·미지정 값은 쿼리에 실리지 않는다 (`status=&payment_status=` 노이즈 제거). 회귀 테스트를 추가했다.

#### 구독 (`OrderSubscription`)

- `OrderSubscriptionListParams` 에 `OrderNumber` 추가 — `GET order_subscriptions?order_number=` 로 주문번호 역조회. 서버(`#index`)가 이미 `params[:order_number]` 를 읽고 있었다.
- `OrderSubscriptionUpdateParams` 에 `Memo` 추가 — 변경이력(`SUBSCRIPTION_ACTION_UPDATE`)에 남길 사유다.

#### 상품 (`Product`)

- `MallProductListParams` 에 `ExUid` 추가 — `GET products?ex_uid=` 로 외부 UID 조회. 컨트롤러가 `params[:ex_uid]` 를 읽는다.
- `Product.LookupProduct(productId, userJwt, idempotencyKey)` 추가 — Ruby `lookup_product` 대응. `ProductDetail` 과 uri·동작이 같다(중복이지만 이름을 쓰던 호출자를 위해 남긴다). 신규 코드는 `ProductDetail` 을 쓸 것. 기존 `Product.Detail(productId)` 는 그대로 유지된다.

#### 회원 목록 (`User.List`) — 쿼리 키 정정

- 서버(`v1/users_controller#index`)가 읽는 등급 필터 키는 `membership_type` 인데 `member_type` 을 보내고 있어 필터가 **에러 없이 조용히 무시**됐다(전체 목록이 돌아왔다).
- `UserListParams` 에 `MembershipType` 을 추가하고, 기존 `MemberType` 은 레거시 별칭으로 남겨 `membership_type` 으로 매핑한다 (둘 다 주면 `MembershipType` 우선). 필드 제거 없음.
- ⚠️ 그동안 `MemberType` 으로 걸리지 않던 필터가 이제 실제로 걸린다 — 전체 목록을 기대하던 코드가 있다면 확인이 필요하다.

### 2.6.0

Ruby SDK `9832af9` (구독 가격 변경, 범위로 회차조정) 반영. 순수 추가 — 기존 필드·시그니처·JSON 바디 불변.

#### 구독 계약 기준금액 변경

- `OrderSubscriptionUpdateParams` 에 `Price` 추가 — `PUT order_subscriptions/{id}` 로 전송된다.
- 회차별 결제 금액의 **기준금액**이다. 바꾸면 결제예정(READY) 회차의 청구액이 즉시 다시 계산되고, 이후 생성되는 회차도 이 금액을 쓴다. 이미 결제된 회차는 그대로다. (관리자 화면의 금액 변경과 같은 구현)
- 서버가 0 이하를 거절하므로 미지정(0)이면 바디에 싣지 않는다. 특정 회차만 가감하려면 `OrderSubscriptionAdjustment.Create` 를 쓴다.

#### 범위로 회차조정 (`OrderSubscriptionAdjustment.Create`)

`CommerceOrderSubscriptionAdjustment` 에 `DurationFrom` / `DurationTo` / `IsUnlimited` 추가. 회차 지정 방법 3가지 (아래로 갈수록 넓다):

- `Duration: 5` → 5회차 한 건만
- `DurationFrom: 3, DurationTo: 7` → 3~7회차 각각 한 건씩 (총 5건)
- `DurationFrom: 3, IsUnlimited: &t` → 3회차부터 계약 끝까지 (레코드는 1건, `DurationTo` 는 무시)

상한은 계약 총회차이며, 총회차가 무제한인 계약은 60회차까지다. 이미 결제가 끝난 회차는 거절되고, 범위 중 한 회차라도 최종 금액이 음수면 전부 거절된다(부분 반영 없음).
`IsUnlimited` 는 `*bool` 이라 명시적 `false` 도 전송된다. 미지정 필드는 Ruby 의 `.compact` 와 동일하게 바디에서 빠진다 — `duration` 은 기존대로 기본값 1 이 항상 실린다.

### 2.5.0

#### Commerce scope(BOOTPAY-ROLE) 정합성 (동작 변경)

서버(commerce-api)가 `scope_invalid!` 로 supervisor / manager scope 를 요구하는 10개 엔드포인트가 `BOOTPAY-ROLE: user` 로 나가고 있었다. 요청 단위로 올바른 scope 를 붙인다. Java SDK 3.3.0 · Ruby SDK 와 같은 규약이다.

- `OrderSubscription` — `SupervisorApprove` / `SupervisorReject` / `SupervisorTerminate` / `SupervisorPause` / `SupervisorResume` → **supervisor**
- `Category` — `Create` / `Update` / `Destroy` → **supervisor**
- `UserGroup` — `UserCreate` / `UserDelete` → **manager**

부수 효과로 이 10개 호출에 `Idempotency-Key` 가 자동 부착된다 (다른 supervisor 메서드·Ruby SDK 와 동일). 요청 경로·바디는 변경 없다.
⚠️ 그동안 이 API 들은 올바른 키로도 scope 오류로 거절됐다. 우회하려고 role 을 직접 조작하던 코드가 있다면 제거해도 된다.

- 파라미터 struct 에 `IdempotencyKey` 필드(`json:"-"`)를 추가했다 (순수 추가 — 기존 필드·JSON 바디 불변). `Category.Destroy(categoryId, idempotencyKey ...string)` / `UserGroup.UserCreate(userGroupId, userId, idempotencyKey ...string)` / `UserGroup.UserDelete(...)` 는 가변 인자로 받아 기존 호출부가 그대로 컴파일된다.

#### Commerce 최상위 배열 응답 파싱 (버그 수정)

- 일부 엔드포인트(`GET categories`, `GET coupon`, `GET coupon/available`)는 객체가 아니라 **최상위 JSON 배열**을 내려준다. 이전에는 `map[string]interface{}` 로만 디코드를 시도하고 그 에러를 버려서 **호출자가 빈 map 을 error=nil 로 받았다.**
- 배열 응답은 `{"data": [...]}` 로 감싸 돌려준다 (Java SDK `BootpayStoreObject` 폴백과 동일). 객체 응답의 모양은 그대로다.
- 빈 본문은 빈 map, JSON 이 아닌 본문(HTML 5xx 등)은 이제 **에러**를 낸다 — 조용한 빈 map 이 성공으로 보이던 문제를 없앤다.

#### PG

- `Api.GetAccessToken()` 추가 — `Api.GetToken()` 의 별칭. 같은 패키지에서 `Api.GetToken()` 은 토큰을 *발급*하고 `CommerceApi.GetToken()` 은 저장된 값을 *읽어서* 이름과 의미가 반대였다. 기존 `GetToken()` 은 그대로 유지된다.

### 2.4.0
- NodeJS SDK 2.9.0 parity (2.7.0 ~ 2.9.0 변경분 반영). 기존 함수 시그니처·struct 필드는 모두 유지 — 신규 기능은 신규 메서드/optional 필드로만 추가.
- PG: 우선순위(순차) 결제 빌링키 조회 `LookupSequentialBillingKey(widgetKey, billingKey, userId)` 추가 — `GET subscribe/sequential_billing_key/{billing_key}?widget_key=&user_id=` (QueryEscape 적용).
- Commerce: 공통 요청 계층에 요청별 헤더 지원 신설.
  - 요청별로 지정한 `BOOTPAY-ROLE` 을 공통 계층이 덮어쓰지 않는다 (supervisor 전용 endpoint 대응).
  - `Idempotency-Key` 헤더 자동 생성(UUID v4, 외부 의존성 없이 crypto/rand) — 파라미터/인자로 직접 지정 가능.
  - DELETE body 전송 지원 (charge 해지·조정항목 삭제), multipart POST 시 form-data boundary 를 보존.
- Commerce: 신규 모듈
  - `MallSetting` — `GetMallSetting`/`Detail` (`GET mall-setting`), `UpdateMallSetting`/`Update` (`PUT mall-setting`, flatten 바디에 지정된 값만 전송 — `*bool`/`*int` 로 명시적 false/0 전송 가능). supervisor 전용.
  - `Webhook.SendTest` — `POST webhook/test` (`header_content_type` 파라미터, 테스트 웹훅 발송).
- Commerce: 수시결제(온디맨드) charge_key (supervisor 전용)
  - `OrderSubscription.SupervisorCharge` — `POST order_subscriptions/charge`. charge_key 는 body 로만 전송 (URL/query 금지).
  - `OrderSubscription.SupervisorChargeRevoke` — `DELETE order_subscriptions/charge` (body 전송). 해지 후 해당 키로 재결제 불가.
- Commerce: V1 Mall API
  - User — `UserLogin`, `UserSession`, `UserLogout`, `UserJoin`, `UserJoinCheck`, `UidExist`. 복수형 `users/...` 경로 사용 (v1 에 단수 라우트 없음). 회원 JWT 는 `Bootpay-User-JWT` 헤더로 값이 있을 때만 부착. `MALL_USER_JOIN_CHECK_*` 상수 추가.
  - Product — `Products` (page/limit 기본 1/20, category_id/sort/user_jwt), `ProductDetail(productId, userJwt, idempotencyKey)`.
- Commerce: 정정·확장
  - OrderSubscription.RequestIng 에 `Purchase`(`POST .../requests/ing/purchase`) / `Transfer`(`POST .../requests/ing/transfer`) 추가. Resume 파라미터에 `Reason` 추가.
  - Product.Create — 이미지가 있으면 multipart/form-data (`images[0]`, `images[1]` … 인덱싱), 없으면 JSON. 기존 구현의 이미지 없음 시 이중 요청 버그 수정.
  - Invoice — `ListWithParams(*InvoiceListParams)` 추가 (limit 기본 24, cs_type/user_id/product_type/css_at/cse_at). 기존 `List` 도 page/limit 기본값을 전송하도록 정렬. 응답 data 는 `{ list, count }` 구조 (`{ items, total }` 아님 — Go 는 map 반환이라 메서드 주석으로 문서화). `Notify` 의 sendTypes 가 nil 이면 `send_types` 키 미전송.
  - OrderCancel — `OrderCancelActionParams` 에 정식 필드 `OrderCancellationRequestId` 추가 (구 `OrderCancelRequestHistoryId` 도 계속 동작, 둘 다 세팅 시 신 필드 우선). 서버가 읽는 `Message` 필드 추가.
  - OrderSubscriptionAdjustment — `Delete` 는 대상 ID 를 query 가 아니라 **body** 로 전송. `Update` 에 `Adjustments` 배열 지원 (서버는 duration 회차 단위로 교체, duration 기본 1). `Create` 는 price/duration/tax_free_price 기본값 0/1/0 명시 전송.
  - 파라미터 확장 — UserGroupLimitParams 에 `LimitMonthPurchase`/`LimitWeekPurchase` (*int, 서버 정식 인자명 — Update 로는 한도 미반영); OrderListParams 에 `SearchDateFrom`/`SearchDateTo` (CssAt/CseAt 는 서버 별칭으로 유지); OrderSubscriptionListParams 에 `SearchDateFrom`/`SearchDateTo`/`Status`(*int); OrderSubscriptionRequestListParams 에 `OrderSubscriptionId`/`UserId`/`UserGroupId`; OrderSubscriptionUpdateParams 에 계약변경 필드 일괄 추가 (ProductId/OrderName/Quantity/UseFreeTrial 등).
- Commerce: endpoint 별 `BOOTPAY-ROLE` scope 명시
  - manager — 상품 쓰기(Create/CreateSimple/Update/Status/Delete), UserGroup Limit/AggregateTransaction.
  - supervisor — 구독 계약변경(OrderSubscription.Update), 조정항목(Create/Update/Delete), 요청 승인(OrderSubscriptionRequest.Update), charge/chargeRevoke, MallSetting, OrderCancel Approve/Reject.
  - user — requests/ing 계열, invoice, orderCancel List/Withdraw, uid-exist.
  - OrderSubscriptionRequest List/Detail 은 project_id 유무로 supervisor/user 분기.
  - Store 조회에 `Idempotency-Key` 자동 부착 (`InfoWithIdempotencyKey`/`DetailWithIdempotencyKey` 로 직접 지정 가능).
- Commerce: OrderSubscriptionBill.List parity — page/limit 기본 1/20 상시 전송, `BOOTPAY-ROLE: user` + `Idempotency-Key` 자동 부착. `OrderSubscriptionBillListParams` 에 `IdempotencyKey` 필드 추가.
- Commerce: `ProductStatusParams` 에 `UseSalePeriod`/`SaleStartAt`/`SaleEndAt` 추가.
- Commerce: OrderSubscriptionRequest Update 의 Extra 유실 수정 — 기존에는 `Extra` 가 body 에서 조용히 누락됐다. `OrderSubscriptionRequestUpdateBody` 에 `MarshalJSON` 을 구현해 Extra 를 body 에 병합하고, 해지 승인용 타입 필드 `Price`/`TaxFreePrice`/`TerminationFee`/`LastBillRefundPrice`/`FinalFee`/`ServiceEndAt` (*int — 명시적 0 전송 가능) 를 Params/Body 에 추가 (같은 키 충돌 시 타입 필드 우선, nil Extra 값 미전송).
- 테스트: 기존 라이브 통합 테스트 전체에 `BOOTPAY_ENV=development` 게이트 추가 — 기본(production) 환경에서 `go test ./...` 가 실서버를 호출하던 문제 수정 (네트워크 없는 테스트 2종은 게이트 제외). Example 함수들은 `Output:` 지시자를 비활성화해 go test 실행에서 제외 (라이브 예제 문서용으로 유지).
- 테스트: wire-format(URL·헤더·바디) mock 검증 테스트 추가 — 신규 기능 (`commerce_parity_mock_test.go`, `pg_sequential_billing_mock_test.go`) 및 변경 기능 회귀 (`commerce_parity_changed_mock_test.go`, httptest 실서버 왕복 검증 포함: bill.List·request.Detail project_id 분기·mallSetting alias·Extra 병합·sale period 필드). 신규 endpoint 라이브 테스트는 `BOOTPAY_ENV=development` 전용 게이트 (`commerce_parity_live_test.go`).

### 2.3.0
- 모듈 레이아웃 복원 — `bootpay/` 서브디렉토리에 있던 `go.mod` 와 모든 `.go` 파일을 repo root 로 이동. v2.0.9 시점 레이아웃 복원. 이전 v2.1.0 ~ v2.2.0 은 module path 와 디렉토리 구조 불일치로 Go module proxy 에 publish 되지 않음 (실제 사용자는 v2.0.9 에 묶여 있었음). v2.3.0 부터 다시 정상 publish.
- 인증: client_key/secret_key Basic Auth 지원 (PG + Commerce 공통).
  - 기존 application_id/private_key Bearer 방식 하위 호환 유지.
  - PG: `NewAPIWithClientKey(clientKey, secretKey, client, mode)` 팩토리 추가.
    - ck/sk 모드에서는 매 요청 자동 Basic Auth 헤더 부착 — `GetToken()` 은 합성 응답을 반환하며 `request/token` 호출이 발생하지 않음.
    - `RestConfig` 에 `ClientKey` / `SecretKey` 필드 추가 (`omitempty`).
  - Commerce: `CommerceApi` 의 모든 호출이 ck/sk 로 Basic Auth 사용. ck/sk 누락 시 Authorization 헤더 미부착.
- `WalletRequest`, `RequestWalletPayment`, `WalletPaymentResponse`, `WalletDataResp`, `GetUserWallets` `Deprecated` doc 추가 — 다음 메이저 버전에서 제거 예정.
- `HttpStatus` 응답 struct 필드 (10개 response 타입) 와 `result["http_status"]` map key 를 deprecated 처리.
  - 동작 변경 없음 — 필드/map key 모두 그대로 유지하며 `go vet` / IDE 에서 사용 시 경고만 표시.
  - 성공 여부는 함수 반환 `error` 값 또는 응답 `Status` 필드로 판단 권장.
  - 다음 메이저 버전(v3) 에서 제거 예정. 기존 가맹점 코드는 그대로 컴파일·동작.
- `GetToken` 응답 디코딩 견고성 — JSON 파싱 실패는 에러로 반환, ck/sk 모드는 빈 access_token + http_status:200 합성 응답.
- 테스트 인프라: `.env` / `BOOTPAY_AUTH_MODE=new|legacy` / `BOOTPAY_ENV` 토글로 ck/sk · legacy 양쪽 검증. `pg_token_test.go` 의 ck/sk 테스트는 AUTH_MODE 와 무관하게 ck/sk 인스턴스 직접 생성.

### 2.2.0
- Commerce API 추가
  - User 모듈 (Token, Join, CheckExist, Login, List, Detail, Update, Delete, AuthenticationData)
  - UserGroup 모듈 (Create, List, Detail, Update, UserCreate, UserDelete, Limit, AggregateTransaction)
  - Product 모듈 (List, Create, CreateSimple, Detail, Update, Status, Delete)
  - Invoice 모듈 (List, Create, Detail, Notify)
  - Order 모듈 (List, Detail, Month)
  - OrderCancel 모듈 (List, Request, Withdraw, Approve, Reject)
  - OrderSubscription 모듈 (List, Detail, Update, RequestIng.Pause/Resume/CalculateTerminationFee/Termination)
  - OrderSubscriptionBill 모듈 (List, Detail, Update)
  - OrderSubscriptionAdjustment 모듈 (Create, Update, Delete)
- NewAPI() 함수 추가 (Go 표준 팩토리 패턴)
- NewCommerceAPI() 함수 추가
- 기존 Api{}.New() 및 NewCommerceApi() 하위 호환성 유지

### 2.1.5
- 배송등록 api 필드 추가 

### 2.1.4
- 예약 조회 API 추가 

### 2.1.3
- 계좌 자동이체 API 추가 

### 2.0.9
- 본인인증 REST API 추가 

### 2.0.8
- 현금영수증 API 추가 
- return 타입에 http_status 추가 
- getToken Api 호출시 http_status_code -> http_status 로 키 변경 

### 2.0.7
-  putShippingStart -> PutShippingStart renamed function 

### 2.0.6
-  go.sum added

### 2.0.5
-  package name v2 added

### 2.0.4
-  shipping api http method change get -> put

### 2.0.3
-  shipping model field added

### 2.0.2
-  republish

### 2.0.1
-  escrow api added

### 2.0.0 (2-x-development)
-  bootpay api v1 -> v2 upgrade

### 1.0.7
- verify response date update 

### 1.0.6
- reserve api schedyleType 값이 비어있을때 보완처리  

### 1.0.5
- rename interface

### 1.0.4
- rename interface

### 1.0.3
- package name update

### 1.0.2
- response data type update

### 1.0.1
- response data update

### 1.0.0
- first release  
