"""
파일: worker/nvworker/db.py
목적: worker 가 PostgreSQL 에 붙고, 트랜잭션마다 격리 수준과 잠금 한도를 같게 둔다.
기능:
  - connect: URL 로 연결
  - tx: READ COMMITTED, lock_timeout 3초. 예외면 롤백
연관:
  - worker/nvworker/heartbeat.py — beat·mark_stopped 가 tx 를 연다
  - worker/nvworker/events.py — publish 는 tx 안에서만
  - internal/platform/db/tx.go — Go InTx 와 같은 한도
  - worker/tests/test_heartbeat.py — 롤백 시 알림 없음
  - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
  - 요구사항: HAZ-11 / TST-SYS-001
"""

from __future__ import annotations

from collections.abc import Iterator
from contextlib import contextmanager

import psycopg


def connect(url: str) -> psycopg.Connection:
    """connect 는 URL 로 PostgreSQL 에 붙는다.

    호출: ``python -m nvworker run``, 시험 픽스처는 직접 psycopg.connect 를 쓴다.
    """
    return psycopg.connect(url, connect_timeout=5)


@contextmanager
def tx(conn: psycopg.Connection) -> Iterator[None]:
    """tx 는 READ COMMITTED 트랜잭션을 열고 lock_timeout 을 3초로 둔다.

    호출: heartbeat.beat, heartbeat.mark_stopped.
    예외가 나면 롤백한다. 이 블록 안에서 Orthanc·HTTP 를 부르지 않는다.
    """
    with conn.transaction():
        conn.execute("SET TRANSACTION ISOLATION LEVEL READ COMMITTED")
        conn.execute("SET LOCAL lock_timeout = '3s'")
        yield
