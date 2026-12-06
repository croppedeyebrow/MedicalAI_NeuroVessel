-- 파일: db/migrations/0001_platform.down.sql
-- 목적: 0001_platform 이 만든 테이블과 함수를 되돌린다.
-- 기능: nv_publish, worker_heartbeat, event_outbox, audit_entry, forbid_mutation 제거
-- 연관:
--   - db/migrations/0001_platform.up.sql — 적용
--   - db/migrations.go — Down 이 이 파일을 실행
--   - db/migrations_test.go — up → down → up
--   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
--   - 요구사항: REQ-AUD-001(골격) / HAZ-11 / TST-SYS-001~003

DROP FUNCTION IF EXISTS nv_publish(text, text, jsonb);
DROP TABLE IF EXISTS worker_heartbeat;
DROP TABLE IF EXISTS event_outbox;
DROP TABLE IF EXISTS audit_entry;
DROP FUNCTION IF EXISTS forbid_mutation();
