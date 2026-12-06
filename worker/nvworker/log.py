"""
파일: worker/nvworker/log.py
목적: 로그 JSON 에 허용된 키만 남겨 식별 정보가 섞여도 출력되지 않게 한다.
기능:
  - log_event: 허용 키 외는 버리고 dropped_keys 개수만 남긴다
연관:
  - worker/nvworker/__main__.py — 심장박동 실패를 error_code 로만 남긴다
  - worker/tests/test_log.py — 허용 밖 값이 없는지
  - scripts/check_phi_logging.py — 로그 호출의 식별 태그
  - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
  - 요구사항: 없음 (기반 코드)
"""

from __future__ import annotations

import json
import sys

ALLOWED = frozenset(
    {
        "job_id",
        "series_id",
        "stage",
        "worker_id",
        "error_code",
        "attempt",
        "elapsed_ms",
        "model",
    }
)


def log_event(event: str, **ids: object) -> None:
    """log_event 는 한 줄 JSON 을 표준 출력에 쓴다.

    호출: 하트비트 실패. 허용 키가 아닌 값은 본문에 넣지 않고 개수만 남긴다.
    """
    kept: dict[str, object] = {}
    dropped = 0
    for key, value in ids.items():
        if key in ALLOWED:
            kept[key] = value
        else:
            dropped += 1
    body: dict[str, object] = {"event": event, **kept}
    if dropped:
        body["dropped_keys"] = dropped
    print(json.dumps(body, ensure_ascii=False), file=sys.stdout, flush=True)
