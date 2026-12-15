# apick-go — APICK API Go client

**에이픽(APICK) 한국 데이터·AI API를 API 키 하나로 호출하는 Go 클라이언트** · **Go client for the APICK API (standard library only)**

[![Go Reference](https://pkg.go.dev/badge/github.com/lead788/apick-go.svg)](https://pkg.go.dev/github.com/lead788/apick-go)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

사업자·신분증·OCR·계좌·택배·부동산·차량·웹 데이터(페이지 Markdown, 검색, 크롤, llms.txt, 딥 리서치) 등 217개 호출을 메서드로 제공합니다. 외부 모듈 없이 표준 라이브러리만 씁니다(Go 1.21+).
217 service methods using only the standard library: business lookup, ID checks, OCR, parcel tracking, web data and more.

## 설치 / Install

```bash
go get github.com/lead788/apick-go@latest
```

## 빠른 시작 / Quick start

API 키는 [apick.app](https://apick.app) 가입 후 마이페이지에서 발급받습니다(가입 시 무료 포인트 제공). / Get an API key at [apick.app](https://apick.app).

```bash
export APICK_API_KEY="<내_인증키>"
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	apick "github.com/lead788/apick-go"
)

func main() {
	client, err := apick.NewClient("") // 빈 값이면 APICK_API_KEY 환경변수를 읽습니다 / reads APICK_API_KEY
	if err != nil {
		log.Fatal(err)
	}

	result, err := client.BusinessDetails(context.Background(), apick.Params{"biz_no": "4398700761"})
	if err != nil {
		log.Fatal(err)
	}

	var data map[string]any
	_ = result.Unmarshal(&data) // 응답의 data / the response "data"
	fmt.Println(data)
	if result.Meta.Cost != nil {
		fmt.Println("사용한 포인트 / points:", *result.Meta.Cost)
	}
}
```

요청 값 이름은 REST 파라미터 이름 그대로입니다. 파라미터와 응답은 [개발가이드](https://apick.app/dev_guide)에, 모든 메서드 목록은 [SERVICES.md](SERVICES.md)에 있습니다.
Parameter names are the REST parameter names; see the [developer guide](https://apick.app/dev_guide). All methods are listed in [SERVICES.md](SERVICES.md).

### 웹 데이터 / Web data

```go
page, _ := client.WebScrape(ctx, apick.Params{"url": "https://example.com"})              // 페이지 → Markdown
found, _ := client.WebSearch(ctx, apick.Params{"query": "에이픽 API"})                       // 검색
site, _ := client.WebLlmstxt(ctx, apick.Params{"url": "https://example.com"})             // llms.txt 생성
answer, _ := client.WebResearch(ctx, apick.Params{"query": "한국 사업자 조회 API 비교"})     // 근거 링크가 달린 종합 답변
```

Firecrawl·Jina Reader 호환 호출도 같은 방식입니다 / Firecrawl- and Jina-compatible calls work the same way: `FirecrawlLlmstxt`, `JinaReaderPost`, `JinaDeepSearch`.

### 파일 보내기·받기, 호출 옵션 / Files and call options

```go
client.Ocr(ctx, apick.Params{"image": imageBytes}) // []byte 는 파일 항목이 됩니다 / []byte becomes a file part
client.WebScrape(ctx, params, apick.WithIdempotencyKey("job-001"), apick.WithCallTimeout(20*time.Second))

file, err := client.CourtAuctionJobFile(ctx, apick.Params{"job_id": "..."}) // 파일 결과 / binary result
os.WriteFile(file.Filename, file.Content, 0o600)                            // Content, ContentType, Filename
```

`Request()` 는 `/rest/` 아래 경로만 허용합니다. / `Request()` only accepts `/rest/...` paths.

## 오류 / Errors

실패하면 `*apick.Error` 를 돌려줍니다(`errors.As` 로 확인). / Failures return `*apick.Error`.

| 필드 / field | 뜻 / meaning |
| --- | --- |
| `Status` | HTTP 상태 코드(네트워크 오류는 0) |
| `Code` | `CodeAuthError`(401), `CodeAPIError`, `CodeTimeout`, `CodeNetworkError`, `CodeInvalidResp`, `CodePDFPreparing` |
| `ServiceCode` | 서비스가 돌려준 오류 코드 / service error code |
| `RetryAfter` | 다시 시도할 때까지의 초 / seconds before retrying |

```go
var apiErr *apick.Error
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.Status, apiErr.Code, apiErr.ServiceCode, apiErr.Message)
}
```

## 보안 / Security

- 키는 인자 또는 `APICK_API_KEY` 환경변수로만 받고, 오류 메시지·`String()` 에 남기지 않습니다. / The key never appears in errors or `String()`.
- 리디렉션을 따라가지 않으며 `https` 만 허용합니다(시험용 루프백 제외). / Redirects are not followed; only `https` is allowed (loopback for tests).
- 취약점 제보: [SECURITY.md](SECURITY.md)

## FAQ

**키가 없으면? / No key?** `NewClient` 가 오류를 돌려줍니다. [apick.app](https://apick.app) 에서 발급받으세요.
**MCP 로 쓰려면? / Use it as MCP?** [apick-mcp](https://github.com/lead788/apick-mcp-python) (`uvx apick-mcp`).
**Python / Node.js?** [apick-api (Python)](https://github.com/lead788/apick-api-python) · [apick-api (npm)](https://www.npmjs.com/package/apick-api)

## 라이선스 / License

MIT
