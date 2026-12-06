"""
파일: worker/nvworker/clock.py
목적: worker 가 시각을 한 인터페이스로만 읽게 해서 시험이 시간을 옮길 수 있게 한다.
기능:
  - Clock, Real, Fake
연관:
  - worker/nvworker/heartbeat.py — beat 가 now 를 저장하고 30초 간격을 본다
  - internal/platform/clock/clock.go — Go 쪽 같은 규칙
  - worker/tests/test_heartbeat.py — Fake.advance
  - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
  - 요구사항: TST-SYS-003
"""

from __future__ import annotations

from datetime import UTC, datetime, timedelta
from typing import Protocol


class Clock(Protocol):
    """Clock 은 현재 시각을 돌려준다. 구현은 Real 과 Fake 다."""

    def now(self) -> datetime:
        """now 는 시간대가 있는 현재 시각을 돌려준다."""


class Real:
    """Real 은 운영에서 쓰는 UTC 시계다."""

    def now(self) -> datetime:
        """now 는 UTC 현재 시각을 돌려준다."""
        return datetime.now(UTC)


class Fake:
    """Fake 는 시험이 advance 로만 흘려 보내는 시계다."""

    def __init__(self, at: datetime) -> None:
        """시각은 시간대가 있어야 한다."""
        if at.tzinfo is None:
            raise ValueError("시각에 시간대가 필요하다")
        self._at = at

    def now(self) -> datetime:
        """now 는 멈춰 있는 시각을 돌려준다."""
        return self._at

    def advance(self, seconds: float) -> None:
        """advance 는 시계를 seconds 초 앞으로 옮긴다."""
        self._at += timedelta(seconds=seconds)
