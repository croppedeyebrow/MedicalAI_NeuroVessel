#!/usr/bin/env python3
"""
파일: scripts/check_headers.py
목적: 파일 맨 위 헤더 주석이 00-공통규칙 6장을 지키는지 CI에서 검사한다.
기능:
  - normalize: 윈도우 경로 구분자를 / 로 바꿔 비교 기준을 하나로 만든다
  - is_target: git 이 아는 파일 중 검사 대상 선별 (확장자·제외 목록)
  - extract_header: 앞 60줄에서 맨 위 주석 블록만 뽑아 주석 기호를 제거
  - parse_header: 네 키(파일·목적·기능·연관)와 이어지는 줄을 묶음
  - needs_instruction_doc: 지시문서·요구사항 줄 필수 여부
  - check_text: 키 존재, 파일 경로, 지시문서, 요구사항, 연관 경로 존재
  - check_json_text: deploy/orthanc·ml/configs JSON 의 최상위 _meta 검사
  - main: 실패 파일별 이유를 출력하고 종료 코드 1
연관:
  - docs/ai-tasks/00-공통규칙.md — 6장 주석 규칙
  - scripts/test_check_headers.py — 이 검사기의 시험
  - Taskfile.yml — task check-headers / task lint
  - .github/workflows/ci.yml — headers job
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
"""

from __future__ import annotations

import json
import re
import subprocess
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent

KEYS = ("파일", "목적", "기능", "연관")

CHECK_EXTS = {
    ".go", ".sql", ".py", ".ts", ".tsx", ".yaml", ".yml", ".ps1", ".md", ".lua", ".toml",
}
CHECK_NAMES = {"Dockerfile", ".editorconfig", ".env.example"}

OURS_JSON_DIRS = ("deploy/orthanc/", "ml/configs/")

EXCLUDE_DIRS = (
    "internal/platform/db/gen/",
    "web/node_modules/",
    "web/dist/",
    "worker/.venv/",
    "ml/.venv/",
)
EXCLUDE_FILES = {"go.sum", "web/package-lock.json", "web/src/vite-env.d.ts"}

EXEMPT_ROOT_DOCS = {"CLAUDE.md", "README.md"}

PATH_EXTS = {
    "go", "sql", "py", "ts", "tsx", "js", "jsx", "mjs", "cjs", "json", "yaml", "yml",
    "ps1", "md", "css", "html", "svg", "png", "jpg", "mod", "sum", "example", "toml",
    "tmpl", "txt", "lua",
}
PATH_NAMES = {"Dockerfile"}

_PATH_TOKEN = re.compile(r"(?<![\w./\\*-])((?:[\w.@-]+/)*[\w.@-]+\.[A-Za-z0-9]+)")
_KEY_LINE = re.compile(r"^(파일|목적|기능|연관)\s*[:：]\s*(.*)$")
_REQ_VALUE = re.compile(r"없음\s*\(|REQ-|HAZ-|TST-")

_BLOCKS = (("/*", "*/"), ("<!--", "-->"), ('"""', '"""'), ("'''", "'''"))
_LINE_MARKS = ("#!", "#", "//", "--")


def normalize(path: str) -> str:
    """normalize 는 윈도우 경로 구분자를 / 로 바꾼다.

    호출: is_target, check_text, main. 로컬과 CI가 같은 문자열로 비교하게 한다.
    """
    return path.replace("\\", "/")


def _excluded(rel_path: str) -> bool:
    """_excluded 는 생성물·가상환경·린트 캐시 경로인지 판정한다."""
    if ".ruff_cache/" in rel_path or rel_path.startswith(".ruff_cache"):
        return True
    return any(rel_path.startswith(d) for d in EXCLUDE_DIRS)


def is_target(rel_path: str) -> bool:
    """is_target 은 저장소 루트 기준 경로가 헤더 검사 대상인지 판정한다.

    호출: main, scripts/test_check_headers.py.
    JSON 은 deploy/orthanc 와 ml/configs 만 검사한다. requirements*.txt 도 대상이다.
    """
    rel_path = normalize(rel_path)
    if _excluded(rel_path):
        return False
    if rel_path in EXCLUDE_FILES:
        return False
    name = rel_path.rsplit("/", 1)[-1]
    if name in CHECK_NAMES:
        return True
    if re.fullmatch(r"requirements.*\.txt", name):
        return True
    if re.fullmatch(r"compose.*\.ya?ml", name):
        return True
    suffix = Path(name).suffix
    if suffix == ".json":
        return rel_path.startswith(OURS_JSON_DIRS)
    return suffix in CHECK_EXTS


