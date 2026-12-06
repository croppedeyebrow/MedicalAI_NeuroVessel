// 파일: cmd/neurovessel/version.go
// 목적: 빌드 때 ldflags 로 넣는 버전 문자열의 기본값을 둔다.
// 기능:
//   - versionSW, versionGit: 개발 실행 기본값 0.0.0-dev / dev
// 연관:
//   - cmd/neurovessel/doc.go — 패키지 설명
//   - cmd/neurovessel/serve.go — 상태 API 로 전달
//   - internal/app/system_handlers.go — version.sw·version.git
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package main

// versionSW 와 versionGit 은 `go build -ldflags "-X main.versionGit=..."` 로 덮어쓴다.
var (
	versionSW  = "0.0.0-dev"
	versionGit = "dev"
)
