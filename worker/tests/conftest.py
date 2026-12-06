"""
파일: worker/tests/conftest.py
목적: 시험마다 마이그레이션이 적용된 PostgreSQL 을 템플릿에서 복제한다.
기능:
  - template_name: 세션당 한 번 migrate up --db
  - db_url: 시험마다 CREATE DATABASE TEMPLATE
  - db: db_url 연결
연관:
  - db/migrations.go — go run migrate up --db
  - cmd/neurovessel/migrate.go — --db
  - worker/tests/test_heartbeat.py — db 픽스처
  - deploy/compose.dev.yml — 기본 주소 localhost:55433
  - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
  - 요구사항: TST-SYS-001 / TST-SYS-003
"""

from __future__ import annotations

import os
import subprocess
import uuid
from collections.abc import Iterator
from urllib.parse import urlsplit, urlunsplit

import psycopg
import pytest
from psycopg import sql

_DEFAULT = "postgres://nv:nv@localhost:55433/nv?sslmode=disable"
_TEMPLATE = "nv_pytest_template"


def _admin_url() -> str:
    """_admin_url 은 NV_TEST_DB_URL 또는 개발 DB 주소를 돌려준다."""
    return os.environ.get("NV_TEST_DB_URL", _DEFAULT).strip() or _DEFAULT


def _with_db(url: str, name: str) -> str:
    """_with_db 는 주소의 데이터베이스 이름만 바꾼다."""
    parts = urlsplit(url)
    return urlunsplit(parts._replace(path="/" + name))


def _repo_root() -> str:
    """_repo_root 는 worker/tests 에서 두 단계 위인 저장소 루트다."""
    return os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))


@pytest.fixture(scope="session")
def template_name() -> str:
    """template_name 은 마이그레이션이 적용된 데이터베이스 이름을 돌려준다."""
    admin = _admin_url()
    try:
        conn = psycopg.connect(admin, autocommit=True, connect_timeout=5)
    except psycopg.OperationalError as err:
        raise RuntimeError("개발 DB(55433)에 연결할 수 없다. task db-up 이 필요하다") from err
    with conn:
        conn.execute(
            sql.SQL("DROP DATABASE IF EXISTS {} WITH (FORCE)").format(sql.Identifier(_TEMPLATE))
        )
        conn.execute(sql.SQL("CREATE DATABASE {}").format(sql.Identifier(_TEMPLATE)))
    url = _with_db(admin, _TEMPLATE)
    completed = subprocess.run(
        ["go", "run", "./cmd/neurovessel", "migrate", "up", "--db", url],
        cwd=_repo_root(),
        check=False,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    if completed.returncode != 0:
        raise RuntimeError("템플릿 마이그레이션에 실패했다")
    return _TEMPLATE


@pytest.fixture
def db_url(template_name: str) -> Iterator[str]:
    """db_url 은 템플릿을 복제한 시험 데이터베이스 주소다. 비밀번호를 포함한다."""
    admin = _admin_url()
    name = "nv_py_" + uuid.uuid4().hex[:12]
    with psycopg.connect(admin, autocommit=True) as admin_conn:
        admin_conn.execute(
            sql.SQL("CREATE DATABASE {} TEMPLATE {}").format(
                sql.Identifier(name),
                sql.Identifier(template_name),
            )
        )
    url = _with_db(admin, name)
    try:
        yield url
    finally:
        with psycopg.connect(admin, autocommit=True) as admin_conn:
            admin_conn.execute(
                sql.SQL("DROP DATABASE IF EXISTS {} WITH (FORCE)").format(sql.Identifier(name))
            )


@pytest.fixture
def db(db_url: str) -> Iterator[psycopg.Connection]:
    """db 는 db_url 에 붙은 연결이다. 시험이 끝나면 닫는다."""
    conn = psycopg.connect(db_url)
    try:
        yield conn
    finally:
        conn.close()
