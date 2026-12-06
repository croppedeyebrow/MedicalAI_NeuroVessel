// 파일: internal/platform/cache/onevent.go
// 목적: LISTEN 이 끊겼다 다시 붙을 때 놓친 알림 대신 캐시를 전부 비우게 한다.
// 기능:
//   - registerReconnect: New 가 캐시의 InvalidateAll 을 등록
//   - InvalidateAllCaches: 등록된 캐시를 모두 비운다
// 연관:
//   - internal/platform/cache/doc.go — 패키지 설명
//   - internal/platform/cache/cache.go — New 가 registerReconnect 를 부른다
//   - internal/platform/bus/listener.go — 재연결 직전에 InvalidateAllCaches
//   - internal/app/system_handlers.go — pacs:health 는 이벤트 무효화 없이 TTL 5초, 재연결 때만 비운다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package cache

import "sync"

var reconnects struct {
	mu sync.Mutex
	fn []func()
}

// registerReconnect 는 LISTEN 재연결 때 부를 함수를 추가한다. New 만 부른다.
func registerReconnect(fn func()) {
	reconnects.mu.Lock()
	defer reconnects.mu.Unlock()
	reconnects.fn = append(reconnects.fn, fn)
}

// InvalidateAllCaches 는 등록된 모든 캐시를 비운다.
// 호출: internal/platform/bus/listener.go 가 연결이 끊긴 뒤, 다시 LISTEN 하기 전.
func InvalidateAllCaches() {
	reconnects.mu.Lock()
	fn := append([]func(){}, reconnects.fn...)
	reconnects.mu.Unlock()
	for _, call := range fn {
		call()
	}
}
