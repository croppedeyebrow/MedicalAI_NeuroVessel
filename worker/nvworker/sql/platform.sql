-- 파일: worker/nvworker/sql/platform.sql
-- 목적: worker 가 심장박동을 남기고 같은 트랜잭션에서 nv_publish 를 부르게 한다.
-- 기능: UpsertHeartbeat, GetHeartbeat, PublishEvent
-- 연관:
--   - db/migrations/0001_platform.up.sql — worker_heartbeat, nv_publish
--   - worker/nvworker/queries.py — -- name: 블록을 읽는다
--   - worker/nvworker/heartbeat.py — UpsertHeartbeat, GetHeartbeat
--   - worker/nvworker/events.py — PublishEvent
--   - db/queries/platform.sql — Go 쪽 같은 테이블
--   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
--   - 요구사항: HAZ-11 / TST-SYS-001 / TST-SYS-003

-- name: UpsertHeartbeat
-- 용도: 5초마다 worker_id 의 마지막 시각을 갱신한다. 작업 id 는 건드리지 않는다.
INSERT INTO worker_heartbeat (worker_id, version, seen_at)
VALUES (%s, %s, %s)
ON CONFLICT (worker_id) DO UPDATE
SET version = EXCLUDED.version,
    seen_at = EXCLUDED.seen_at

-- name: GetHeartbeat
-- 용도: 직전 심장박동 시각. 없으면 행이 없다.
SELECT seen_at
FROM worker_heartbeat
WHERE worker_id = %s

-- name: PublishEvent
-- 용도: Go bus.Publish 와 같은 nv_publish. 호출하는 트랜잭션이 롤백되면 알림도 없다.
SELECT nv_publish(%s, %s, %s::jsonb)
