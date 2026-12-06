// 파일: internal/platform/clock/clock.go
// 목적: 시각 읽기를 한 인터페이스로 묶어 시험이 시간을 직접 옮기게 한다.
// 기능:
//   - Clock: Now 하나만 가진 인터페이스
//   - Real: 운영 시계
//   - Fake: 시험 시계 (Advance·Set)
// 연관:
//   - internal/platform/clock/doc.go — 패키지 설명
//   - internal/platform/cache/cache.go — TTL 판정
//   - internal/platform/sse/hub.go — system.heartbeat 의 server_time
//   - internal/app/system_handlers.go — 상태 API 의 server_time, worker 생존(20초)
//   - worker/nvworker/clock.py — Python 쪽 같은 규칙
//   - docs/ai-tasks/00-공통규칙.md — 시간은 Clock 으로만 읽는다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package clock

import (
	"sync"
	"time"
)

// Clock 은 현재 시각을 돌려준다.
// 서비스와 핸들러는 이것만 쓰고 time.Now 를 직접 부르지 않는다. 로그 시각은 예외다.
type Clock interface {
	Now() time.Time
}

// Real 은 운영에서 쓰는 실제 시계다.
type Real struct{}

// Now 는 UTC 현재 시각을 돌려준다.
func (Real) Now() time.Time { return time.Now().UTC() }

// Fake 는 시험에서 시간을 직접 옮기는 시계다.
type Fake struct {
	mu  sync.Mutex
	now time.Time
}

// NewFake 는 주어진 시각에 멈춘 시계를 만든다.
// 호출: 시험. Advance 나 Set 으로만 시간이 흐른다.
func NewFake(at time.Time) *Fake {
	return &Fake{now: at.UTC()}
}

// Now 는 지금 설정된 시각을 돌려준다.
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Advance 는 시계를 d 만큼 앞으로 옮긴다.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// Set 은 시계를 특정 시각으로 옮긴다.
func (f *Fake) Set(at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = at.UTC()
}
