// 파일: cmd/neurovessel/main.go
// 목적: neurovessel 하위 명령을 고른다. 이번 작업에서는 help 만 동작한다.
// 기능:
//   - Run: serve·gateway·migrate·seed·models·monitor·help 분기
// 연관:
//   - cmd/neurovessel/doc.go — 패키지 설명
//   - cmd/neurovessel/main_test.go — help 와 미구현 명령 시험
//   - (예정 W01-02) cmd/neurovessel/serve.go — HTTP 서버
//   - (예정 W01-02) cmd/neurovessel/migrate.go — 마이그레이션
//   - (예정 W02-02) cmd/neurovessel/gateway.go — PACS 수신
//   - (예정 W01-03) cmd/neurovessel/seed.go — 시드
//   - (예정 W06-01) cmd/neurovessel/models.go — 모델 관리
//   - (예정 W09-02) cmd/neurovessel/monitor.go — 모니터링
//   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
//   - 요구사항: 없음 (기반 코드)

package main

import (
	"fmt"
	"io"
	"os"
)

const helpText = `neurovessel — 판독 보조 연구용 소프트웨어

사용법:
  neurovessel <명령>

명령:
  serve      HTTP 서버 (예정 W01-02)
  gateway    PACS 수신 (예정 W02-02)
  migrate    DB 마이그레이션 (예정 W01-02)
  seed       시드 (예정 W01-03)
  models     모델 관리 (예정 W06-01)
  monitor    모니터링 (예정 W09-02)
  help       이 도움말
`

func main() {
	os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
}

// Run 은 하위 명령을 고른다. 지금은 help 만 동작하고, 나머지 알려진 명령은 종료 코드 2를 돌려준다.
// 호출: main, cmd/neurovessel/main_test.go. 네트워크·DB·좌표·식별 정보를 다루지 않는다.
func Run(args []string, stdout, stderr io.Writer) int {
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "help", "-h", "--help":
		_, _ = fmt.Fprint(stdout, helpText)
		return 0
	case "serve", "gateway", "migrate", "seed", "models", "monitor":
		_, _ = fmt.Fprintf(stderr, "%s 는 아직 구현되지 않았다\n", cmd)
		return 2
	default:
		_, _ = fmt.Fprintf(stderr, "알 수 없는 명령: %s\n", cmd)
		_, _ = fmt.Fprint(stderr, helpText)
		return 2
	}
}
