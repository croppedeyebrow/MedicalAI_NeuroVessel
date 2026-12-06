// 파일: internal/platform/bus/listener.go
// 목적: 풀이 아닌 전용 연결로 NOTIFY 를 받아 outbox 본문을 읽고 SSE 로 보낸다.
// 기능:
//   - Listener, Run: LISTEN nv_events, 끊기면 1·2·4초 뒤 재시도, 재연결 전 캐시 무효화
//   - Ready: 첫 LISTEN 성공을 시험이 기다린다
// 연관:
//   - internal/platform/bus/doc.go — 패키지 설명
//   - internal/platform/bus/publish.go — 같은 채널로 NOTIFY
//   - internal/platform/bus/publish_test.go — 커밋된 이벤트만 SSE 로 나감
//   - db/queries/platform.sql — GetOutboxPayload
//   - internal/platform/sse/hub.go — Broadcast
//   - internal/platform/cache/onevent.go — InvalidateAllCaches
//   - internal/app/app.go — 서버 시작 때 Run
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-001

package bus

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/cache"
	dbgen "github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/db/gen"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/sse"
)

// Listener 는 LISTEN 전용 연결과 조회용 풀을 나눠 든다.
type Listener struct {
	pool      *pgxpool.Pool
	url       string
	hub       *sse.Hub
	ready     chan struct{}
	readyOnce sync.Once
}

// NewListener 는 풀의 주소로 전용 연결을 열 리스너를 만든다. Run 을 불러야 수신이 시작된다.
func NewListener(pool *pgxpool.Pool, hub *sse.Hub) *Listener {
	l := &Listener{
		pool:  pool,
		url:   pool.Config().ConnString(),
		hub:   hub,
		ready: make(chan struct{}),
	}
	return l
}

// Ready 는 첫 LISTEN 이 성공하면 닫힌다.
// 호출: 시험. 운영 코드는 Run 만 고루틴으로 띄운다.
func (l *Listener) Ready() <-chan struct{} { return l.ready }

// Run 은 ctx 가 끝날 때까지 LISTEN 한다.
// 연결이 끊기면 캐시를 비우고 1초, 2초, 4초 간격으로 다시 붙는다.
func (l *Listener) Run(ctx context.Context) {
	delay := time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		listened, err := l.serve(ctx)
		if ctx.Err() != nil {
			return
		}
		if listened {
			cache.InvalidateAllCaches()
		}
		if err != nil {
			slog.Warn("이벤트 수신 연결이 끊겼다")
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if delay < 4*time.Second {
			delay *= 2
		}
	}
}

// serve 는 전용 연결에서 NOTIFY 를 하나씩 처리한다.
// 반환 listened 는 LISTEN 에 성공한 뒤 끊긴 경우 true 다.
func (l *Listener) serve(ctx context.Context) (bool, error) {
	conn, err := pgx.Connect(ctx, l.url)
	if err != nil {
		return false, err
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	if _, err := conn.Exec(ctx, "LISTEN nv_events"); err != nil {
		return false, err
	}
	l.markReady()

	for {
		note, err := conn.WaitForNotification(ctx)
		if err != nil {
			return true, err
		}
		l.dispatch(ctx, note.Payload)
	}
}

func (l *Listener) markReady() {
	l.readyOnce.Do(func() { close(l.ready) })
}

type notifyBody struct {
	Type     string `json:"type"`
	OutboxID int64  `json:"outbox_id"`
}

func (l *Listener) dispatch(ctx context.Context, payload string) {
	var body notifyBody
	if err := json.Unmarshal([]byte(payload), &body); err != nil || body.OutboxID == 0 {
		return
	}
	qctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	row, err := dbgen.New(l.pool).GetOutboxPayload(qctx, body.OutboxID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("outbox 본문을 읽지 못했다", "event_type", body.Type)
		}
		return
	}
	var data any
	if err := json.Unmarshal(row.Payload, &data); err != nil {
		return
	}
	l.hub.Broadcast(sse.Event{Type: row.EventType, Data: data})
}
