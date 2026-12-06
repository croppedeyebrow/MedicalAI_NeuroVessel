"""
파일: worker/tests/test_heartbeat.py
목적: 심장박동은 30초가 넘기 전에 다시 알리지 않고, 롤백된 publish 는 NOTIFY 가 없음을 증명한다.
기능:
  - test_beat_announces_on_gap_and_stop
  - test_publish_rollback_has_no_notify
연관:
  - worker/nvworker/heartbeat.py — beat, mark_stopped
  - worker/nvworker/events.py — publish
  - worker/nvworker/db.py — tx
  - worker/tests/conftest.py — db
  - internal/platform/bus/publish_test.go — Go 쪽 TST-SYS-001
  - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
  - 요구사항: HAZ-11 / TST-SYS-001 / TST-SYS-003
"""

from __future__ import annotations

import json
import select
from datetime import UTC, datetime

import psycopg
import pytest
from nvworker.clock import Fake
from nvworker.db import tx
from nvworker.events import publish
from nvworker.heartbeat import beat, mark_stopped


def test_beat_announces_on_gap_and_stop(db: psycopg.Connection) -> None:
    """처음과 30초 초과, 종료만 이벤트가 생기고 그 사이 반복 박동은 침묵한다."""
    clk = Fake(datetime(2026, 12, 6, tzinfo=UTC))
    worker_id = "host:1"
    beat(db, clk, worker_id, "0.0.0-dev")
    beat(db, clk, worker_id, "0.0.0-dev")
    assert _alive_flags(db) == [True]

    clk.advance(30)
    beat(db, clk, worker_id, "0.0.0-dev")
    assert _alive_flags(db) == [True]

    clk.advance(31)
    beat(db, clk, worker_id, "0.0.0-dev")
    assert _alive_flags(db) == [True, True]

    mark_stopped(db, worker_id)
    assert _alive_flags(db) == [True, True, False]


def test_publish_rollback_has_no_notify(db: psycopg.Connection, db_url: str) -> None:
    """롤백된 publish 는 LISTEN 연결에 알림이 없고 outbox 도 비어 있다."""
    listen = psycopg.connect(db_url, autocommit=True)
    listen.execute("LISTEN nv_events")
    try:
        with pytest.raises(RuntimeError):
            with tx(db):
                publish(db, "worker.changed", "w", {"worker_id": "w", "alive": True})
                raise RuntimeError("rollback")
        readable, _, _ = select.select([listen.fileno()], [], [], 0.5)
        assert readable == []
        row = db.execute("SELECT count(*) FROM event_outbox").fetchone()
        assert row is not None
        assert row[0] == 0
    finally:
        listen.close()


def _alive_flags(conn: psycopg.Connection) -> list[bool]:
    """_alive_flags 는 outbox payload 의 alive 를 순서대로 돌려준다."""
    rows = conn.execute("SELECT payload::text FROM event_outbox ORDER BY id").fetchall()
    flags: list[bool] = []
    for row in rows:
        body = json.loads(row[0])
        flags.append(bool(body["alive"]))
    return flags
