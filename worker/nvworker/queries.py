"""
파일: worker/nvworker/queries.py
목적: sql 파일의 ``-- name:`` 블록을 이름으로 찾아 중복이면 시작 때 실패하게 한다.
기능:
  - load_sql: 본문을 이름 사전으로
  - QUERIES: platform.sql
연관:
  - worker/nvworker/sql/platform.sql — 쿼리 본문
  - worker/nvworker/heartbeat.py — UpsertHeartbeat, GetHeartbeat
  - worker/nvworker/events.py — PublishEvent
  - worker/tests/test_log.py — 이름 중복 시험
  - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
  - 요구사항: 없음 (기반 코드)
"""

from __future__ import annotations

import re
from pathlib import Path

_NAME = re.compile(r"^-- name:\s*(\w+)\s*$", re.MULTILINE)


def load_sql(text: str) -> dict[str, str]:
    """load_sql 은 ``-- name:`` 블록을 사전으로 만든다. 이름이 두 번이면 RuntimeError.

    호출: 모듈을 읽을 때, 그리고 중복 이름 시험.
    """
    matches = list(_NAME.finditer(text))
    found: dict[str, str] = {}
    for index, match in enumerate(matches):
        name = match.group(1)
        start = match.end()
        end = matches[index + 1].start() if index + 1 < len(matches) else len(text)
        if name in found:
            raise RuntimeError(f"SQL 이름이 중복됐다: {name}")
        found[name] = text[start:end].strip()
    return found


def load_file(path: Path) -> dict[str, str]:
    """load_file 은 UTF-8 SQL 파일을 load_sql 에 넘긴다."""
    return load_sql(path.read_text(encoding="utf-8"))


_SQL = Path(__file__).resolve().parent / "sql" / "platform.sql"
QUERIES = load_file(_SQL)
