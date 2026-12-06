// 파일: internal/platform/bus/publish.go
// 목적: 업무 트랜잭션 안에서 nv_publish 를 불러 outbox INSERT 와 NOTIFY 를 함께 한다.
// 기능:
//   - Publish: sqlc PublishEvent. 롤백되면 알림도 전달되지 않는다.
// 연관:
//   - internal/platform/bus/doc.go — 패키지 설명
//   - internal/platform/bus/event.go — 이벤트 이름
//   - internal/platform/bus/listener.go — NOTIFY 를 받아 SSE 로 보낸다
//   - internal/platform/bus/publish_test.go — TST-SYS-001 롤백 시 SSE 없음
//   - db/queries/platform.sql — PublishEvent
//   - db/migrations/0001_platform.up.sql — nv_publish
//   - internal/platform/db/tx.go — Publish 는 InTx 안에서만
//   - worker/nvworker/events.py — Python 이 같은 함수를 부른다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-001

package bus

import (
	"context"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/db/gen"
)

// Publish 는 열려 있는 트랜잭션에서 nv_publish 를 호출한다.
// 호출: InTx 의 fn 안. 커밋 뒤에 따로 NOTIFY 하지 않는다. payload 에 식별 정보와 UID 를 넣지 않는다.
func Publish(ctx context.Context, tx pgx.Tx, eventType, aggregate string, payload []byte) (int64, error) {
	if len(payload) == 0 {
		payload = []byte("{}")
	}
	return dbgen.New(tx).PublishEvent(ctx, dbgen.PublishEventParams{
		PType:      eventType,
		PAggregate: aggregate,
		Column3:    payload,
	})
}
