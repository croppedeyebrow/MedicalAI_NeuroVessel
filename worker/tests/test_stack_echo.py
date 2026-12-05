"""
파일: worker/tests/test_stack_echo.py
목적: pacs 와 ainode 가 서로 DICOM C-ECHO 에 응답하는지 증명한다.
기능:
  - test_pacs_to_ainode_echo: pacs → NVAI
  - test_ainode_to_pacs_echo: ainode → PACS
연관:
  - deploy/compose.dev.yml — 두 Orthanc 컨테이너
  - deploy/orthanc/pacs.json — 모달리티 NVAI
  - deploy/orthanc/ainode.json — 모달리티 PACS
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
"""

import pytest
import requests

PACS = "http://localhost:8042"
AINODE = "http://localhost:8043"
AUTH = ("nv", "nv")


@pytest.mark.stack
def test_pacs_to_ainode_echo():
    """pacs 가 ainode(AET NVAI)로 C-ECHO 를 보내면 HTTP 200 이어야 한다.

    대상: deploy/orthanc/pacs.json. stack 마커 — compose 가 떠 있을 때만.
    """
    response = requests.post(f"{PACS}/modalities/NVAI/echo", json={}, auth=AUTH, timeout=30)
    assert response.status_code == 200


@pytest.mark.stack
def test_ainode_to_pacs_echo():
    """ainode 가 pacs(AET PACS)로 C-ECHO 를 보내면 HTTP 200 이어야 한다.

    대상: deploy/orthanc/ainode.json. stack 마커 — compose 가 떠 있을 때만.
    """
    response = requests.post(f"{AINODE}/modalities/PACS/echo", json={}, auth=AUTH, timeout=30)
    assert response.status_code == 200
