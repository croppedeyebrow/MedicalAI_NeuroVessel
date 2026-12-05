<!--
파일: docs/ai-tasks/w01/README.md
목적: 1주차 작업의 목표·순서·점검 기준을 한 곳에 둔다.
기능: 주간 목표, 작업 순서표(브랜치 포함), 주말 점검, 위험
연관:
  - docs/ai-tasks/README.md — 전체 작업 목록
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙
  - docs/ai-tasks/01-아키텍처.md — 아키텍처
  - docs/ai-tasks/w01/W01-01-repo-bootstrap.md — 작업 지시문서
  - docs/ai-tasks/w01/W01-02-system-status.md — 작업 지시문서
  - docs/ai-tasks/w01/W01-03-login.md — 작업 지시문서
-->

# 1주차 — 기반 슬라이스: 부트스트랩·시스템 상태·로그인

| 항목 | 내용 |
|---|---|
| 기간 | 착수일 확정 후 기입 |
| 가용 시간 | 16h |
| 계획 시간 | 16h (여유 0h) |

## 이번 주 목표

빈 저장소에서 시작해, 상태 표시줄(DB·PACS·AI 노드·worker·실시간 연결)과 로그인·고지 띠까지 DB→백엔드→캐시→SSE→화면과 Python worker→DB 버스가 한 번에 도는 골격을 만든다.

## 작업 순서

한 작업 = 한 브랜치 = 한 PR = DB부터 화면까지. 앞 작업이 master에 병합된 뒤 다음 브랜치를 만든다.

| 순서 | 작업 | 제목 | 브랜치 | 시간 | 선행 |
|---|---|---|---|---|---|
| 1 | [W01-01](W01-01-repo-bootstrap.md) | 저장소 부트스트랩·개발 스택·헤더 주석 검사 | `chore/w01-01-repo-bootstrap` | 3 | — |
| 2 | [W01-02](W01-02-system-status.md) | 시스템 상태 슬라이스 (DB·트랜잭션·HTTP·SSE·캐시 골격·Orthanc·worker 상태 표시줄) | `feat/w01-02-system-status` | 7 | W01-01 |
| 3 | [W01-03](W01-03-login.md) | 로그인 슬라이스 (사용자·세션·역할·로그인 화면·보조 고지 띠) | `feat/w01-03-login` | 6 | W01-02 |

## 주말 점검

네 역할로 로그인 → 고지 띠 상시 표시, 상태 표시줄에서 worker를 끄면 25초 안에 `worker 없음`.

## 이번 주 위험

Docker Desktop에서 Orthanc 2대·PostgreSQL이 메모리 부족으로 흔들리면 시간이 샌다. 첫날 00-초기설정-명령 2·10단계부터 확인한다.
