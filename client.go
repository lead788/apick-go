// Package apick 은 에이픽(APICK) API 를 API 키로 호출하는 Go 클라이언트다. 표준 라이브러리만 쓴다.
//
// Package apick is a client for the APICK API. It uses only the standard library.
//
//	client, err := apick.NewClient("")            // 빈 값이면 APICK_API_KEY 환경변수를 읽는다
//	result, err := client.BusinessDetails(ctx, apick.Params{"biz_no": "4398700761"})
package apick

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL 은 기본 서버 주소다.
const DefaultBaseURL = "https://apick.app"

const (
	defaultTimeout = 30 * time.Second
	userAgent      = "apick-go"
	maxBodyBytes   = 64 << 20
)

var (
	pathPattern   = regexp.MustCompile(`^/rest/[A-Za-z0-9_\-./]+$`)
	keyPattern    = regexp.MustCompile(`[\s\x00-\x1f\x7f]`)
	bearerPattern = regexp.MustCompile(`(?i)(Bearer\s+)[\w.\-]+`)
	filenameStar  = regexp.MustCompile(`(?i)filename\*=UTF-8''([^;]+)`)
	filenamePlain = regexp.MustCompile(`(?i)filename="?([^";]+)"?`)
)

// ServiceDef 는 서비스 하나의 호출 정의다.
type ServiceDef struct {
	Endpoint       string
	Method         string
	JSON           bool
	Binary         bool
	Auto           bool // 응답에 따라 파일 또는 JSON
	TimeoutSeconds float64
}

// Meta 는 호출 정보다. 값이 없으면 nil 이다.
type Meta struct {
	// Cost 는 사용한 포인트다.
	Cost *float64
	// DurationMs 는 처리 시간(밀리초)이다.
	DurationMs *float64
}

// Result 는 호출 결과다. JSON 결과는 Data 에, 파일 결과는 Content 에 담긴다.
type Result struct {
	// Data 는 응답의 data 항목(JSON)이다. 파일 결과에서는 비어 있다.
	Data json.RawMessage
	Meta Meta
	// Content, ContentType, Filename 은 파일(바이너리) 결과다.
	Content     []byte
	ContentType string
	Filename    string
}

// Unmarshal 은 Data 를 v 로 읽는다.
func (r *Result) Unmarshal(v any) error { return json.Unmarshal(r.Data, v) }

// Option 은 클라이언트 설정이다.
type Option func(*Client) error

// CallOption 은 호출별 설정이다.
type CallOption func(*callConfig)

type callConfig struct {
	auto           bool
	idempotencyKey string
	timeout        time.Duration
}

// WithBaseURL 은 서버 주소를 바꾼다. https 만 허용한다(시험용 루프백 제외).
func WithBaseURL(base string) Option {
	return func(c *Client) error {
		parsed, err := url.Parse(base)
		if err != nil || parsed.Host == "" {
			return errors.New("apick: base URL must be an http(s) URL")
		}
		host := parsed.Hostname()
		loopback := host == "127.0.0.1" || host == "localhost" || host == "::1"
		if parsed.Scheme != "https" && !(parsed.Scheme == "http" && loopback) {
			return errors.New("apick: base URL must use https")
		}
		c.baseURL = strings.TrimRight(base, "/")
		return nil
	}
}

// WithTimeout 은 호출 기본 제한 시간을 바꾼다.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("apick: timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithHTTPClient 는 전송에 쓸 http.Client 를 지정한다. 리디렉션은 항상 따라가지 않는다.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) error {
		if h == nil {
			return errors.New("apick: http client is nil")
		}
		clone := *h
		clone.CheckRedirect = noRedirect
		c.http = &clone
		return nil
	}
}

// WithIdempotencyKey 는 같은 요청을 다시 보내도 한 번만 처리되게 하는 키를 붙인다.
func WithIdempotencyKey(key string) CallOption {
	return func(c *callConfig) { c.idempotencyKey = key }
}

// WithCallTimeout 은 이 호출의 제한 시간을 바꾼다.
func WithCallTimeout(d time.Duration) CallOption {
	return func(c *callConfig) { c.timeout = d }
}

func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// Client 는 에이픽 API 클라이언트다. 여러 고루틴에서 함께 써도 안전하다.
type Client struct {
	apiKey  string
	baseURL string
	timeout time.Duration
	http    *http.Client
}

// NewClient 는 클라이언트를 만든다. apiKey 가 비어 있으면 APICK_API_KEY 환경변수를 읽는다.
// 키는 https://apick.app 에서 발급받는다.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		key = strings.TrimSpace(os.Getenv("APICK_API_KEY"))
	}
	if key == "" || keyPattern.MatchString(key) {
		return nil, errors.New("apick: API key is required: pass it to NewClient or set APICK_API_KEY")
	}
	c := &Client{
		apiKey:  key,
		baseURL: DefaultBaseURL,
		http:    &http.Client{CheckRedirect: noRedirect},
	}
	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// String 은 키를 드러내지 않는다.