def _strip_marks(line: str) -> str:
    """_strip_marks 는 한 줄에서 주석 기호와 앞 공백을 벗겨 본문만 남긴다."""
    s = line.strip()
    for mark in ("<!--", "-->", "/*", "*/", '"""', "'''"):
        if s.startswith(mark):
            s = s[len(mark):]
        if s.endswith(mark):
            s = s[: -len(mark)]
    s = s.strip()
    for mark in _LINE_MARKS:
        if s.startswith(mark):
            s = s[len(mark):]
            break
    if s.startswith("*") and not s.startswith("*/"):
        s = s[1:]
    return s.rstrip()


def extract_header(text: str, max_lines: int = 60) -> list[str]:
    """extract_header 는 앞 max_lines 줄에서 맨 위 주석 블록만 뽑아 본문 줄 목록으로 돌려준다.

    호출: check_text. 주석이 아닌 줄이나 블록 밖의 빈 줄을 만나면 멈춘다.
    """
    out: list[str] = []
    closing: str | None = None
    for raw in text.splitlines()[:max_lines]:
        s = raw.strip()
        if closing is not None:
            if closing in s:
                out.append(_strip_marks(s.split(closing, 1)[0]))
                closing = None
            else:
                out.append(_strip_marks(s))
            continue
        if not s:
            if out:
                break
            continue
        opened = None
        for start, end in _BLOCKS:
            if s.startswith(start):
                rest = s[len(start):]
                if end in rest:
                    out.append(_strip_marks(rest.split(end, 1)[0]))
                else:
                    out.append(_strip_marks(rest))
                    opened = end
                break
        if opened is not None:
            closing = opened
            continue
        if any(s.startswith(m) for m in _LINE_MARKS):
            out.append(_strip_marks(s))
            continue
        break
    return [ln for ln in out if ln.strip()] if out else []


def parse_header(lines: list[str]) -> dict[str, list[str]]:
    """parse_header 는 헤더 줄 목록을 키별 값 목록으로 묶는다.

    호출: check_text. 여러 줄 값은 다음 키가 나오기 전까지 모은다.
    """
    data: dict[str, list[str]] = {}
    current: str | None = None
    for ln in lines:
        matched = _KEY_LINE.match(ln.strip())
        if matched:
            current = matched.group(1)
            rest = matched.group(2).strip()
            data[current] = [rest] if rest else []
        elif current is not None and ln.strip():
            data[current].append(ln.strip())
    return data


def extract_paths(line: str) -> list[str]:
    """extract_paths 는 연관 한 줄에서 저장소 경로로 보이는 토큰만 뽑는다.

    호출: check_text, check_json_text. 엠 대시 앞부분만 경로로 본다.
    """
    line = line.split("—", 1)[0]
    found: list[str] = []
    for token in _PATH_TOKEN.findall(line):
        if "*" in token:
            continue
        ext = token.rsplit(".", 1)[-1].lower()
        if ext in PATH_EXTS:
            found.append(token)
    for name in PATH_NAMES:
        if re.search(rf"(?<![\w./-]){name}(?![\w./-])", line):
            found.append(name)
    return found


def needs_instruction_doc(rel_path: str) -> bool:
    """needs_instruction_doc 은 지시문서·요구사항 줄이 필요한지 판정한다.

    예외는 루트 CLAUDE.md·README.md 와 docs/ 아래 문서뿐이다. .github/ 는 예외가 아니다.
    """
    rel_path = normalize(rel_path)
    if rel_path in EXEMPT_ROOT_DOCS:
        return False
    if rel_path.startswith("docs/") and rel_path.endswith(".md"):
        return False
    return True


def _requirement_reasons(related: list[str], label: str) -> list[str]:
    """_requirement_reasons 는 요구사항 줄의 존재와 값 형식을 검사한다."""
    lines = [ln for ln in related if re.search(r"요구사항\s*[:：]", ln)]
    if not lines:
        return [f"{label} `요구사항:` 줄이 없다"]
    if not _REQ_VALUE.search(" ".join(lines)):
        return [f"{label} `요구사항:` 값이 `없음 (...)` 또는 REQ-/HAZ-/TST- 번호를 포함하지 않는다"]
    return []


def _related_path_reasons(related: list[str], exists, label: str) -> list[str]:
    """_related_path_reasons 는 연관에 적힌 경로가 실제로 있는지 검사한다. (예정 W) 는 건너뛴다."""
    reasons: list[str] = []
    for ln in related:
        if "(예정 W" in ln:
            continue
        for path in extract_paths(ln):
            if not exists(path):
                reasons.append(f"{label} `연관:`의 경로가 없다: {path}  ← {ln.strip()}")
    return reasons


