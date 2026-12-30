package apick

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const testKey = "test-key-123456789"

type seenRequest struct {
	Method string
	Path   string
	Query  string
	Header http.Header
	Body   []byte
}

func newServer(t *testing.T) (*httptest.Server, *[]seenRequest, *sync.Mutex) {
	t.Helper()
	var mu sync.Mutex
	var seen []seenRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		seen = append(seen, seenRequest{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Clone(), body})
		mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer "+testKey {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`{"data":{"error":"인증키가 올바르지 않습니다."}}`))
			return
		}
		switch r.URL.Path {
		case "/rest/biz_detail", "/rest/web_scrape":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"ok":true},"api":{"success":true,"cost":10,"ms":12}}`))
		case "/rest/fail_case":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"error":"실패","error_code":"SOME_CODE"},"api":{"success":false}}`))
		case "/rest/redirect_case":
			http.Redirect(w, r, "http://127.0.0.1:1/steal", http.StatusFound)
		case "/rest/file_case":
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", `attachment; filename="a.pdf"`)
			w.Header().Set("cost", "30")
			_, _ = w.Write([]byte("%PDF-1.4 fake"))
		case "/rest/preparing_case":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"pdf":"preparing","job_id":"job1"}}`))
		case "/rest/bad_json":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>"))
		case "/rest/limited":
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(429)
			_, _ = w.Write([]byte(`{"data":{"error":"잠시 후 다시"}}`))
		case "/rest/slow":
			time.Sleep(300 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{}}`))
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"echo":"` + r.URL.Path + `"},"api":{"cost":1}}`))
		}
	}))
	t.Cleanup(server.Close)
	return server, &seen, &mu
}

func newTestClient(t *testing.T, base string, opts ...Option) *Client {
	t.Helper()
	client, err := NewClient(testKey, append([]Option{WithBaseURL(base)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestJSONServiceSendsJSONAndBearer(t *testing.T) {
	server, seen, _ := newServer(t)
	client := newTestClient(t, server.URL)
	result, err := client.WebScrape(context.Background(), Params{"url": "https://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := result.Unmarshal(&data); err != nil || data["ok"] != true {
		t.Fatalf("data=%v err=%v", data, err)
	}
	sent := (*seen)[0]
	if sent.Header.Get("Authorization") != "Bearer "+testKey {
		t.Fatal("missing bearer")
	}
	if !strings.HasPrefix(sent.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("content-type %q", sent.Header.Get("Content-Type"))
	}
	var body map[string]string
	if err := json.Unmarshal(sent.Body, &body); err != nil || body["url"] != "https://example.com" {
		t.Fatalf("body %s", sent.Body)
	}
}

func TestFormServiceSendsMultipartWithNestedFields(t *testing.T) {
	server, seen, _ := newServer(t)
	client := newTestClient(t, server.URL)
	result, err := client.BusinessDetails(context.Background(), Params{"biz_no": "4398700761", "options": map[string]any{"a": []any{1, true}}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Meta.Cost == nil || *result.Meta.Cost != 10 || result.Meta.DurationMs == nil || *result.Meta.DurationMs != 12 {
		t.Fatalf("meta %+v", result.Meta)
	}
	sent := (*seen)[0]
	mediaType, params, err := mime.ParseMediaType(sent.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		t.Fatalf("content-type %q", sent.Header.Get("Content-Type"))
	}
	reader := multipart.NewReader(strings.NewReader(string(sent.Body)), params["boundary"])
	got := map[string]string{}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		value, _ := io.ReadAll(part)
		got[part.FormName()] = string(value)
	}
	want := map[string]string{"biz_no": "4398700761", "options[a][0]": "1", "options[a][1]": "true"}
	for key, value := range want {
		if got[key] != value {
			t.Fatalf("%s=%q want %q (all %v)", key, got[key], value, got)
		}
	}
}

func TestGetServiceUsesQueryString(t *testing.T) {
	server, seen, _ := newServer(t)
	client := newTestClient(t, server.URL)
	var name string
	for key, def := range Services {
		if def.Method == "GET" && !def.Binary && !strings.Contains(def.Endpoint, "{") && (name == "" || key < name) {
			name = key
		}
	}
	if name == "" {
		t.Skip("no GET service")
	}
	if _, err := client.Call(context.Background(), name, Params{"job_id": "abc 1"}); err != nil {
		t.Fatal(err)
	}
	sent := (*seen)[0]
	if sent.Method != "GET" || !strings.Contains(sent.Query, "job_id=abc+1") {
		t.Fatalf("%s ?%s", sent.Method, sent.Query)
	}
}

func asAPIError(t *testing.T, err error) *Error {
	t.Helper()
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *Error, got %T %v", err, err)
	}
	return apiErr
}

func TestErrorBodyHasServiceCode(t *testing.T) {
	server, _, _ := newServer(t)
	client := newTestClient(t, server.URL)
	_, err := client.Request(context.Background(), "POST", "/rest/fail_case", nil, false, false)
	apiErr := asAPIError(t, err)
	if apiErr.Code != CodeAPIError || apiErr.ServiceCode != "SOME_CODE" || apiErr.Message != "실패" {
		t.Fatalf("%+v", apiErr)
	}
}

func TestWrongKeyIsAuthErrorAndNeverEchoed(t *testing.T) {
	server, _, _ := newServer(t)
	bad, err := NewClient("wrong-key-000000", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	_, err = bad.BusinessDetails(context.Background(), Params{"biz_no": "1"})
	apiErr := asAPIError(t, err)
	if apiErr.Code != CodeAuthError || apiErr.Status != 401 || strings.Contains(apiErr.Message, "wrong-key-000000") {
		t.Fatalf("%+v", apiErr)
	}
}

func TestRetryAfterIsReported(t *testing.T) {
	server, _, _ := newServer(t)
	client := newTestClient(t, server.URL)
	_, err := client.Request(context.Background(), "POST", "/rest/limited", nil, false, false)
	if apiErr := asAPIError(t, err); apiErr.RetryAfter != 7 {
		t.Fatalf("%+v", apiErr)
	}
}

func TestBinaryResult(t *testing.T) {
	server, _, _ := newServer(t)
	client := newTestClient(t, server.URL)
	result, err := client.Request(context.Background(), "GET", "/rest/file_case", nil, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Content) != "%PDF-1.4 fake" || result.Filename != "a.pdf" || result.ContentType != "application/pdf" || result.Meta.Cost == nil || *result.Meta.Cost != 30 {
		t.Fatalf("%+v", result)
	}
}

func TestPDFPreparingIsDistinct(t *testing.T) {
	server, _, _ := newServer(t)
	client := newTestClient(t, server.URL)
	_, err := client.Request(context.Background(), "GET", "/rest/preparing_case", nil, false, true)
	if apiErr := asAPIError(t, err); apiErr.Code != CodePDFPreparing || apiErr.JobID != "job1" {
		t.Fatalf("%+v", apiErr)
	}
}

func TestInvalidResponse(t *testing.T) {
	server, _, _ := newServer(t)
	client := newTestClient(t, server.URL)
	_, err := client.Request(context.Background(), "POST", "/rest/bad_json", nil, false, false)
	if apiErr := asAPIError(t, err); apiErr.Code != CodeInvalidResp {
		t.Fatalf("%+v", apiErr)
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	server, seen, mu := newServer(t)
	client := newTestClient(t, server.URL)
	if _, err := client.Request(context.Background(), "POST", "/rest/redirect_case", nil, false, false); err == nil {
		t.Fatal("expected an error")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(*seen) != 1 {
		t.Fatalf("requests %d", len(*seen))
	}
}

func TestTimeout(t *testing.T) {
	server, _, _ := newServer(t)
	client := newTestClient(t, server.URL)
	_, err := client.Request(context.Background(), "POST", "/rest/slow", nil, false, false, WithCallTimeout(50*time.Millisecond))
	if apiErr := asAPIError(t, err); apiErr.Code != CodeTimeout {
		t.Fatalf("%+v", apiErr)
	}
}

func TestNetworkErrorDoesNotLeakKey(t *testing.T) {
	client, err := NewClient(testKey, WithBaseURL("http://127.0.0.1:1"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.BusinessDetails(context.Background(), Params{"biz_no": "1"})
	apiErr := asAPIError(t, err)
	if apiErr.Code != CodeNetworkError || strings.Contains(apiErr.Message, testKey) || strings.Contains(client.String(), testKey) {
		t.Fatalf("%+v", apiErr)
	}
}

func TestIdempotencyHeader(t *testing.T) {
	server, seen, _ := newServer(t)
	client := newTestClient(t, server.URL)
	if _, err := client.BusinessDetails(context.Background(), Params{"biz_no": "1"}, WithIdempotencyKey("abc-1")); err != nil {
		t.Fatal(err)
	}
	if (*seen)[0].Header.Get("X-Idempotency-Key") != "abc-1" {
		t.Fatal("missing idempotency header")
	}
}

func TestKeyFromEnvironmentAndValidation(t *testing.T) {
	t.Setenv("APICK_API_KEY", testKey)
	if _, err := NewClient("", WithBaseURL("http://127.0.0.1:9")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APICK_API_KEY", "")
	for _, bad := range []string{"", "   ", "a b", "a\nb"} {
		if _, err := NewClient(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
	if _, err := NewClient(testKey, WithBaseURL("http://example.com")); err == nil {
		t.Fatal("plain http must be rejected")
	}
	if _, err := NewClient(testKey, WithBaseURL("http://localhost:1")); err != nil {
		t.Fatal(err)
	}
}

func TestRequestPathIsRestricted(t *testing.T) {
	client := newTestClient(t, "http://127.0.0.1:9")
	for _, bad := range []string{"/admin", "/rest/../x", "rest/x", "/rest/a?b=1", "https://evil/rest/x", "/rest//x"} {
		if _, err := client.Request(context.Background(), "GET", bad, nil, false, false); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
	if _, err := client.Call(context.Background(), "no_such_service", nil); err == nil {
		t.Fatal("unknown service must fail")
	}
}

func TestEveryServiceIsReachableByName(t *testing.T) {
	if len(Services) < 200 {
		t.Fatalf("services %d", len(Services))
	}
	for _, name := range []string{"web_scrape", "web_research", "web_llmstxt", "firecrawl_llmstxt", "jina_reader_post", "jina_deep_search"} {
		if _, ok := Services[name]; !ok {
			t.Fatalf("missing %s", name)
		}
	}
}

func TestFlatten(t *testing.T) {
	for _, bad := range []map[string]any{{"__proto__": 1}, {"a": map[string]any{"constructor": 1}}, {"a[b]": 1}} {
		if _, err := flatten(bad, ""); err == nil {
			t.Fatalf("expected error for %v", bad)
		}
	}
	empty, err := flatten(map[string]any{"a": nil, "b": map[string]any{}, "c": []any{}}, "")
	if err != nil || len(empty) != 0 {
		t.Fatalf("%v %v", empty, err)
	}
	files, err := flatten(map[string]any{"file": []byte("abc"), "named": File{Name: "x.txt", Content: []byte("hi"), ContentType: "text/plain"}}, "")
	if err != nil || len(files) != 2 || files[0].file == nil || files[1].file == nil {
		t.Fatalf("%v %v", files, err)
	}
	body, contentType, err := encodeMultipart(files)
	if err != nil || !strings.Contains(string(body), `filename="x.txt"`) || !strings.Contains(contentType, "boundary=") {
		t.Fatalf("%v", err)
	}
	cells, err := flatten(map[string]any{"data_list": []any{[]any{1, "a", nil}}}, "/rest/json_to_excel")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, f := range cells {
		names[f.name] = true
	}
	if !names["__apick_type[data_list]"] || !names["__apick_type[data_list][0][0]"] {
		t.Fatalf("%v", names)
	}
}

// 공개 경계: 내부 주소·비밀·기관명이 코드에 없다.
func TestNoInternalText(t *testing.T) {
	ipv4 := regexp.MustCompile(`\b\d{1,3}(\.\d{1,3}){3}\b`)
	forbidden := regexp.MustCompile(`C:\\Users|/root/|BEGIN [A-Z ]*PRIVATE KEY|Bearer\s+[A-Za-z0-9_\-]{24,}`)
	var found []string
	for _, pattern := range []string{"*.go", "data/*.json", "*.md"} {
		matches, _ := filepath.Glob(pattern)
		for _, file := range matches {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for i, line := range strings.Split(string(raw), "\n") {
				bad := forbidden.MatchString(line)
				for _, ip := range ipv4.FindAllString(line, -1) {
					if ip != "127.0.0.1" {
						bad = true
					}
				}
				if bad {
					found = append(found, file+":"+strconv.Itoa(i+1))
				}
			}
		}
	}
	if len(found) > 0 {
		t.Fatalf("internal text found: %v", found)
	}
}
