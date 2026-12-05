"""
파일: worker/nvworker/__main__.py
목적: python -m nvworker 진입점을 제공한다. 이번 작업에서는 --help 만 동작한다.
기능:
  - main: help 출력. 그 외 명령은 종료 코드 2
연관:
  - worker/nvworker/__init__.py — 패키지
  - worker/pyproject.toml — 설치 설정
  - (예정 W04-01) worker/nvworker/runner.py — 작업 임대
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
"""

from __future__ import annotations

import sys

HELP = """nvworker — NeuroVessel 분석 worker

사용법:
  python -m nvworker --help
"""


def main(argv: list[str] | None = None) -> int:
    """main 은 nvworker 진입점이다. 지금은 --help 만 동작한다.

    호출: ``python -m nvworker``. 좌표·식별 정보·DB·Orthanc 를 다루지 않는다.
    알 수 없거나 아직 없는 명령은 종료 코드 2를 돌려준다.
    """
    args = list(sys.argv[1:] if argv is None else argv)
    if not args or args[0] in {"help", "-h", "--help"}:
        print(HELP)
        return 0
    print(f"{args[0]} 는 아직 구현되지 않았다", file=sys.stderr)
    print(HELP, file=sys.stderr)
    return 2


if __name__ == "__main__":
    raise SystemExit(main())
