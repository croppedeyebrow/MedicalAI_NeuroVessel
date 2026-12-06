// 파일: internal/platform/httpx/problem.go
// 목적: 업무 오류를 RFC 9457 problem+json 으로 쓴다. 원인 오류 문자열은 본문에 넣지 않는다.
// 기능:
//   - WriteProblem: apperr 이면 그 상태·코드·사유, 아니면 500
// 연관:
//   - internal/platform/httpx/doc.go — 패키지 설명
//   - internal/platform/httpx/middleware.go — 패닉 때 WriteProblem
//   - internal/platform/apperr/apperr.go — 오류 타입
//   - web/src/lib/api.ts — status·code·reasons 를 ApiError 로 읽는다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/apperr"
)

type problemBody struct {
	Type    string          `json:"type"`
	Title   string          `json:"title"`
	Status  int             `json:"status"`
	Code    string          `json:"code"`
	Reasons []apperr.Reason `json:"reasons,omitempty"`
}

// WriteProblem 은 err 를 problem+json 으로 쓴다.
// 호출: 미들웨어와, 이후 작업의 핸들러. apperr 가 아니면 500 이고 내부 문장은 나가지 않는다.
func WriteProblem(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "INTERNAL"
	message := "요청을 처리하지 못했다"
	var reasons []apperr.Reason
	if appErr, ok := apperr.As(err); ok {
		status = appErr.Status
		code = appErr.Code
		message = appErr.Message
		reasons = appErr.Reasons
	}
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(problemBody{
		Type:    "about:blank",
		Title:   message,
		Status:  status,
		Code:    code,
		Reasons: reasons,
	})
}
