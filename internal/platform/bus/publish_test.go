// 파일: internal/platform/bus/publish_test.go
// 목적: 롤백된 Publish 는 NOTIFY 도 SSE 도 없고, 커밋된 Publish 만 SSE 로 나감을 증명한다.
// 기능:
//   - TestPublish_RollbackDoesNotEmitSSE
//   - TestMain: 시험 컨테이너 정리
// 연관:
//   - internal/platform/bus/publish.go — Publish
//   - internal/platform/bus/listener.go — LISTEN 후 SSE
//   - internal/platform/db/tx.go — InTx 롤백
//   - internal/platform/sse/hub.go — Broadcast
//   - db/migrations/0001_platform.up.sql — nv_publish
//   - internal/platform/testkit/db.go — NewDB
//   - worker/tests/test_heartbeat.py — Python 쪽 같은 증명
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-001

package bus_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/bus"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/clock"
	platformdb "github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/db"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/sse"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/testkit"
)

func TestMain(m *testing.M) {
	code := m.Run()
	testkit.Shutdown()
	os.Exit(code)
}

func TestPublish_RollbackDoesNotEmitSSE(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()
	hub := sse.NewHub(clock.Real{}, time.Hour)
	listener := bus.NewListener(pool, hub)
	listenCtx, stopListen := context.WithCancel(ctx)
	defer stopListen()
	go listener.Run(listenCtx)

	select {
	case <-listener.Ready():
	case <-time.After(10 * time.Second):
		t.Fatal("LISTEN 이 준비되지 않았다")
	}

	streamCtx, stopStream := context.WithCancel(ctx)
	defer stopStream()
	server := httptest.NewServer(hub)
	t.Cleanup(server.Close)
	req, err := http.NewRequestWithContext(streamCtx, http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })

	lines := make(chan string, 16)
	go func() {
		reader := bufio.NewReader(resp.Body)
		for {
			line, readErr := reader.ReadString('\n')
			if readErr != nil {
				return
			}
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "event:") || strings.HasPrefix(line, "data:") {
				lines <- line
			}
		}
	}()

	err = platformdb.InTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		payload, marshalErr := json.Marshal(map[string]any{"worker_id": "w-rollback", "alive": true})
		if marshalErr != nil {
			return marshalErr
		}
		if _, publishErr := bus.Publish(ctx, tx, bus.EventWorkerChanged, "w-rollback", payload); publishErr != nil {
			return publishErr
		}
		return errors.New("rollback")
	})
	if err == nil {
		t.Fatal("롤백이 오류로 돌아오지 않았다")
	}

	select {
	case line := <-lines:
		t.Fatalf("롤백된 Publish 가 SSE 로 나갔다: %s", line)
	case <-time.After(400 * time.Millisecond):
	}

	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM event_outbox").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("롤백 뒤 outbox 행 = %d", n)
	}

	err = platformdb.InTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		payload, marshalErr := json.Marshal(map[string]any{"worker_id": "w-commit", "alive": true})
		if marshalErr != nil {
			return marshalErr
		}
		_, publishErr := bus.Publish(ctx, tx, bus.EventWorkerChanged, "w-commit", payload)
		return publishErr
	})
	if err != nil {
		t.Fatal(err)
	}

	deadline := time.After(5 * time.Second)
	sawEvent := false
	for !sawEvent {
		select {
		case line := <-lines:
			if strings.Contains(line, bus.EventWorkerChanged) {
				sawEvent = true
			}
		case <-deadline:
			t.Fatal("커밋된 Publish 가 SSE 로 오지 않았다")
		}
	}
}
