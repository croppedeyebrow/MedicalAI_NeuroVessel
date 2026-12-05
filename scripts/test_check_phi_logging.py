"""
파일: scripts/test_check_phi_logging.py
목적: 식별 정보 출력 검사기가 로그 호출 안의 DICOM 태그 이름을 잡는지 증명한다.
기능:
  - Python 속성·문자열·태그 번호·print·log_event
  - Go slog 호출
  - 로그가 아닌 코드와 deid 경로도 빠지지 않음
연관:
  - scripts/check_phi_logging.py — 시험 대상
  - docs/ai-tasks/00-공통규칙.md — 3-6 식별 정보
  - .github/workflows/ci.yml — headers job
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import check_phi_logging as phi  # noqa: E402


def test_patientname_속성_로그는_실패한다():
    """log.info(ds.PatientName) 샘플은 실패해야 한다 (W01-01 수용 기준)."""
    hits = phi.python_findings("log.info(ds.PatientName)\n")
    assert hits


def test_문자열_태그와_print_와_태그번호도_실패한다():
    """문자열 태그 이름, print, DICOM 태그 번호도 로그 인자로 쓰면 실패한다."""
    assert phi.python_findings('print(ds.PatientID)\n')
    assert phi.python_findings('logging.warning("AccessionNumber=%s", x)\n')
    assert phi.python_findings("logger.error(ds[0x00100010])\n")
    assert phi.python_findings("log_event('read', name=ds.ReferringPhysicianName)\n")


def test_식별정보가_없는_로그는_통과한다():
    """내부 ID 만 남기는 로그는 통과한다."""
    assert phi.python_findings('log.info("job started", extra={"job_id": job_id})\n') == []


def test_로그가_아닌_코드의_태그_이름은_통과한다():
    """로그 호출이 아니면 태그 이름이 있어도 실패하지 않는다."""
    src = "name = ds.PatientName\nvalue = ds[0x00100010]\n"
    assert phi.python_findings(src) == []


def test_go_slog_호출은_실패하고_다른_출력은_통과한다():
    """Go 는 slog 호출 안에 태그 이름이 있을 때만 실패한다."""
    assert phi.go_findings('slog.Info("loaded", "name", patient.PatientName)\n')
    multiline = 'slog.Info(\n    "tag",\n    "PatientBirthDate",\n)\n'
    assert phi.go_findings(multiline)
    assert phi.go_findings('fmt.Println("PatientName")\n') == []


def test_deid_경로도_검사_대상이다():
    """비식별 코드도 로그에 값을 쓰면 안 되므로 검사에서 빼지 않는다."""
    assert phi.is_scanned("worker/nvworker/deid/profile.py") is True
    assert phi.is_scanned("worker/.venv/lib/x.py") is False