func (c *Client) String() string { return "apick.Client{baseURL: " + c.baseURL + "}" }

// Call 은 이름으로 서비스를 호출한다(Services 참고).
func (c *Client) Call(ctx context.Context, service string, params Params, opts ...CallOption) (*Result, error) {
	def, ok := Services[service]
	if !ok {
		return nil, errors.New("apick: unknown service: " + service)
	}
	cfg := callConfig{timeout: c.timeout}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.timeout <= 0 {
		cfg.timeout = time.Duration(def.TimeoutSeconds * float64(time.Second))
	}
	cfg.auto = def.Auto
	return c.execute(ctx, def.Method, def.Endpoint, params, def.JSON, def.Binary, cfg)
}

// Request 는 /rest/ 아래 임의 경로를 호출한다(작업 번호가 든 경로 등).
func (c *Client) Request(ctx context.Context, method, path string, params Params, sendJSON, binary bool, opts ...CallOption) (*Result, error) {
	method = strings.ToUpper(method)
	if method != "GET" && method != "POST" {
		return nil, errors.New("apick: method must be GET or POST")
	}
	if !pathPattern.MatchString(path) || strings.Contains(path, "..") || strings.Contains(path, "//") {
		return nil, errors.New("apick: path must look like /rest/<name>")
	}
	cfg := callConfig{timeout: c.timeout}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.timeout <= 0 {
		cfg.timeout = defaultTimeout
	}
	return c.execute(ctx, method, path, params, sendJSON, binary, cfg)
}

func (c *Client) redact(text string) string {
	out := strings.ReplaceAll(text, c.apiKey, "***")
	return bearerPattern.ReplaceAllString(out, "${1}***")
}

// fillPath 는 경로의 {이름} 자리를 params 값으로 채우고, 쓴 값은 params 에서 뺀다.
func fillPath(endpoint string, params map[string]any) (string, map[string]any, error) {
	if !strings.Contains(endpoint, "{") {
		return endpoint, params, nil
	}
	rest := map[string]any{}
	for key, value := range params {
		rest[key] = value
	}
	for _, match := range placeholderPattern.FindAllStringSubmatch(endpoint, -1) {
		id := ""
		if value, found := rest[match[1]]; found && value != nil {
			id = fmt.Sprint(value)
		}
		if !segmentPattern.MatchString(id) {
			return "", nil, errors.New("apick: " + match[1] + " is required and must be a plain identifier")
		}
		delete(rest, match[1])
		endpoint = strings.Replace(endpoint, match[0], id, 1)
	}
	return endpoint, rest, nil
}

var (
	placeholderPattern = regexp.MustCompile(`\{([A-Za-z0-9_]+)\}`)
	segmentPattern     = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
)

func (c *Client) execute(ctx context.Context, method, endpoint string, params Params, sendJSON, binary bool, cfg callConfig) (*Result, error) {
	endpoint, payload, err := fillPath(endpoint, map[string]any(params))
	if err != nil {
		return nil, err
	}
	target := c.baseURL + endpoint
	var body io.Reader
	contentType := ""

	switch {
	case method == "GET":
		fields, err := flatten(payload, endpoint)
		if err != nil {
			return nil, err
		}
		query := url.Values{}
		for _, f := range fields {
			if f.file != nil {
				return nil, errors.New("apick: GET requests cannot carry files")
			}
			query.Add(f.name, f.text)
		}
		if len(query) > 0 {
			target += "?" + query.Encode()
		}
	case sendJSON:
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(raw)
		contentType = "application/json"
	default:
		fields, err := flatten(payload, endpoint)
		if err != nil {
			return nil, err
		}
		raw, ct, err := encodeMultipart(fields)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(raw)
		contentType = ct
	}

	if cfg.idempotencyKey != "" && (len(cfg.idempotencyKey) > 128 || strings.ContainsAny(cfg.idempotencyKey, "\r\n")) {
		return nil, errors.New("apick: idempotency key must be at most 128 characters")
	}

	ctx, cancel := context.WithTimeout(ctx, cfg.timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, &Error{Message: c.redact(err.Error()), Code: CodeNetworkError}
	}
	if binary || cfg.auto {
		request.Header.Set("Accept", "*/*")
	} else {
		request.Header.Set("Accept", "application/json")
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("User-Agent", userAgent)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	if cfg.idempotencyKey != "" {
		request.Header.Set("X-Idempotency-Key", cfg.idempotencyKey)
	}

	response, err := c.http.Do(request)
	if err != nil {
		var netErr net.Error
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
			return nil, &Error{Message: "APICK request timed out after " + cfg.timeout.String() + ".", Code: CodeTimeout}
		}
		if errors.Is(err, context.Canceled) {
			return nil, &Error{Message: "APICK request was canceled.", Code: CodeNetworkError}
		}
		message := err.Error()
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			message = urlErr.Err.Error()
		}
		return nil, &Error{Message: c.redact(message), Code: CodeNetworkError}
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, maxBodyBytes))
	if err != nil {
		return nil, &Error{Message: c.redact(err.Error()), Status: response.StatusCode, Code: CodeNetworkError}
	}
	return finish(response, raw, binary, cfg.auto)
}

