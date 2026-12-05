<!--
파일: docs/ai-tasks/w02/README.md
목적: 2주차 작업의 목표·순서·점검 기준을 한 곳에 둔다.
기능: 주간 목표, 작업 순서표(브랜치 포함), 주말 점검, 위험
연관:
  - docs/ai-tasks/README.md — 전체 작업 목록
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙
  - docs/ai-tasks/01-아키텍처.md — 아키텍처
  - docs/ai-tasks/w02/W02-01-geometry-phantom.md — 작업 지시문서
  - docs/ai-tasks/w02/W02-02-pacs-roundtrip.md — 작업 지시문서
-->

# 2주차 — 좌표·팬텀·PACS 왕복

| 항목 | 내용 |
|---|---|
| 기간 | 착수일 확정 후 기입 |
| 가용 시간 | 16h |
| 계획 시간 | 16h (여유 0h) |

## 이번 주 목표

좌표 규약과 정답을 아는 팬텀을 먼저 만들고, 모델 없이 PACS → AI 노드 → PACS 왕복(참조 마스크 SEG)을 완성한다.

## 작업 순서

한 작업 = 한 브랜치 = 한 PR = DB부터 화면까지. 앞 작업이 master에 병합된 뒤 다음 브랜치를 만든다.

| 순서 | 작업 | 제목 | 브랜치 | 시간 | 선행 |
|---|---|---|---|---|---|
| 1 | [W02-01](W02-01-geometry-phantom.md) | 좌표 규약·팬텀·DICOM 변환·업로드 슬라이스 | `feat/w02-01-geometry-phantom` | 7 | W01-03 |
| 2 | [W02-02](W02-02-pacs-roundtrip.md) | PACS 왕복 슬라이스 (Lua 전달·변경 감시·수신·참조 마스크 SEG 반환·실시간 판독 목록) | `feat/w02-02-pacs-roundtrip` | 9 | W02-01 |

## 주말 점검

팬텀 업로드 → 판독 목록에 실시간 등장 → `결과 도착`, pacs에서 원본 Study 아래 SEG 확인. TST-COORD-001~004 통과.

## 이번 주 위험

Orthanc 설정·Lua·`/changes` 시행착오. 왕복이 안 되면 W02-02의 SEG를 단순 마스크로 줄여서라도 왕복부터 끝낸다.