def check_text(rel_path: str, text: str, exists) -> list[str]:
    """check_text 는 파일 본문을 받아 헤더 규칙 위반 이유 목록을 돌려준다.

    호출: main, scripts/test_check_headers.py. exists 는 시험에서 바꿔 끼운다.
    """
    rel_path = normalize(rel_path)
    lines = extract_header(text)
    if not lines:
        return ["맨 위에 헤더 주석이 없다 (00-공통규칙 6장)"]

    header = parse_header(lines)
    reasons: list[str] = []
    missing = [k for k in KEYS if k not in header]
    if missing:
        reasons.append("헤더 키 없음: " + ", ".join(missing))

    if "파일" in header:
        value = " ".join(header["파일"]).strip()
        if not value:
            reasons.append("`파일:` 값이 비어 있다")
        elif normalize(value) != rel_path:
            reasons.append(f"`파일:` 값이 실제 경로와 다르다: '{value}' ≠ '{rel_path}'")

    for key in ("목적", "기능", "연관"):
        if key in header and not "".join(header[key]).strip():
            reasons.append(f"`{key}:` 값이 비어 있다")

    related = header.get("연관", [])
    if related and needs_instruction_doc(rel_path):
        if not any(re.search(r"지시문서\s*[:：]", ln) for ln in related):
            reasons.append("`연관:`에 `지시문서:` 줄이 없다")
        reasons.extend(_requirement_reasons(related, "`연관:`에"))
    reasons.extend(_related_path_reasons(related, exists, ""))
    return reasons


def check_json_text(rel_path: str, text: str, exists) -> list[str]:
    """check_json_text 는 우리 형식 JSON 의 최상위 _meta 가 같은 네 키를 갖췄는지 검사한다.

    호출: main, scripts/test_check_headers.py.
    """
    rel_path = normalize(rel_path)
    try:
        data = json.loads(text)
    except json.JSONDecodeError as err:
        return [f"JSON 파싱 실패: {err}"]
    if not isinstance(data, dict) or not isinstance(data.get("_meta"), dict):
        return ["최상위 `_meta` 객체가 없다 (00-공통규칙 6장 JSON 규칙)"]

    meta = data["_meta"]
    reasons: list[str] = []
    missing = [k for k in KEYS if k not in meta]
    if missing:
        reasons.append("_meta 키 없음: " + ", ".join(missing))

    if "파일" in meta and normalize(str(meta["파일"]).strip()) != rel_path:
        reasons.append(f"_meta `파일:` 값이 실제 경로와 다르다: '{meta['파일']}' ≠ '{rel_path}'")

    related: list[str] = []
    for key in ("목적", "기능", "연관"):
        if key not in meta:
            continue
        value = meta[key]
        flat = [str(v) for v in (value if isinstance(value, list) else [value])]
        if not "".join(flat).strip():
            reasons.append(f"_meta `{key}:` 값이 비어 있다")
        if key == "연관":
            related = flat

    if related and needs_instruction_doc(rel_path):
        if not any(re.search(r"지시문서\s*[:：]", ln) for ln in related):
            reasons.append("_meta `연관:`에 `지시문서:` 줄이 없다")
        reasons.extend(_requirement_reasons(related, "_meta `연관:`에"))
    reasons.extend(_related_path_reasons(related, exists, "_meta"))
    return reasons


def git_files(repo_root: Path) -> list[str]:
    """git_files 는 git 이 아는 파일(추적 중 + 무시되지 않은 새 파일) 목록을 돌려준다.

    호출: main. 커밋 전에도 검사가 돌도록 --others 를 함께 쓴다.
    """
    completed = subprocess.run(
        ["git", "ls-files", "--cached", "--others", "--exclude-standard"],
        cwd=repo_root, capture_output=True, check=True,
    )
    # git 은 UTF-8 로 경로를 낸다. text=True 는 윈도우 cp949 로 읽어 한글 경로에서 죽는다.
    text = completed.stdout.decode("utf-8")
    return sorted({normalize(line.strip()) for line in text.splitlines() if line.strip()})


def main(argv: list[str] | None = None) -> int:
    """main 은 저장소 전체를 검사하고 실패 파일별 이유를 출력한다. 실패가 있으면 1을 돌려준다.

    호출: CI headers job, task check-headers, task lint.
    """
    argv = sys.argv[1:] if argv is None else argv
    repo_root = Path(argv[0]).resolve() if argv else REPO_ROOT

    def exists(path: str) -> bool:
        return (repo_root / path).exists()

    failures: dict[str, list[str]] = {}
    checked = 0
    for rel_path in git_files(repo_root):
        if not is_target(rel_path):
            continue
        full = repo_root / rel_path
        if not full.is_file():
            continue
        try:
            text = full.read_text(encoding="utf-8")
        except UnicodeDecodeError:
            continue
        checked += 1
        if rel_path.endswith(".json"):
            reasons = check_json_text(rel_path, text, exists)
        else:
            reasons = check_text(rel_path, text, exists)
        if reasons:
            failures[rel_path] = reasons

    for rel_path in sorted(failures):
        print(f"FAIL {rel_path}")
        for reason in failures[rel_path]:
            print(f"     - {reason}")
    print(f"헤더 검사: 대상 {checked}개, 실패 {len(failures)}개")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
