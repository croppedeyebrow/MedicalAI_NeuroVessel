"""
파일: worker/nvworker/config.py
목적: worker 가 NV_DB_URL 을 환경변수와 .env 에서 읽게 한다.
기능:
  - Config, load
연관:
  - .env.example — 같은 기본 주소
  - worker/nvworker/__main__.py — run 이 load 를 부른다
  - internal/config/config.go — Go 쪽 같은 키
  - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
  - 요구사항: 없음 (기반 코드)
"""

from __future__ import annotations

import os
from dataclasses import dataclass
from pathlib import Path

_DEFAULT_DB = "postgres://nv:nv@localhost:55433/nv?sslmode=disable"


@dataclass(frozen=True)
class Config:
    """Config 는 worker 실행에 필요한 값이다. 주소는 로그에 찍지 않는다."""

    db_url: str
    version: str


def load() -> Config:
    """load 는 환경변수, 현재 디렉터리 .env, 기본값 순으로 DB 주소를 고른다."""
    from_file = _read_dotenv(Path.cwd() / ".env")

    def pick(key: str, fallback: str) -> str:
        env = os.environ.get(key, "").strip()
        if env:
            return env
        file_value = from_file.get(key, "").strip()
        if file_value:
            return file_value
        return fallback

    return Config(db_url=pick("NV_DB_URL", _DEFAULT_DB), version="0.0.0-dev")


def _read_dotenv(path: Path) -> dict[str, str]:
    """_read_dotenv 는 KEY=VALUE 를 읽는다. 파일이 없으면 빈 사전이다."""
    if not path.is_file():
        return {}
    values: dict[str, str] = {}
    for raw in path.read_text(encoding="utf-8").splitlines():
        line = raw.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        key, value = line.split("=", 1)
        values[key.strip()] = value.strip().strip("\"'")
    return values
