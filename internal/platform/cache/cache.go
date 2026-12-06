// 파일: internal/platform/cache/cache.go
// 목적: 조회가 같은 질문을 반복하지 않도록 TTL 과 동시 로드 합치기를 제공한다.
// 기능:
//   - Cache, New: 이름·TTL·시계
//   - GetOrLoad: 있으면 주고, 없으면 한 번만 로드 (singleflight)
//   - Invalidate, InvalidateAll
//   - Stats: 상태 API 용 적중·미스
// 연관:
//   - internal/platform/cache/doc.go — 패키지 설명
//   - internal/platform/cache/onevent.go — LISTEN 재연결 때 InvalidateAll
//   - internal/platform/cache/cache_test.go — singleflight 100회·TTL
//   - internal/platform/clock/clock.go — TTL 판정
//   - internal/app/system_handlers.go — 캐시 이름 pacs:health, TTL 5초
//   - internal/platform/bus/listener.go — 재연결 시 InvalidateAllCaches
//   - docs/ai-tasks/01-아키텍처.md — 캐시 키·만료
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: TST-SYS-002

package cache

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/clock"
)

// entry 는 캐시에 담긴 값 하나다. expiresAt 이 제로면 만료되지 않는다.
type entry[V any] struct {
	value     V
	expiresAt time.Time
}

// Cache 는 이름이 붙은 메모리 캐시다.
type Cache[K comparable, V any] struct {
	name  string
	ttl   time.Duration
	clk   clock.Clock
	group singleflight.Group

	mu    sync.RWMutex
	items map[K]entry[V]

	hits   atomic.Int64
	misses atomic.Int64
}

// Stat 은 캐시 하나의 적중·미스·크기다. 상태 API 는 적중·미스만 JSON 으로 낸다.
type Stat struct {
	Name   string
	Hits   int64
	Misses int64
	Size   int
}

type statSource interface {
	stat() Stat
}

var registry struct {
	mu      sync.RWMutex
	sources map[string]statSource
}

// New 는 캐시를 만들고 통계 등록소와 재연결 무효화 목록에 넣는다.
// 호출: 프로세스당 이름 하나. ttl 0 은 만료 없음. name 은 상태 API 의 cache 키다.
func New[K comparable, V any](name string, ttl time.Duration, clk clock.Clock) *Cache[K, V] {
	c := &Cache[K, V]{
		name:  name,
		ttl:   ttl,
		clk:   clk,
		items: make(map[K]entry[V]),
	}
	register(c)
	registerReconnect(c.InvalidateAll)
	return c
}

// GetOrLoad 는 유효한 값이 있으면 주고, 없으면 load 를 한 번만 불러 채운다.
// 호출: 조회 경로. 판정(라우팅·전이·재연결·모델 활성·검토 저장)에서는 부르지 않는다.
// load 가 오류를 돌려주면 캐시하지 않는다.
func (c *Cache[K, V]) GetOrLoad(ctx context.Context, key K, load func(context.Context) (V, error)) (V, error) {
	if value, ok := c.lookup(key); ok {
		c.hits.Add(1)
		return value, nil
	}
	c.misses.Add(1)

	loaded, err, _ := c.group.Do(fmt.Sprint(key), func() (any, error) {
		if value, ok := c.lookup(key); ok {
			return value, nil
		}
		value, loadErr := load(ctx)
		if loadErr != nil {
			return nil, loadErr
		}
		c.store(key, value)
		return value, nil
	})
	if err != nil {
		var zero V
		return zero, err
	}
	value, ok := loaded.(V)
	if !ok {
		var zero V
		return zero, fmt.Errorf("캐시 %s: 로드한 값의 타입이 맞지 않는다", c.name)
	}
	return value, nil
}

// Invalidate 는 키 하나를 버린다.
func (c *Cache[K, V]) Invalidate(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

// InvalidateAll 은 캐시를 전부 버린다.
// 호출: registerReconnect 에 올라간 함수, LISTEN 이 끊겼다가 다시 붙기 전.
func (c *Cache[K, V]) InvalidateAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[K]entry[V])
}

func (c *Cache[K, V]) lookup(key K) (V, bool) {
	c.mu.RLock()
	found, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		var zero V
		return zero, false
	}
	if !found.expiresAt.IsZero() && !c.clk.Now().Before(found.expiresAt) {
		var zero V
		return zero, false
	}
	return found.value, true
}

func (c *Cache[K, V]) store(key K, value V) {
	var expiresAt time.Time
	if c.ttl > 0 {
		expiresAt = c.clk.Now().Add(c.ttl)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = entry[V]{value: value, expiresAt: expiresAt}
}

func (c *Cache[K, V]) stat() Stat {
	c.mu.RLock()
	size := len(c.items)
	c.mu.RUnlock()
	return Stat{Name: c.name, Hits: c.hits.Load(), Misses: c.misses.Load(), Size: size}
}

func register(source statSource) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if registry.sources == nil {
		registry.sources = make(map[string]statSource)
	}
	registry.sources[source.stat().Name] = source
}

// Stats 는 등록된 캐시의 통계를 이름 순으로 돌려준다.
// 호출: 상태 API. 없으면 길이 0 인 슬라이스다.
func Stats() []Stat {
	registry.mu.RLock()
	sources := make([]statSource, 0, len(registry.sources))
	for _, source := range registry.sources {
		sources = append(sources, source)
	}
	registry.mu.RUnlock()

	stats := make([]Stat, 0, len(sources))
	for _, source := range sources {
		stats = append(stats, source.stat())
	}
	slices.SortFunc(stats, func(a, b Stat) int { return cmp.Compare(a.Name, b.Name) })
	return stats
}
