// 파일: internal/platform/httpx/middleware.go
// 목적: 요청 ID 를 붙이고, 경로·상태만 로그에 남겨 식별 정보가 나가지 않게 한다.
// 기능:
//   - Middleware: X-Request-ID, 패닉 복구, 접근 로그
// 연관:
//   - internal/platform/httpx/doc.go — 패키지 설명
//   - internal/platform/httpx/problem.go — 패닉 응답
//   - internal/app/router.go — 라우터를 이 미들웨어로 감싼다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package httpx

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/apperr"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Flush 는 SSE 가 이벤트를 바로 보내도록 안쪽 ResponseWriter 에 전달한다.
func (s *statusRecorder) Flush() {
	if flusher, ok := s.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Unwrap 은 http.ResponseController 가 원래 writer 를 찾게 한다.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// Middleware 는 요청 ID 를 응답에 넣고, 패닉을 500 으로 바꾸며, 메서드·경로·상태만 로그한다.
// 호출: internal/app/router.go. 질의 문자열과 본문은 로그에 넣지 않는다.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("요청 처리 중 패닉", "request_id", id, "path", r.URL.Path)
				WriteProblem(rec, apperr.New(http.StatusInternalServerError, "INTERNAL", "요청을 처리하지 못했다"))
			}
			slog.Info("http",
				"request_id", id,
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"ms", time.Since(start).Milliseconds(),
			)
		}()
		next.ServeHTTP(rec, r)
	})
}
