<!--
파일: deploy/orthanc/README.md
목적: 개발용 Orthanc 두 대(pacs, ainode)의 이미지 태그와 설정을 읽는 방식을 적는다.
기능: 고정 태그, JSON 마운트 경로, DICOMweb 플러그인, 개발 계정, _meta 키
연관:
  - deploy/compose.dev.yml — 서비스 pacs·ainode
  - deploy/orthanc/pacs.json — PACS 설정
  - deploy/orthanc/ainode.json — AI 노드 설정
  - worker/tests/test_stack_echo.py — C-ECHO 양방향
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
-->

# Orthanc 개발 설정

이미지 태그는 `orthancteam/orthanc:26.11.1` 로 고정한다. `latest` 는 쓰지 않는다.

설정 방식은 파일 마운트다. 이미지 엔트리포인트(`26.11.1`)는 `/etc/orthanc/*.json` 과 `ORTHANC__*`·`*_PLUGIN_ENABLED` 환경변수를 읽어 `/tmp/orthanc.json` 을 만든 뒤 Orthanc 를 띄운다. compose 는 각 설정을 `/etc/orthanc/orthanc.json` 에 읽기 전용으로 붙인다. 기동 인자는 이미지 기본값(`/tmp/orthanc.json`)을 그대로 쓴다. 저장소는 이름 있는 볼륨(`nv-pacs`, `nv-ainode`)에 둔다.

이 이미지에는 curl 이 없고 Python 3 이 있다. healthcheck 는 `python3` 로 `GET /system` 에 개발 계정을 붙여 확인한다.

| | pacs | ainode |
|---|---|---|
| 컨테이너 | `pacs` | `ainode` |
| 호스트 포트 | HTTP 8042, DICOM 4242 | HTTP 8043, DICOM 4242(컨테이너) |
| Name | `NV-PACS` | `NV-AINODE` |
| AET | `PACS` | `NVAI` |
| 상대 모달리티 | `NVAI` → `ainode:4242` | `PACS` → `pacs:4242` |
| DICOMweb | 켬 (`DICOM_WEB_PLUGIN_ENABLED=true`) | 끔 |

개발 계정은 `nv` / `nv` 다. 공개 저장소의 로컬 전용 값이며 `.env.example` 과 같다.

`_meta` 는 헤더 주석 대신 넣은 키다. Orthanc 가 이 키 때문에 기동에 실패하면 헤더를 이 README 로 옮기고 JSON 에서는 뺀다.
