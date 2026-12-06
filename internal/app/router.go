// 파일: internal/app/router.go
// 목적: 상태 API 와 SSE 경로를 미들웨어 안에 둔다.
// 기능:
//   - routes: GET /api/v1/system/status, GET /api/v1/events
// 연관:
//   - internal/app/doc.go — 패키지 설명
//   - internal/app/app.go — New 가 routes 를 부른다
//   - internal/app/system_handlers.go — handleStatus
//   - internal/platform/sse/hub.go — ServeHTTP
//   - internal/platform/httpx/middleware.go — 요청 ID·로그
//   - web/vite.config.ts — /api 를 :8090 으로 프록시
//   - web/src/lib/api.ts — /api/v1/system/status
//   - web/src/lib/sse.ts — /api/v1/events
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-001~003

package app

import (
	"net/http"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/httpx"
)

// routes 는 이 작업의 HTTP 경로를 만든다.
// 호출: New. 로그인은 W01-03 에서 붙인다.
func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/system/status", a.handleStatus)
	mux.Handle("GET /api/v1/events", a.hub)
	return httpx.Middleware(mux)
}
