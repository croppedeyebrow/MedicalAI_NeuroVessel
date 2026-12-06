"""
파일: worker/nvworker/events.py
목적: Go bus.Publish 와 같은 nv_publish 를 worker 트랜잭션 안에서 부른다.
기능:
  - publish: event_outbox INSERT 와 NOTIFY. 롤백되면 알림도 없다.
연관:
  - worker/nvworker/sql/platform.sql — PublishEvent
  - worker/nvworker/db.py — 호출자는 tx 안에 있어야 한다
  - worker/nvworker/heartbeat.py — worker.changed
  - internal/platform/bus/publish.go — Go 쪽 같은 함수
  - web/src/lib/eventInvalidation.ts — worker.changed 를 받아 상태 쿼리를 갱신
  - worker/tests/test_heartbeat.py — TST-SYS-001
  - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
  - 요구사항: HAZ-11 / TST-SYS-001 / TST-SYS-003
"""

from __future__ import annotations

import json

import psycopg

from nvworker.queries import QUERIES


def publish(
    conn: psycopg.Connection,
    event_type: str,
    aggregate: str,
    payload: dict[str, object],
) -> int:
    """publish 는 열려 있는 트랜잭션에서 nv_publish 를 호출한다.

    호출: heartbeat.beat, heartbeat.mark_stopped.
    본문에 식별 정보와 UID 를 넣지 않는다. 반환은 outbox id 다.
    """
    row = conn.execute(
        QUERIES["PublishEvent"],
        (event_type, aggregate, json.dumps(payload)),
    ).fetchone()
    if row is None:
        raise RuntimeError("nv_publish 가 결과를 주지 않았다")
    return int(row[0])
