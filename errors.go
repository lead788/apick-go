package apick

// 오류 코드 / Error codes.
const (
	CodeAuthError    = "APICK_AUTH_ERROR"
	CodeAPIError     = "APICK_API_ERROR"
	CodeTimeout      = "APICK_TIMEOUT"
	CodeNetworkError = "APICK_NETWORK_ERROR"
	CodeInvalidResp  = "APICK_INVALID_RESPONSE"
	CodePDFPreparing = "APICK_PDF_PREPARING"
)

// Error 는 에이픽 호출 실패다. / Error is a failed APICK call.
type Error struct {
	// Message 는 사람이 읽는 오류 문구다(키는 가려져 있다).
	Message string
	// Status 는 HTTP 상태 코드다(네트워크 오류는 0).
	Status int
	// Code 는 Code* 상수 중 하나다.
	Code string
	// ServiceCode 는 서비스가 돌려준 오류 코드다(없으면 빈 문자열).
	ServiceCode string
	// RetryAfter 는 다시 시도할 때까지의 초다(없으면 0).
	RetryAfter float64
	// JobID 는 접수된 작업 번호다(없으면 빈 문자열).
	JobID string
}

func (e *Error) Error() string { return e.Message }
