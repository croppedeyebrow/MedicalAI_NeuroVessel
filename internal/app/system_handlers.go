// 파일: internal/app/system_handlers.go
// 목적: DB·PACS·AI 노드·worker·캐시 통계를 한 JSON 으로 준다. worker 생존은 캐시가 아니라 seen_at 으로 계산한다.
// 기능:
//   - handleStatus: GET /api/v1/system/status
// 연관:
//   - internal/app/doc.go — 패키지 설명
//   - internal/app/router.go — 경로 등록
//   - internal/app/system_handlers_test.go — 21초면 생존 아님, 헬스 TTL 5초
//   - internal/app/system_stack_test.go — ainode 를 멈추면 10초 안에 ok false
//   - db/queries/platform.sql — ListHeartbeats
//   - internal/pacs/client.go — Orthanc. 이 핸들러는 트랜잭션을 열지 않는다.
//   - internal/platform/cache/cache.go — pacs:health
//   - internal/platform/clock/clock.go — server_time, 생존 20초
//   - web/src/components/StatusBar.tsx — 이 JSON 을 표시
//   - web/src/lib/queryKeys.ts — ['system','status']
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-002 / TST-SYS-003

package app

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/pacs"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/cache"
	dbgen "github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/db/gen"
)

type statusResponse struct {
	ServerTime string                   `json:"server_time"`
	Version    versionJSON              `json:"version"`
	DB         okJSON                   `json:"db"`
	PACS       healthJSON               `json:"pacs"`
	AINode     healthJSON               `json:"ainode"`
	Workers    []workerJSON             `json:"workers"`
	Cache      map[string]cacheStatJSON `json:"cache"`
}

type versionJSON struct {
	SW  string `json:"sw"`
	Git string `json:"git"`
}

type okJSON struct {
	OK bool `json:"ok"`
}

type healthJSON struct {
	OK        bool  `json:"ok"`
	LatencyMS int64 `json:"latency_ms"`
}

type workerJSON struct {
	WorkerID string `json:"worker_id"`
	Alive    bool   `json:"alive"`
	SeenSec  int64  `json:"seen_sec"`
}

type cacheStatJSON struct {
	Hits   int64 `json:"hits"`
	Misses int64 `json:"misses"`
}

// handleStatus 는 시스템 상태를 200 으로 돌려준다. 노드가 죽어도 500 이 아니다.
// 호출: router. Orthanc 호출은 트랜잭션 밖에서, 캐시 TTL 5초 안으로만 한다.
func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) {
	now := a.clk.Now()
	dbOK, rows := a.readHeartbeats(r.Context())
	pacsHealth, aiHealth := a.readNodes(r.Context())

	workers := make([]workerJSON, 0, len(rows))
	for _, row := range rows {
		if !row.SeenAt.Valid {
			workers = append(workers, workerJSON{WorkerID: row.WorkerID, Alive: false, SeenSec: 0})
			continue
		}
		age := now.Sub(row.SeenAt.Time)
		sec := int64(age.Seconds())
		if sec < 0 {
			sec = 0
		}
		workers = append(workers, workerJSON{
			WorkerID: row.WorkerID,
			Alive:    age <= workerAliveFor,
			SeenSec:  sec,
		})
	}

	cacheJSON := map[string]cacheStatJSON{}
	for _, stat := range cache.Stats() {
		cacheJSON[stat.Name] = cacheStatJSON{Hits: stat.Hits, Misses: stat.Misses}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(statusResponse{
		ServerTime: now.UTC().Format(time.RFC3339),
		Version:    versionJSON{SW: a.sw, Git: a.git},
		DB:         okJSON{OK: dbOK},
		PACS:       healthJSON(pacsHealth),
		AINode:     healthJSON(aiHealth),
		Workers:    workers,
		Cache:      cacheJSON,
	})
}

func (a *App) readHeartbeats(ctx context.Context) (bool, []dbgen.WorkerHeartbeat) {
	dbCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := a.pool.Ping(dbCtx); err != nil {
		return false, nil
	}
	rows, err := dbgen.New(a.pool).ListHeartbeats(dbCtx)
	if err != nil {
		return false, nil
	}
	return true, rows
}

func (a *App) readNodes(ctx context.Context) (healthSnapshot, healthSnapshot) {
	type result struct {
		node string
		snap healthSnapshot
	}
	out := make(chan result, 2)
	load := func(node string, client *pacs.Client) {
		snap, err := a.health.GetOrLoad(ctx, node, func(ctx context.Context) (healthSnapshot, error) {
			return a.measure(ctx, client), nil
		})
		if err != nil {
			snap = healthSnapshot{}
		}
		out <- result{node: node, snap: snap}
	}
	go load("pacs", a.pacs)
	go load("ainode", a.ainode)
	var pacsSnap, aiSnap healthSnapshot
	for range 2 {
		got := <-out
		switch got.node {
		case "pacs":
			pacsSnap = got.snap
		case "ainode":
			aiSnap = got.snap
		}
	}
	return pacsSnap, aiSnap
}

func (a *App) measure(ctx context.Context, client *pacs.Client) healthSnapshot {
	start := a.clk.Now()
	ok, err := client.Health(ctx)
	ms := a.clk.Now().Sub(start).Milliseconds()
	if ms < 0 {
		ms = 0
	}
	if err != nil {
		ok = false
	}
	return healthSnapshot{OK: ok, LatencyMS: ms}
}
