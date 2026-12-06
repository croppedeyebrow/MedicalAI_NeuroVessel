// 파일: internal/platform/bus/doc.go
// 목적: 이벤트 버스 패키지의 설명을 한 곳에 둔다.
// 기능: package bus 문서 주석
// 연관:
//   - internal/platform/bus/publish.go — nv_publish
//   - internal/platform/bus/listener.go — LISTEN
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-001

// Package bus 는 같은 트랜잭션에서 outbox 와 NOTIFY 를 내고, 전용 연결로 받아 SSE 로 보낸다.
package bus
