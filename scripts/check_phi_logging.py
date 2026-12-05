#!/usr/bin/env python3
"""
파일: scripts/check_phi_logging.py
목적: 로그·print 호출 인자에 DICOM 식별 태그 이름이나 태그 번호가 들어가면 CI에서 실패시킨다.
기능:
  - python_findings: logging·log·logger·log_event·print 의 인자 검사
  - go_findings: slog 호출 검사
  - is_scanned: 가상환경은 빼고 deid 코드는 빼지 않음
  - main: 저장소의 Python·Go 파일을 검사하고 종료 코드 1
연관:
  - scripts/test_check_phi_logging.py — 이 검사기의 시험
  - docs/ai-tasks/00-공통규칙.md — 3-6 식별 정보
  - Taskfile.yml — task lint 가 실행
  - .github/workflows/ci.yml — headers job
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
"""

from __future__ import annotations

import ast
import re
import subprocess
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent

PHI_NAMES = (
    "PatientName",
    "PatientID",
    "PatientBirthDate",
    "OtherPatientIDs",
    "AccessionNumber",
    "InstitutionName",
    "ReferringPhysicianName",
)
PHI_INTS = {
    0x00100010,
    0x00100020,
    0x00100030,
    0x00101000,
    0x00080050,
    0x00080080,
    0x00080090,
}
_PHI_RE = re.compile(
    r"\b(?:" + "|".join(PHI_NAMES) + r")\b"
    r"|0x00100010|0x00100020|0x00100030|0x00101000|0x00080050|0x00080080|0x00080090",
    re.IGNORECASE,
)
_LOG_ROOTS = {"logging", "log", "logger"}


def is_scanned(rel_path: str) -> bool:
    """is_scanned 는 그 경로를 식별 정보 검사에 넣을지 판정한다.

    호출: main, scripts/test_check_phi_logging.py.
    worker/nvworker/deid 도 검사한다. 가상환경과 캐시만 뺀다.
    """
    rel_path = rel_path.replace("\\", "/")
    if rel_path.startswith(("worker/.venv/", "ml/.venv/", "web/node_modules/")):
        return False
    if ".ruff_cache/" in rel_path:
        return False
    return rel_path.endswith((".py", ".go"))


def _root_name(node: ast.AST) -> str | None:
    """_root_name 은 호출 함수의 맨 왼쪽 이름(log, logger, logging)을 돌려준다."""
    if isinstance(node, ast.Attribute):
        return _root_name(node.value)
    if isinstance(node, ast.Name):
        return node.id
    if isinstance(node, ast.Call):
        return _root_name(node.func)
    return None


def _is_log_call(func: ast.AST) -> bool:
    """_is_log_call 은 print·log_event·logging/log/logger 호출인지 판정한다."""
    if isinstance(func, ast.Name) and func.id in {"print", "log_event"}:
        return True
    return _root_name(func) in _LOG_ROOTS


def _contains_phi(node: ast.AST) -> bool:
    """_contains_phi 는 식 안에 식별 태그 이름·번호가 있는지 본다."""
    for child in ast.walk(node):
        if isinstance(child, ast.Attribute) and child.attr in PHI_NAMES:
            return True
        if isinstance(child, ast.Constant):
            if isinstance(child.value, str) and _PHI_RE.search(child.value):
                return True
            if isinstance(child.value, int) and child.value in PHI_INTS:
                return True
    return False


def python_findings(text: str) -> list[str]:
    """python_findings 는 Python 소스에서 식별 정보가 들어간 로그 호출을 찾아 돌려준다.

    호출: main, scripts/test_check_phi_logging.py. 문법 오류면 그 사실을 이유로 돌려준다.
    """
    try:
        tree = ast.parse(text)
    except SyntaxError as err:
        return [f"Python 파싱 실패: {err}"]
    hits: list[str] = []
    for node in ast.walk(tree):
        if isinstance(node, ast.Call) and _is_log_call(node.func):
            args = list(node.args) + [kw.value for kw in node.keywords]
            if any(_contains_phi(arg) for arg in args):
                hits.append(f"줄 {getattr(node, 'lineno', '?')}: 로그 호출에 식별 태그가 있다")
    return hits


def go_findings(text: str) -> list[str]:
    """go_findings 는 Go 소스의 slog 호출에 식별 태그 이름이 있으면 이유를 돌려준다.

    호출: main, scripts/test_check_phi_logging.py. 호출이 여러 줄이면 괄호가 닫힐 때까지 본다.
    """
    lines = text.splitlines()
    hits: list[str] = []
    index = 0
    while index < len(lines):
        if "slog." not in lines[index]:
            index += 1
            continue
        chunk = [lines[index]]
        balance = lines[index].count("(") - lines[index].count(")")
        end = index
        while balance > 0 and end + 1 < len(lines):
            end += 1
            chunk.append(lines[end])
            balance += lines[end].count("(") - lines[end].count(")")
        if _PHI_RE.search("\n".join(chunk)):
            hits.append(f"줄 {index + 1}: slog 호출에 식별 태그가 있다")
        index = end + 1
    return hits


def _git_files(repo_root: Path) -> list[str]:
    """_git_files 는 추적 중인 파일과 아직 커밋하지 않은 새 파일을 돌려준다."""
    completed = subprocess.run(
        ["git", "ls-files", "--cached", "--others", "--exclude-standard"],
        cwd=repo_root, capture_output=True, check=True,
    )
    # git 은 UTF-8 로 경로를 낸다. text=True 는 윈도우 cp949 로 읽어 한글 경로에서 죽는다.
    text = completed.stdout.decode("utf-8")
    return sorted({line.strip().replace("\\", "/") for line in text.splitlines() if line.strip()})


def main(argv: list[str] | None = None) -> int:
    """main 은 저장소의 Python·Go 파일을 검사한다. 실패가 있으면 1을 돌려준다.

    호출: task lint, CI headers job.
    """
    argv = sys.argv[1:] if argv is None else argv
    repo_root = Path(argv[0]).resolve() if argv else REPO_ROOT
    failures: dict[str, list[str]] = {}
    checked = 0
    for rel_path in _git_files(repo_root):
        if not is_scanned(rel_path):
            continue
        full = repo_root / rel_path
        if not full.is_file():
            continue
        try:
            text = full.read_text(encoding="utf-8")
        except UnicodeDecodeError:
            continue
        checked += 1
        hits = python_findings(text) if rel_path.endswith(".py") else go_findings(text)
        if hits:
            failures[rel_path] = hits
    for rel_path in sorted(failures):
        print(f"FAIL {rel_path}")
        for hit in failures[rel_path]:
            print(f"     - {hit}")
    print(f"식별 정보 검사: 대상 {checked}개, 실패 {len(failures)}개")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
