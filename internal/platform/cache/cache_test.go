// 파일: internal/platform/cache/cache_test.go
// 목적: 같은 키를 동시에 물으면 로드가 한 번이고, TTL 이 지나면 다시 로드함을 증명한다.
// 기능:
//   - TestSingleflight_HundredMissesOneLoad
//   - TestTTL_ExpiresAtBoundary
//   - TestInvalidateAllCaches_DropsValues
// 연관:
//   - internal/platform/cache/cache.go — GetOrLoad·New
//   - internal/platform/cache/onevent.go — InvalidateAllCaches
//   - internal/platform/clock/clock.go — Fake
//   - internal/app/system_handlers.go — pacs:health TTL 5초는 이 동작을 쓴다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: TST-SYS-002

package cache_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/cache"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/clock"
)

func TestSingleflight_HundredMissesOneLoad(t *testing.T) {
	c := cache.New[string, int]("sf-load", time.Minute, clock.Real{})
	var calls atomic.Int32
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got, err := c.GetOrLoad(context.Background(), "k", func(context.Context) (int, error) {
				calls.Add(1)
				time.Sleep(30 * time.Millisecond)
				return 7, nil
			})
			if err != nil {
				t.Errorf("로드 오류: %v", err)
			}
			if got != 7 {
				t.Errorf("값 = %d", got)
			}
		}()
	}
	close(start)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("로드 횟수 = %d, 원함 1", calls.Load())
	}
}

func TestTTL_ExpiresAtBoundary(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC))
	c := cache.New[string, string]("ttl-boundary", 5*time.Second, clk)
	loads := 0
	load := func(context.Context) (string, error) {
		loads++
		return "v", nil
	}
	if _, err := c.GetOrLoad(context.Background(), "k", load); err != nil {
		t.Fatal(err)
	}
	clk.Advance(5*time.Second - time.Millisecond)
	if _, err := c.GetOrLoad(context.Background(), "k", load); err != nil {
		t.Fatal(err)
	}
	if loads != 1 {
		t.Fatalf("만료 직전 로드 횟수 = %d", loads)
	}
	clk.Advance(time.Millisecond)
	if _, err := c.GetOrLoad(context.Background(), "k", load); err != nil {
		t.Fatal(err)
	}
	if loads != 2 {
		t.Fatalf("만료 시각 로드 횟수 = %d", loads)
	}
}

func TestInvalidateAllCaches_DropsValues(t *testing.T) {
	c := cache.New[string, int]("drop-all", time.Minute, clock.Real{})
	loads := 0
	load := func(context.Context) (int, error) {
		loads++
		return 1, nil
	}
	if _, err := c.GetOrLoad(context.Background(), "k", load); err != nil {
		t.Fatal(err)
	}
	cache.InvalidateAllCaches()
	if _, err := c.GetOrLoad(context.Background(), "k", load); err != nil {
		t.Fatal(err)
	}
	if loads != 2 {
		t.Fatalf("무효화 뒤 로드 횟수 = %d", loads)
	}
}
