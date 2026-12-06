"""
파일: worker/nvworker/__main__.py
목적: python -m nvworker 진입점. help 와 run(심장박동)을 제공한다.
기능:
  - main: help·run 분기
  - run: 5초 beat, 인터럽트 시 alive false
연관:
  - worker/nvworker/__init__.py — 패키지
  - worker/nvworker/config.py — NV_DB_URL
  - worker/nvworker/db.py — connect
  - worker/nvworker/heartbeat.py — beat, mark_stopped
  - worker/nvworker/log.py — 실패는 error_code 만
  - worker/nvworker/clock.py — Real
  - worker/pyproject.toml — 설치 설정
  - (예정 W04-01) worker/nvworker/runner.py — 작업 임대
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
"""

from __future__ import annotations

import sys
import time

from nvworker.clock import Real
from nvworker.config import load
from nvworker.db import connect
from nvworker.heartbeat import INTERVAL_SEC, beat, current_worker_id, mark_stopped
from nvworker.log import log_event

HELP = """nvworker — NeuroVessel 분석 worker

사용법:
  python -m nvworker --help
  python -m nvworker run
"""


def main(argv: list[str] | None = None) -> int:
    """main 은 nvworker 진입점이다.

    호출: ``python -m nvworker``. run 은 심장박동만 돌린다. 알 수 없는 명령은 종료 코드 2.
    """
    args = list(sys.argv[1:] if argv is None else argv)
    if not args or args[0] in {"help", "-h", "--help"}:
        print(HELP)
        return 0
    if args[0] == "run":
        return run()
    print(f"{args[0]} 는 아직 구현되지 않았다", file=sys.stderr)
    print(HELP, file=sys.stderr)
    return 2


def run() -> int:
    """run 은 5초마다 심장박동을 남기고, 인터럽트 때 alive false 를 발행한다.

    연결 주소와 예외 문자열은 출력하지 않는다.
    """
    cfg = load()
    try:
        conn = connect(cfg.db_url)
    except Exception:
        print("DB 에 연결할 수 없다", file=sys.stderr)
        return 1
    worker_id = current_worker_id()
    clk = Real()
    try:
        beat(conn, clk, worker_id, cfg.version)
        while True:
            time.sleep(INTERVAL_SEC)
            try:
                beat(conn, clk, worker_id, cfg.version)
            except Exception:
                log_event("heartbeat_failed", worker_id=worker_id, error_code="E_HEARTBEAT")
    except KeyboardInterrupt:
        pass
    finally:
        try:
            mark_stopped(conn, worker_id)
        except Exception:
            log_event(
                "heartbeat_stop_failed",
                worker_id=worker_id,
                error_code="E_HEARTBEAT",
            )
        conn.close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
