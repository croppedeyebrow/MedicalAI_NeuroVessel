// 파일: cmd/neurovessel/migrate.go
// 목적: 마이그레이션을 적용·되돌리·조회한다. --db 는 시험 템플릿용이다.
// 기능:
//   - runMigrate: up, down, version, --db
// 연관:
//   - cmd/neurovessel/doc.go — 패키지 설명
//   - cmd/neurovessel/main.go — migrate 분기
//   - db/migrations.go — Up·Down·Version
//   - internal/config/config.go — --db 가 없을 때의 NV_DB_URL
//   - worker/tests/conftest.py — migrate up --db
//   - Taskfile.yml — task dev 가 up 을 먼저 실행
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: REQ-AUD-001(골격) / TST-SYS-001

package main

import (
	"fmt"
	"io"
	"strings"

	migrations "github.com/croppedeyebrow/MedicalAI_NeuroVessel/db"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/config"
)

// runMigrate 는 up·down·version 을 실행한다.
// 호출: Run. 연결 주소는 출력하지 않는다.
func runMigrate(args []string, stdout, stderr io.Writer) int {
	dbURL, rest := splitDBFlag(args)
	action := ""
	if len(rest) > 0 {
		action = rest[0]
	}
	if dbURL == "" {
		cfg, err := config.Load()
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "설정을 읽을 수 없다")
			return 1
		}
		dbURL = cfg.DBURL
	}

	switch action {
	case "up":
		if err := migrations.Up(dbURL); err != nil {
			_, _ = fmt.Fprintln(stderr, publicDBErr(err))
			return 1
		}
		_, _ = fmt.Fprintln(stdout, "마이그레이션 up 완료")
		return 0
	case "down":
		if err := migrations.Down(dbURL); err != nil {
			_, _ = fmt.Fprintln(stderr, publicDBErr(err))
			return 1
		}
		_, _ = fmt.Fprintln(stdout, "마이그레이션 down 완료")
		return 0
	case "version":
		version, dirty, err := migrations.Version(dbURL)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, publicDBErr(err))
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "%d dirty=%t\n", version, dirty)
		return 0
	default:
		_, _ = fmt.Fprintln(stderr, "사용법: neurovessel migrate up|down|version [--db URL]")
		return 2
	}
}

func splitDBFlag(args []string) (string, []string) {
	dbURL := ""
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--db" && i+1 < len(args):
			dbURL = args[i+1]
			i++
		case strings.HasPrefix(arg, "--db="):
			dbURL = strings.TrimPrefix(arg, "--db=")
		default:
			rest = append(rest, arg)
		}
	}
	return dbURL, rest
}

func publicDBErr(err error) string {
	msg := err.Error()
	if strings.Contains(msg, "postgres://") || strings.Contains(msg, "@") {
		return "데이터베이스 작업이 실패했다"
	}
	return msg
}
