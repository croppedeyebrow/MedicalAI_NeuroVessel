// 파일: internal/app/app.go
// 목적: DB·Orthanc·캐시·SSE·리스너를 한 앱으로 조립하고 HTTP 서버를 돌린다.
// 기능:
//   - Options, New: 주소·Orthanc·버전
//   - Serve: 허브 하트비트, LISTEN, HTTP
//   - Handler: 시험이 서버 없이 호출
// 연관:
//   - internal/app/doc.go — 패키지 설명
//   - internal/app/router.go — 경로
//   - internal/app/system_handlers.go — 상태 JSON
//   - internal/platform/bus/listener.go — Run
//   - internal/platform/sse/hub.go — 15초 system.heartbeat
//   - internal/platform/cache/cache.go — pacs:health TTL 5초
//   - internal/pacs/client.go — Orthanc /system
//   - cmd/neurovessel/serve.go — New·Serve
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-001~003

package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/pacs"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/bus"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/cache"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/clock"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/sse"
)

const (
	healthCacheName = "pacs:health"
	healthTTL       = 5 * time.Second
	sseHeartbeat    = 15 * time.Second
	workerAliveFor  = 20 * time.Second
)

// Options 는 프로세스 밖에서 들어오는 설정이다.
type Options struct {
	Addr      string
	PACSURL   string
	AINodeURL string
	SW        string
	Git       string
}

// App 은 상태 화면이 읽는 HTTP 서버다.
type App struct {
	pool     *pgxpool.Pool
	clk      clock.Clock
	pacs     *pacs.Client
	ainode   *pacs.Client
	health   *cache.Cache[string, healthSnapshot]
	hub      *sse.Hub
	listener *bus.Listener
	addr     string
	sw       string
	git      string
	handler  http.Handler
}

type healthSnapshot struct {
	OK        bool
	LatencyMS int64
}

// New 는 Orthanc 클라이언트와 캐시·허브·리스너를 만든다. Serve 를 부르기 전에는 수신하지 않는다.
func New(pool *pgxpool.Pool, clk clock.Clock, opts Options) (*App, error) {
	pacsClient, err := pacs.New(opts.PACSURL)
	if err != nil {
		return nil, err
	}
	ainode, err := pacs.New(opts.AINodeURL)
	if err != nil {
		return nil, err
	}
	sw := opts.SW
	if sw == "" {
		sw = "0.0.0-dev"
	}
	git := opts.Git
	if git == "" {
		git = "dev"
	}
	a := &App{
		pool:   pool,
		clk:    clk,
		pacs:   pacsClient,
		ainode: ainode,
		health: cache.New[string, healthSnapshot](healthCacheName, healthTTL, clk),
		hub:    sse.NewHub(clk, sseHeartbeat),
		addr:   opts.Addr,
		sw:     sw,
		git:    git,
	}
	a.listener = bus.NewListener(pool, a.hub)
	a.handler = a.routes()
	return a, nil
}

// Handler 는 HTTP 핸들러를 돌려준다. 시험이 서버를 띄우지 않고 호출한다.
func (a *App) Handler() http.Handler { return a.handler }

// Serve 는 하트비트·LISTEN·HTTP 를 ctx 가 끝날 때까지 돌린다.
// 호출: cmd/neurovessel/serve.go. 포트가 이미 쓰이면 오류를 돌려준다.
func (a *App) Serve(ctx context.Context) error {
	go a.hub.Run(ctx)
	go a.listener.Run(ctx)

	srv := &http.Server{
		Addr:              a.addr,
		Handler:           a.handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case <-ctx.Done():
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
		return nil
	case err := <-errCh:
		return err
	}
}
