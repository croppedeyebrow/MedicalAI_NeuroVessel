// 파일: internal/platform/apperr/apperr.go
// 목적: 업무 규칙 위반을 HTTP 상태·사유 코드와 함께 담아 핸들러가 응답만 쓰게 한다.
// 기능:
//   - Reason, Error: 사유와 응답으로 바꿀 오류
//   - New, Validation, Unauthenticated, PermissionDenied, NotFound, VersionConflict, Unprocessable, LockTimeout
//   - As: 오류 사슬에서 *Error 를 꺼낸다
// 연관:
//   - internal/platform/apperr/doc.go — 패키지 설명
//   - internal/platform/httpx/problem.go — WriteProblem 이 이 타입을 problem+json 으로 쓴다
//   - internal/platform/db/db.go — 잠금 초과를 LockTimeout 으로 매핑
//   - web/src/lib/api.ts — 브라우저가 status·code·reasons 를 읽는다
//   - (예정 W01-03) internal/platform/auth — 로그인·권한
//   - docs/ai-tasks/00-공통규칙.md — 사유 코드
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// 기반 코드에서 쓰는 사유 코드. 표에 없는 코드는 그 기능을 만드는 작업에서 추가한다.
const (
	// CodeValidationFailed 는 요청 형식이 잘못됐을 때 쓴다 (400).
	CodeValidationFailed = "VALIDATION_FAILED"
	// CodeNotFound 는 대상이 없을 때 쓴다 (404).
	CodeNotFound = "NOT_FOUND"
	// CodeVersionConflict 는 예상 버전이 현재와 다를 때 쓴다 (409).
	CodeVersionConflict = "VERSION_CONFLICT"
	// CodeLockTimeout 은 잠금 대기 3초를 넘겼을 때 쓴다 (503).
	CodeLockTimeout = "LOCK_TIMEOUT"
	// CodeUnauthenticated 는 로그인이 필요할 때 쓴다 (401).
	CodeUnauthenticated = "UNAUTHENTICATED"
	// CodePermissionDenied 는 역할이 모자랄 때 쓴다 (403).
	CodePermissionDenied = "PERMISSION_DENIED"
)

// Reason 은 거절 사유 하나다. 업무 위반은 사유를 배열로 모두 돌려준다.
type Reason struct {
	Code        string `json:"code"`
	Message     string `json:"message"`
	ContactRole string `json:"contact_role,omitempty"`
}

// Error 는 HTTP 응답으로 바꿀 수 있는 업무 오류다.
type Error struct {
	Status  int
	Code    string
	Message string
	Reasons []Reason
	Detail  map[string]any
	cause   error
}

// Error 는 로그에 쓸 문자열을 돌려준다. 응답 본문에는 원인을 넣지 않는다.
func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s(%d): %s: %v", e.Code, e.Status, e.Message, e.cause)
	}
	return fmt.Sprintf("%s(%d): %s", e.Code, e.Status, e.Message)
}

// Unwrap 은 감싼 원인 오류를 돌려준다.
func (e *Error) Unwrap() error { return e.cause }

// New 는 상태·코드·메시지만 가진 오류를 만든다.
func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// Wrap 은 원인 오류를 붙인 사본을 돌려준다. 원인은 로그에만 남긴다.
func (e *Error) Wrap(cause error) *Error {
	copied := *e
	copied.cause = cause
	return &copied
}

// WithDetail 은 부가 정보를 붙인 사본을 돌려준다.
func (e *Error) WithDetail(key string, value any) *Error {
	copied := *e
	copied.Detail = make(map[string]any, len(e.Detail)+1)
	for k, v := range e.Detail {
		copied.Detail[k] = v
	}
	copied.Detail[key] = value
	return &copied
}

// Validation 은 요청 형식 오류(400)를 만든다.
func Validation(message string) *Error {
	return New(http.StatusBadRequest, CodeValidationFailed, message)
}

// Unauthenticated 는 인증 없음(401)을 만든다.
// 호출: 이후 로그인 미들웨어. 지금은 상태 API 가 이 오류를 쓰지 않는다.
func Unauthenticated() *Error {
	return New(http.StatusUnauthorized, CodeUnauthenticated, "로그인이 필요합니다")
}

// PermissionDenied 는 권한 부족(403)을 만든다.
func PermissionDenied(need []string) *Error {
	return New(http.StatusForbidden, CodePermissionDenied, "이 작업을 할 권한이 없습니다").
		WithDetail("need", need)
}

// NotFound 는 대상 없음(404)을 만든다.
func NotFound(entity string) *Error {
	return New(http.StatusNotFound, CodeNotFound, "대상을 찾을 수 없습니다").WithDetail("entity", entity)
}

// VersionConflict 는 버전 불일치(409)를 만든다.
func VersionConflict(current int32) *Error {
	return New(http.StatusConflict, CodeVersionConflict, "다른 사람이 먼저 바꿨습니다. 다시 읽어 주세요").
		WithDetail("current_version", current)
}

// Unprocessable 은 업무 조건 위반(422)을 사유 배열과 함께 만든다.
func Unprocessable(code, message string, reasons []Reason) *Error {
	e := New(http.StatusUnprocessableEntity, code, message)
	e.Reasons = reasons
	return e
}

// LockTimeout 은 잠금 대기 초과(503)를 만든다.
// 호출: internal/platform/db 의 오류 매핑.
func LockTimeout() *Error {
	return New(http.StatusServiceUnavailable, CodeLockTimeout,
		"다른 작업이 같은 대상을 쓰고 있습니다. 잠시 뒤 다시 시도해 주세요")
}

// As 는 오류 사슬에서 *Error 를 꺼낸다. 없으면 false 다.
func As(err error) (*Error, bool) {
	var target *Error
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}
