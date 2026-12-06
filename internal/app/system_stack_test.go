// 파일: internal/app/system_stack_test.go
// 목적: 떠 있는 AI 노드를 멈추면 10초 안에 상태 API 가 장애로 바뀌고, 다시 켜면 복구됨을 증명한다.
// 기능:
//   - TestAinodeDown_StatusWithin10s: NV_STACK_TEST=1 에서만 컨테이너를 멈춘다
// 연관:
//   - internal/app/system_handlers.go — ainode.ok
//   - internal/app/app.go — 헬스 캐시 TTL 5초
//   - internal/pacs/client.go — 타임아웃 3초
//   - deploy/compose.dev.yml — neurovessel-dev-ainode-1
//   - web/src/components/StatusBar.test.tsx — 화면 문구 AI 노드 장애
//   - Taskfile.yml — test-stack 이 NV_STACK_TEST 를 켠다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-002

package app_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/app"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/clock"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/testkit"
)

const ainodeContainer = "neurovessel-dev-ainode-1"

func TestAinodeDown_StatusWithin10s(t *testing.T) {
	if os.Getenv("NV_STACK_TEST") == "" {
		t.Skip("NV_STACK_TEST=1 일 때만 Orthanc ainode 를 멈춘다")
	}
	if err := exec.Command("docker", "inspect", ainodeContainer).Run(); err != nil {
		t.Fatal("ainode 컨테이너가 없다. task stack-up 이 필요하다")
	}
	t.Cleanup(func() {
		_ = exec.Command("docker", "start", ainodeContainer).Run()
	})

	pool := testkit.NewDB(t)
	application, err := app.New(pool, clock.Real{}, app.Options{
		Addr:      ":0",
		PACSURL:   "http://nv:nv@localhost:8042",
		AINodeURL: "http://nv:nv@localhost:8043",
		SW:        "0.0.0-dev",
		Git:       "dev",
	})
	if err != nil {
		t.Fatal(err)
	}

	if !waitAINode(t, application, true, 15*time.Second) {
		t.Fatal("시험 시작 때 AI 노드가 정상이 아니다")
	}
	if err := exec.Command("docker", "stop", ainodeContainer).Run(); err != nil {
		t.Fatal(err)
	}
	if !waitAINode(t, application, false, 10*time.Second) {
		t.Fatal("10초 안에 AI 노드 장애가 보이지 않았다")
	}
	if err := exec.Command("docker", "start", ainodeContainer).Run(); err != nil {
		t.Fatal(err)
	}
	if !waitAINode(t, application, true, 30*time.Second) {
		t.Fatal("AI 노드를 다시 켠 뒤 복구되지 않았다")
	}
}

func waitAINode(t *testing.T, application *app.App, want bool, limit time.Duration) bool {
	t.Helper()
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/system/status", nil)
		application.Handler().ServeHTTP(rec, req)
		var body struct {
			AINode struct {
				OK bool `json:"ok"`
			} `json:"ainode"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err == nil && body.AINode.OK == want {
			return true
		}
		time.Sleep(500 * time.Millisecond)
	}
	return false
}
