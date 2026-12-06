// 파일: internal/app/system_handlers_test.go
// 목적: worker 생존은 seen_at 20초로 계산되고, Orthanc 상태는 5초 캐시 뒤에 바뀜을 증명한다.
// 기능:
//   - TestStatus_WorkerAliveWindowAndHealthTTL
//   - TestMain: 시험 컨테이너 정리
// 연관:
//   - internal/app/system_handlers.go — handleStatus
//   - internal/app/app.go — health TTL 5초, 생존 20초
//   - internal/pacs/client.go — 가짜 Orthanc
//   - internal/platform/clock/clock.go — Fake
//   - internal/platform/testkit/db.go — NewDB
//   - web/src/components/StatusBar.test.tsx — 같은 상태를 화면 문구로 확인
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-002 / TST-SYS-003

package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/app"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/clock"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/testkit"
)

func TestMain(m *testing.M) {
	code := m.Run()
	testkit.Shutdown()
	os.Exit(code)
}

func TestStatus_WorkerAliveWindowAndHealthTTL(t *testing.T) {
	pool := testkit.NewDB(t)
	clk := clock.NewFake(time.Date(2026, 12, 6, 5, 0, 0, 0, time.UTC))
	ctx := context.Background()
	_, err := pool.Exec(ctx, `
		INSERT INTO worker_heartbeat (worker_id, version, seen_at) VALUES
		($1, '0.0.0-dev', $2),
		($3, '0.0.0-dev', $4)`,
		"host:old", clk.Now().Add(-21*time.Second),
		"host:new", clk.Now().Add(-3*time.Second),
	)
	if err != nil {
		t.Fatal(err)
	}

	var ainodeUp atomic.Bool
	ainodeUp.Store(true)
	pacsSrv := orthancServer(t, func() bool { return true })
	aiSrv := orthancServer(t, ainodeUp.Load)
	application := newApp(t, pool, clk, pacsSrv.URL, aiSrv.URL)

	body := getStatus(t, application)
	if !body.DB.OK {
		t.Fatal("db.ok 가 아니다")
	}
	if body.Version.SW != "0.0.0-dev" || body.Version.Git != "dev" {
		t.Fatalf("version = %+v", body.Version)
	}
	if !body.AINode.OK || !body.PACS.OK {
		t.Fatalf("초기 노드 상태 pacs=%v ainode=%v", body.PACS.OK, body.AINode.OK)
	}
	alive := map[string]bool{}
	for _, worker := range body.Workers {
		alive[worker.WorkerID] = worker.Alive
		if worker.WorkerID == "host:old" && worker.SeenSec != 21 {
			t.Fatalf("오래된 worker seen_sec = %d", worker.SeenSec)
		}
	}
	if alive["host:old"] {
		t.Fatal("21초 전 worker 가 생존으로 나왔다")
	}
	if !alive["host:new"] {
		t.Fatal("3초 전 worker 가 생존이 아니다")
	}
	stat, ok := body.Cache["pacs:health"]
	if !ok || stat.Misses < 1 {
		t.Fatalf("pacs:health 통계 = %+v 있음=%v", stat, ok)
	}

	ainodeUp.Store(false)
	cached := getStatus(t, application)
	if !cached.AINode.OK {
		t.Fatal("TTL 안의 장애가 바로 반영됐다")
	}

	clk.Advance(5 * time.Second)
	flipped := getStatus(t, application)
	if flipped.AINode.OK {
		t.Fatal("TTL 이후에도 AI 노드가 정상이다")
	}
	if !flipped.PACS.OK {
		t.Fatal("PACS 까지 장애로 바뀌었다")
	}
}

type statusBody struct {
	Version struct {
		SW  string `json:"sw"`
		Git string `json:"git"`
	} `json:"version"`
	DB struct {
		OK bool `json:"ok"`
	} `json:"db"`
	PACS struct {
		OK bool `json:"ok"`
	} `json:"pacs"`
	AINode struct {
		OK bool `json:"ok"`
	} `json:"ainode"`
	Workers []struct {
		WorkerID string `json:"worker_id"`
		Alive    bool   `json:"alive"`
		SeenSec  int64  `json:"seen_sec"`
	} `json:"workers"`
	Cache map[string]struct {
		Hits   int64 `json:"hits"`
		Misses int64 `json:"misses"`
	} `json:"cache"`
}

func orthancServer(t *testing.T, up func() bool) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "nv" || pass != "nv" {
			http.Error(w, "auth", http.StatusUnauthorized)
			return
		}
		if !up() {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newApp(t *testing.T, pool *pgxpool.Pool, clk *clock.Fake, pacsURL, aiURL string) *app.App {
	t.Helper()
	withAuth := func(raw string) string {
		parsed, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		parsed.User = url.UserPassword("nv", "nv")
		return parsed.String()
	}
	application, err := app.New(pool, clk, app.Options{
		Addr:      ":0",
		PACSURL:   withAuth(pacsURL),
		AINodeURL: withAuth(aiURL),
		SW:        "0.0.0-dev",
		Git:       "dev",
	})
	if err != nil {
		t.Fatal(err)
	}
	return application
}

func getStatus(t *testing.T, application *app.App) statusBody {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/system/status", nil)
	application.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("상태 코드 %d 본문 %s", rec.Code, rec.Body.String())
	}
	var body statusBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body
}
