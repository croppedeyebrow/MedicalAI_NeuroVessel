-- 파일: db/migrations/0001_platform.up.sql
-- 목적: 이벤트 원장·감사 기록·worker 심장박동과, Go·Python이 같이 부르는 nv_publish 를 만든다.
-- 기능: forbid_mutation, audit_entry 추가 전용 트리거, event_outbox, worker_heartbeat, nv_publish
-- 연관:
--   - db/migrations/0001_platform.down.sql — 되돌리기
--   - db/migrations.go — embed 해서 적용
--   - db/queries/platform.sql — sqlc 가 읽는 같은 스키마
--   - db/migrations_test.go — up → down → up, 추가 전용 시험
--   - internal/platform/bus/publish.go — nv_publish 호출
--   - worker/nvworker/sql/platform.sql — Python 이 같은 함수를 호출
--   - worker/nvworker/events.py — publish
--   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
--   - 요구사항: REQ-AUD-001(골격) / HAZ-11 / TST-SYS-001~003

-- forbid_mutation 은 추가 전용 테이블의 UPDATE·DELETE 를 막는다.
CREATE FUNCTION forbid_mutation() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION '% 는 추가 전용 테이블이다. % 는 허용되지 않는다', TG_TABLE_NAME, TG_OP
        USING ERRCODE = 'restrict_violation';
END;
$$;
COMMENT ON FUNCTION forbid_mutation() IS '추가 전용 테이블의 UPDATE·DELETE 를 거부한다.';

CREATE TABLE audit_entry (
    id          bigserial   PRIMARY KEY,
    at          timestamptz NOT NULL,
    actor       text        NOT NULL,
    request_id  text        NOT NULL,
    action      text        NOT NULL,
    entity_type text        NOT NULL,
    entity_id   text        NOT NULL,
    before      jsonb,
    after       jsonb
);
COMMENT ON TABLE audit_entry IS '쓰기 한 번의 감사 기록. 추가 전용이며 식별 정보 원문은 넣지 않는다.';
COMMENT ON COLUMN audit_entry.at IS '기록 시각. 서비스가 clock.Clock 값을 넘긴다.';
COMMENT ON COLUMN audit_entry.actor IS '행위자 내부 ID.';
COMMENT ON COLUMN audit_entry.request_id IS 'HTTP 요청 ID.';
COMMENT ON COLUMN audit_entry.before IS '바꾸기 전 스냅샷. 생성이면 NULL.';
COMMENT ON COLUMN audit_entry.after IS '바꾼 뒤 스냅샷.';

CREATE TRIGGER audit_entry_append_only
    BEFORE UPDATE OR DELETE ON audit_entry
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

CREATE TABLE event_outbox (
    id           bigserial   PRIMARY KEY,
    event_type   text        NOT NULL,
    aggregate_id text        NOT NULL,
    payload      jsonb       NOT NULL,
    created_at   timestamptz NOT NULL
);
COMMENT ON TABLE event_outbox IS '상태 변경 알림 원장. 업무 트랜잭션 안에서 nv_publish 가 INSERT 와 pg_notify 를 함께 한다.';
COMMENT ON COLUMN event_outbox.event_type IS 'bus 이벤트 종류. system.heartbeat 는 여기 넣지 않는다.';
COMMENT ON COLUMN event_outbox.aggregate_id IS '바뀐 대상의 내부 ID.';
COMMENT ON COLUMN event_outbox.payload IS 'SSE 로 내보낼 작은 본문. 식별 정보·UID 를 넣지 않는다.';
COMMENT ON COLUMN event_outbox.created_at IS '기록 시각. nv_publish 가 clock_timestamp() 로 채운다.';

CREATE TABLE worker_heartbeat (
    worker_id      text        PRIMARY KEY,
    version        text        NOT NULL,
    seen_at        timestamptz NOT NULL,
    current_job_id bigint
);
COMMENT ON TABLE worker_heartbeat IS '분석 worker 가 살아 있음을 남긴다. 생존 판단은 상태 API 가 seen_at 으로 한다.';
COMMENT ON COLUMN worker_heartbeat.worker_id IS '호스트명:PID.';
COMMENT ON COLUMN worker_heartbeat.seen_at IS '마지막 심장박동 시각. 20초 안이면 생존.';
COMMENT ON COLUMN worker_heartbeat.current_job_id IS '지금 잡은 작업. 없으면 NULL. 작업 큐는 W04-01.';

-- nv_publish 는 outbox 에 넣고 같은 트랜잭션에서 NOTIFY 한다.
-- 롤백되면 알림도 전달되지 않는다 (TST-SYS-001).
CREATE FUNCTION nv_publish(p_type text, p_aggregate text, p_payload jsonb) RETURNS bigint
LANGUAGE plpgsql AS $$
DECLARE
    v_id bigint;
BEGIN
    INSERT INTO event_outbox (event_type, aggregate_id, payload, created_at)
    VALUES (p_type, p_aggregate, p_payload, clock_timestamp())
    RETURNING id INTO v_id;
    PERFORM pg_notify(
        'nv_events',
        json_build_object('type', p_type, 'id', p_aggregate, 'outbox_id', v_id)::text
    );
    RETURN v_id;
END;
$$;
COMMENT ON FUNCTION nv_publish(text, text, jsonb) IS 'Go bus.Publish 와 Python events.publish 가 같이 부르는 이벤트 발행 함수.';