func numberOf(value any) *float64 {
	switch v := value.(type) {
	case float64:
		return &v
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return &f
		}
	}
	return nil
}

func objectOf(value any) map[string]any {
	if m, ok := value.(map[string]any); ok {
		return m
	}
	return nil
}

func truthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case float64:
		return v != 0
	}
	return true
}

func stringOf(value any) string {
	if s, ok := value.(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func publicMessage(body map[string]any) string {
	data, result := objectOf(body["data"]), objectOf(body["result"])
	// data.error, result.error 순서로 찾는다.
	ordered := []any{}
	if data != nil {
		ordered = append(ordered, data["error"])
	}
	if result != nil {
		ordered = append(ordered, result["error"])
	}
	ordered = append(ordered, body["error"], body["message"], body["msg"])
	for _, candidate := range ordered {
		if s := stringOf(candidate); s != "" {
			return s
		}
	}
	return "APICK request failed."
}

func serviceCode(body map[string]any) string {
	if data := objectOf(body["data"]); data != nil {
		if s := stringOf(data["code"]); s != "" {
			return s
		}
		if s := stringOf(data["error_code"]); s != "" {
			return s
		}
	}
	if result := objectOf(body["result"]); result != nil {
		return stringOf(result["error_code"])
	}
	return ""
}

func filenameOf(header, fallback string) string {
	if header == "" {
		return fallback
	}
	clean := strings.NewReplacer("\\", "_", "/", "_")
	if m := filenameStar.FindStringSubmatch(header); m != nil {
		if decoded, err := url.PathUnescape(m[1]); err == nil {
			return clean.Replace(decoded)
		}
	}
	if m := filenamePlain.FindStringSubmatch(header); m != nil {
		return clean.Replace(strings.TrimSpace(m[1]))
	}
	return fallback
}

func finish(response *http.Response, raw []byte, binary, auto bool) (*Result, error) {
	status := response.StatusCode
	ok := status >= 200 && status < 300
	contentType := strings.ToLower(response.Header.Get("Content-Type"))
	isJSON := strings.Contains(contentType, "application/json") || strings.Contains(contentType, "+json")

	if (binary || auto) && !isJSON && ok {
		mediaType := strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0])
		if mediaType == "" {
			mediaType = "application/octet-stream"
		}
		return &Result{
			Content:     raw,
			ContentType: mediaType,
			Filename:    filenameOf(response.Header.Get("Content-Disposition"), ""),
			Meta:        Meta{Cost: numberOf(response.Header.Get("cost")), DurationMs: numberOf(response.Header.Get("ms"))},
		}, nil
	}

	var parsed any
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return nil, &Error{Message: "APICK returned an unexpected response (HTTP " + strconv.Itoa(status) + ").", Status: status, Code: CodeInvalidResp}
		}
	}
	body := objectOf(parsed)
	if body == nil {
		body = map[string]any{}
	}
	data, result, api := objectOf(body["data"]), objectOf(body["result"]), objectOf(body["api"])
	failed := (data != nil && truthy(data["error"])) || (result != nil && truthy(result["error"])) || (api != nil && api["success"] == false)

	if binary && ok && !failed && data != nil && data["pdf"] == "preparing" {
		return nil, &Error{
			Message: "APICK has accepted the job but the PDF is not ready yet.", Status: status, Code: CodePDFPreparing,
			ServiceCode: "REGISTRY_PDF_PREPARING", JobID: stringOf(data["job_id"]),
		}
	}
	if !ok || failed || binary {
		code := CodeAPIError
		if status == 401 {
			code = CodeAuthError
		}
		retry := 0.0
		if v := numberOf(response.Header.Get("Retry-After")); v != nil && *v > 0 {
			retry = *v
		}
		return nil, &Error{Message: publicMessage(body), Status: status, Code: code, ServiceCode: serviceCode(body), RetryAfter: retry}
	}

	meta := Meta{}
	if api != nil {
		meta.Cost, meta.DurationMs = numberOf(api["cost"]), numberOf(api["ms"])
	}
	if meta.Cost == nil {
		meta.Cost = numberOf(response.Header.Get("cost"))
	}
	if meta.DurationMs == nil {
		meta.DurationMs = numberOf(response.Header.Get("ms"))
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	payload := json.RawMessage(raw)
	if err := json.Unmarshal(raw, &envelope); err == nil && envelope.Data != nil {
		payload = envelope.Data
	}
	return &Result{Data: payload, Meta: meta}, nil
}
