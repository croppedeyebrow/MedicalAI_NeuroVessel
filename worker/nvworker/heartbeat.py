"""
파일: worker/nvworker/heartbeat.py
목적: worker 가 5초마다 살아 있음을 남기고, 오래 비었다가 돌아오거나 끝날 때 이벤트를 낸다.
기능:
  - current_worker_id: 호스트명:PID
  - beat: UPSERT. 직전이 없거나 30초보다 길면 worker.changed alive true
  - mark_stopped: worker.changed alive false
연관:
  - worker/nvworker/sql/platform.sql — UpsertHeartbeat, GetHeartbeat
  - worker/nvworker/db.py — tx
  - worker/nvworker/events.py — publish
  - worker/nvworker/clock.py — 시각
  - worker/nvworker/__main__.py — 5초 루프와 종료
  - internal/platform/bus/event.go — 이벤트 이름 worker.changed
  - internal/app/system_handlers.go — 생존은 seen_at 20초로 다시 계산
  - worker/tests/test_heartbeat.py — 간격·종료 이벤트
  - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
  - 요구사항: HAZ-11 / TST-SYS-003
"""

from __future__ import annotations

import os
import socket
from datetime import datetime, timedelta

import psycopg

from nvworker.clock import Clock
from nvworker.db import tx
from nvworker.events import publish
from nvworker.queries import QUERIES

INTERVAL_SEC = 5.0
REAPPEAR_AFTER = timedelta(seconds=30)
EVENT = "worker.changed"


def current_worker_id() -> str:
    """current_worker_id 는 호스트명과 PID 를 붙인 worker id 를 돌려준다."""
    return f"{socket.gethostname()}:{os.getpid()}"


def beat(conn: psycopg.Connection, clk: Clock, worker_id: str, version: str) -> None:
    """beat 는 심장박동 한 번을 기록한다.

    호출: 5초 루프. 이전 행이 없거나 30초를 넘겨 돌아온 경우에만 alive true 를 발행한다.
    """
    now = clk.now()
    with tx(conn):
        prev = conn.execute(QUERIES["GetHeartbeat"], (worker_id,)).fetchone()
        conn.execute(QUERIES["UpsertHeartbeat"], (worker_id, version, now))
        if _should_announce(prev, now):
            publish(
                conn,
                EVENT,
                worker_id,
                {"worker_id": worker_id, "alive": True},
            )


def mark_stopped(conn: psycopg.Connection, worker_id: str) -> None:
    """mark_stopped 는 프로세스가 끝날 때 alive false 를 발행한다.

    호출: 인터럽트 처리. 화면은 이 이벤트로 상태 API 를 다시 읽고, 생존은 seen_at 으로 판단한다.
    """
    with tx(conn):
        publish(conn, EVENT, worker_id, {"worker_id": worker_id, "alive": False})


def _should_announce(prev: tuple[object, ...] | None, now: datetime) -> bool:
    """_should_announce 는 직전이 없거나 30초보다 오래 비었으면 True 다."""
    if prev is None:
        return True
    seen = prev[0]
    if not isinstance(seen, datetime):
        return True
    return now - seen > REAPPEAR_AFTER
