// 파일: internal/platform/bus/event.go
// 목적: 버스 이벤트 이름을 한 곳에 둔다. system.heartbeat 는 여기 없다.
// 기능:
//   - EventWorkerChanged: worker 생존이 바뀔 때
// 연관:
//   - internal/platform/bus/doc.go — 패키지 설명
//   - internal/platform/bus/publish.go — 이 이름으로 nv_publish
//   - worker/nvworker/heartbeat.py — 같은 이름을 발행
//   - web/src/lib/eventInvalidation.ts — worker.changed 를 받아 상태 쿼리를 갱신
//   - internal/platform/sse/hub.go — system.heartbeat 는 허브 타이머라 이 파일이 아니다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-003

package bus

// EventWorkerChanged 는 worker 생존이 바뀔 때 outbox 에 넣는 이벤트 이름이다.
// 본문은 worker_id 와 alive 만 담는다. 생존 판단 자체는 상태 API 가 seen_at 으로 한다.
const EventWorkerChanged = "worker.changed"
