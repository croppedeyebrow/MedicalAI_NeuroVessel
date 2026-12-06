"""
파일: worker/tests/test_log.py
목적: 로그 JSON 에 허용되지 않은 값이 없고, SQL 이름이 중복이면 실패함을 증명한다.
기능:
  - test_log_event_drops_unknown_keys
  - test_duplicate_query_name_fails
연관:
  - worker/nvworker/log.py — log_event
  - worker/nvworker/queries.py — load_sql
  - scripts/check_phi_logging.py — 로그 인자 검사
  - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
  - 요구사항: 없음 (기반 코드)
"""

from __future__ import annotations

import json

import pytest
from nvworker.log import log_event
from nvworker.queries import load_sql


def test_log_event_drops_unknown_keys(capsys: pytest.CaptureFixture[str]) -> None:
    """허용 키는 남고, 그 밖 값과 키 이름은 본문에 없다."""
    log_event("stage_done", worker_id="w1", not_allowed="zz-extra")
    line = capsys.readouterr().out.strip()
    assert "zz-extra" not in line
    assert "not_allowed" not in line
    body = json.loads(line)
    assert body["event"] == "stage_done"
    assert body["worker_id"] == "w1"
    assert body["dropped_keys"] == 1


def test_duplicate_query_name_fails() -> None:
    """같은 -- name: 이 두 번이면 로더가 실패한다."""
    text = "-- name: Same\nSELECT 1\n-- name: Same\nSELECT 2\n"
    with pytest.raises(RuntimeError):
        load_sql(text)
