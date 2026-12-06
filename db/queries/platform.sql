-- 파일: db/queries/platform.sql
-- 목적: 상태 API 와 이벤트 버스가 쓰는 SQL 을 한 곳에 둔다.
-- 기능: ListHeartbeats, PublishEvent, GetOutboxPayload
-- 연관:
--   - db/migrations/0001_platform.up.sql — 스키마
--   - internal/platform/db/gen/platform.sql.go — sqlc 생성물
--   - internal/platform/bus/publish.go — PublishEvent
--   - internal/platform/bus/listener.go — GetOutboxPayload
--   - internal/app/system_handlers.go — ListHeartbeats
--   - worker/nvworker/sql/platform.sql — Python 쪽 같은 테이블
--   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
--   - 요구사항: REQ-AUD-001(골격) / HAZ-11 / TST-SYS-001~003

-- 용도: 상태 API 가 worker 심장박동을 읽는다. 생존 여부는 호출하는 쪽이 시각으로 계산한다.
-- name: ListHeartbeats :many
SELECT worker_id, version, seen_at, current_job_id
FROM worker_heartbeat
ORDER BY worker_id;

-- 용도: 같은 트랜잭션에서 outbox INSERT 와 NOTIFY 를 한다.
-- name: PublishEvent :one
SELECT nv_publish($1, $2, $3::jsonb);

-- 용도: NOTIFY 를 받은 Listener 가 SSE 본문을 outbox 에서 읽는다.
-- name: GetOutboxPayload :one
SELECT event_type, aggregate_id, payload
FROM event_outbox
WHERE id = $1;
