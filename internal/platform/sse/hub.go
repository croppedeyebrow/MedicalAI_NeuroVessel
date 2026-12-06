// 파일: internal/platform/sse/hub.go
// 목적: 접속한 브라우저에 상태 변경과 15초 하트비트를 보낸다. 하트비트는 DB 를 쓰지 않는다.
// 기능:
//   - Hub, Run, Broadcast, Clients, ServeHTTP
//   - system.heartbeat 본문 server_time
// 연관:
//   - internal/platform/sse/doc.go — 패키지 설명
//   - internal/platform/clock/clock.go — server_time
//   - internal/platform/bus/listener.go — NOTIFY 본문을 Broadcast
//   - internal/app/router.go — GET /api/v1/events
//   - web/src/lib/sse.ts — EventSource 로 읽는다
//   - web/src/lib/eventInvalidation.ts — system.heartbeat·worker.changed
//   - docs/ai-tasks/01-아키텍처.md — system.heartbeat 는 허브 타이머
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: TST-SYS-001

package sse

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/clock"
)

// clientBuffer 는 클라이언트가 밀릴 수 있는 이벤트 수다. 넘치면 그 연결만 끊는다.
const clientBuffer = 32

// HeartbeatType 은 DB 를 거치지 않는 서버 하트비트 이벤트 이름이다.
const HeartbeatType = "system.heartbeat"

// Event 는 브라우저로 보내는 알림 하나다. ID 는 허브가 채운다.
type Event struct {
	ID   int64
	Type string
	Data any
}

type client struct {
	events chan Event
}

// Hub 는 접속 목록을 들고 이벤트를 전달한다.
type Hub struct {
	clk       clock.Clock
	heartbeat time.Duration

	mu      sync.Mutex
	clients map[*client]struct{}
	nextID  int64
}

// NewHub 는 허브를 만든다. heartbeat 는 운영에서 15초다.
// 호출: internal/app. 하트비트를 보내려면 Run 을 고루틴으로 띄운다.
func NewHub(clk clock.Clock, heartbeat time.Duration) *Hub {
	return &Hub{
		clk:       clk,
		heartbeat: heartbeat,
		clients:   make(map[*client]struct{}),
	}
}

// Run 은 하트비트 타이머를 돌린다. ctx 가 끝나면 돌아온다. DB 를 건드리지 않는다.
func (h *Hub) Run(ctx context.Context) {
	ticker := time.NewTicker(h.heartbeat)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.Broadcast(Event{
				Type: HeartbeatType,
				Data: map[string]any{"server_time": h.clk.Now().UTC().Format(time.RFC3339)},
			})
		}
	}
}

// Broadcast 는 ID 를 붙여 모든 클라이언트에게 보낸다. 버퍼가 찬 클라이언트는 끊는다.
// 호출: Run, internal/platform/bus/listener.go.
func (h *Hub) Broadcast(event Event) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.nextID++
	event.ID = h.nextID
	for c := range h.clients {
		select {
		case c.events <- event:
		default:
			delete(h.clients, c)
			close(c.events)
		}
	}
}

// Clients 는 현재 연결 수를 돌려준다.
func (h *Hub) Clients() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

func (h *Hub) register() *client {
	c := &client{events: make(chan Event, clientBuffer)}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = struct{}{}
	return c
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.events)
	}
}

// ServeHTTP 는 GET /api/v1/events 스트림을 쓴다.
// 호출: internal/app/router.go. 첫 주석 줄을 바로 flush 해서 클라이언트가 연결을 알게 한다.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "스트림을 열 수 없다", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	if _, err := fmt.Fprint(w, ": ok\n\n"); err != nil {
		return
	}
	flusher.Flush()

	c := h.register()
	defer h.unregister(c)
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, open := <-c.events:
			if !open {
				return
			}
			if err := writeEvent(w, ev); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func writeEvent(w http.ResponseWriter, ev Event) error {
	raw, err := json.Marshal(ev.Data)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.ID, ev.Type, raw); err != nil {
		return err
	}
	return nil
}
