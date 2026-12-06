// 파일: cmd/neurovessel/serve.go
// 목적: HTTP 서버를 띄운다. 상태 API 와 SSE 가 이 프로세스에서 돈다.
// 기능:
//   - runServe: 설정·DB·앱을 준비하고 인터럽트까지 수신
// 연관:
//   - cmd/neurovessel/doc.go — 패키지 설명
//   - cmd/neurovessel/main.go — serve 분기
//   - cmd/neurovessel/version.go — sw·git
//   - internal/config/config.go — NV_*
//   - internal/platform/db/db.go — Open
//   - internal/app/app.go — Serve
//   - Taskfile.yml — task dev
//   - web/vite.config.ts — 프록시 대상 :8090
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-001~003

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/app"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/config"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/clock"
	platformdb "github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/db"
)

// runServe 는 HTTP 서버를 띄우고, 인터럽트가 오면 0 을 돌려준다.
// 호출: Run. DB 주소와 비밀번호는 출력하지 않는다.
func runServe(stdout, stderr io.Writer) int {
	cfg, err := config.Load()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "설정을 읽을 수 없다")
		return 1
	}
	pool, err := platformdb.Open(context.Background(), cfg.DBURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "DB 에 연결할 수 없다")
		return 1
	}
	defer pool.Close()

	application, err := app.New(pool, clock.Real{}, app.Options{
		Addr:      cfg.Addr,
		PACSURL:   cfg.PACSURL,
		AINodeURL: cfg.AINodeURL,
		SW:        versionSW,
		Git:       versionGit,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "서버를 준비할 수 없다")
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	_, _ = fmt.Fprintf(stdout, "수신 %s\n", cfg.Addr)
	if err := application.Serve(ctx); err != nil {
		_, _ = fmt.Fprintln(stderr, "서버가 멈췄다")
		return 1
	}
	return 0
}
