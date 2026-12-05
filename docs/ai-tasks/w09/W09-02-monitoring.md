<!--
파일: docs/ai-tasks/w09/W09-02-monitoring.md
목적: [W09-02] 검토 기반 모니터링 슬라이스 (주간 지표·기준선 이탈 알림·연구 화면) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w09/README.md — 9주차 개요
  - docs/ai-tasks/w09/W09-01-model-gate.md — 선행 작업
  - docs/ai-tasks/w10/W10-01-3d-view.md — 후속 작업
  - 요구사항: REQ-MDL-001(변경 후 감시) / HAZ-09, HAZ-10 / TST-MON-001~002
-->

# [W09-02] 검토 기반 모니터링 슬라이스 (주간 지표·기준선 이탈 알림·연구 화면)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w09-02-monitoring` (최신 `master`에서 생성) |
| 주차 | 9주차 — 모델 변경 게이트·모니터링 |
| 계획 시간 | 5h |
| 선행 작업 (master 병합 필요) | [W09-01](../w09/W09-01-model-gate.md) `feat/w09-01-model-gate` |
| 요구사항 / 위험 / 시험 | REQ-MDL-001(변경 후 감시) / HAZ-09, HAZ-10 / TST-MON-001~002 |

## 목표

판독의 검토 기록(수정·기각 비율, 판독의 추가 병변 수, 미검토·짧은 검토)을 주간으로 모아, 직전 4주 기준선에서 벗어나면 알린다. 모델 변경 후 실제 사용에서 성능이 떨어지는 신호를 잡는다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0014_monitor`: `monitor_alert`, 뷰 `v_weekly_review_metrics` |
| 백엔드 | Go `monitor.Service`(gateway 안 1시간 주기 집계·이탈 판정), `GET /api/v1/research/monitor` |
| 캐싱 | `monitor:summary` 60초, `review.changed`·`monitor.alert`로 무효화 |
| 통신 | 이벤트 `monitor.alert {metric, week}` |
| 프론트 | `features/research/MonitorPage`(주간 표·SVG 추세선·모델 판 표시선), `StatusBar` 알림 배지(OPERATOR·RESEARCHER) |
| 시험 | TST-MON-001(합성 검토 데이터로 기준선 +2σ 이탈 → 알림 1건, 같은 주 중복 없음), TST-MON-002(기준선 4주 미만 → 판정 보류), 집계 SQL 단위 시험 |

## 도메인: 판독 흐름에서 이 작업의 위치

```mermaid
flowchart LR
    SCAN["촬영 (모사)"]
    PACS["PACS 저장"]
    ROUTE["라우팅 판정"]
    DEID["비식별"]
    SEG["혈관 분할"]
    DET["동맥류 후보"]
    MEAS["크기·위치"]
    OUT["SEG·SR 생성"]
    SEND["PACS 반환"]
    READ["판독 화면"]
    REV["확정·수정·기각"]
    MON["성능 모니터링"]
    GATE["모델 변경 게이트"]
    NE["대상 아님 SR"]
    FAIL["분석 실패 SR"]
    SCAN --> PACS
    PACS --> ROUTE
    ROUTE --> DEID
    DEID --> SEG
    SEG --> DET
    DET --> MEAS
    MEAS --> OUT
    OUT --> SEND
    SEND --> READ
    READ --> REV
    REV --> MON
    MON --> GATE
    GATE -.->|"새 모델"| SEG
    ROUTE -.->|"대상 아님"| NE
    DEID -.->|"실패"| FAIL
    SEG -.->|"실패"| FAIL
    NE -.-> SEND
    FAIL -.-> SEND
    classDef hl fill:#ffd54f,stroke:#e65100,stroke-width:2px,color:#000
    class MON,REV hl
```

성능 모니터링. 평가셋 성능(W08-01)과 별개로, 실제 판독의가 AI 결과를 얼마나 고치는지를 본다.

## 와이어프레임 (UI/UX)

```
/research/monitor
┌ 주간 검토 지표 ───────────────────────────────────────────────────────┐
│ 주        │ 검토 수 │ 수정 % │ 기각 % │ 추가 병변 │ 미검토 % │ 모델    │
│ 2027-W06  │ 31     │ 9.7    │ 22.6   │ 3        │ 6.5      │ det 1.0 │
│ 2027-W07  │ 28     │ 10.7   │ 35.7 ⚠ │ 6 ⚠      │ 7.1      │ det 1.1 │
│ [추세 SVG: 기각 % — 기준선 띠(±2σ) — 모델 변경 세로선]                  │
├ 알림 ────────────────────────────────────────────────────────────────┤
│ ⚠ 2027-W07 기각 비율 기준선 이탈 (모델 det 1.1.0 활성화 후) [확인]      │
```

## 개발자 흐름 (DX)

```powershell
go run ./cmd/neurovessel monitor run-once      # 개발용 즉시 집계
curl.exe -s -b "$env:TEMP\s.txt" localhost:8090/api/v1/research/monitor | jq '.weeks[-1]'
```

## ERD

```mermaid
erDiagram
    review ||--|{ review_revision : "개정"
    monitor_alert {
        bigint id PK
        text metric
        text week
        float8 value
        float8 baseline
        text status
        timestamptz at
    }
    review {
        bigint id PK
        bigint job_id FK UK
        text status "UNREVIEWED|IN_PROGRESS|SIGNED"
        int current_rev
        bigint signed_by FK
        timestamptz signed_at
        int open_ms
    }
    review_revision {
        bigint id PK
        bigint review_id FK
        int rev_no
        bigint author_id FK
        jsonb decisions
        jsonb added_lesions
        timestamptz created_at
    }
```

이번 작업에서 **새로 만드는 테이블**: `monitor_alert` (+ 뷰 `v_weekly_review_metrics`) (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0014_monitor.up.sql / .down.sql` | 알림 표·주간 뷰 | DB |
| `db/queries/monitor.sql` | 주간 집계·알림 | DB |
| `internal/monitor/{service.go,baseline.go,handlers.go}` | 집계·이탈 판정(순수 함수)·API | 백엔드 |
| `cmd/neurovessel/gateway.go · cmd/neurovessel/monitor.go` | 주기 실행, `monitor run-once` | 백엔드 |
| `internal/monitor/baseline_test.go · service_test.go` | TST-MON-001~002 | 시험 |
| `web/src/features/research/{MonitorPage.tsx,TrendChart.tsx}` | 모니터링 화면 | 프론트 |
| `web/src/components/StatusBar.tsx` | 알림 배지 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 지표 (주 = ISO 주, Asia/Seoul)

| 지표 | 정의 |
|---|---|
| 수정 % / 기각 % | 서명된 검토의 마지막 개정에서 MODIFY·REJECT 결정 / 전체 후보 |
| 추가 병변 수 | 마지막 개정의 `added_lesions` 개수 합 (놓침 신호) |
| 미검토 % | 결과 도착 후 7일 넘게 `UNREVIEWED`인 작업 비율 |
| 짧은 검토 % | `open_ms` < 10초인 서명 비율 (자동화 편향 신호, HAZ-10) |

- 이탈: 직전 4주 평균 ± 2σ 밖 (기획서 18장). 4주 미만이면 판정 보류(`status=INSUFFICIENT`).
- 같은 주·지표 알림은 1건 (`UNIQUE(metric, week)`).
- 판정 함수 `baseline.Evaluate(series []float64, current float64) Result`는 순수 함수.

### 화면

- 추세는 SVG 직접. 모델 활성화 시점(`model_deployment`)을 세로선으로.
- 알림 [확인]은 OPERATOR (감사 기록), 알림 상태 `OPEN → ACKED`.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w09/W09-02-monitoring.md`
- `- 요구사항: REQ-MDL-001(변경 후 감시) / HAZ-09, HAZ-10 / TST-MON-001~002` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/migrations/0012_review.up.sql` (W08-02)
  - `internal/review/service.go` (W08-02)
  - `db/migrations/0013_deployment.up.sql` (W09-01)
  - `web/src/components/StatusBar.tsx` (W01-02)
  - `web/src/features/research/EvalsPage.tsx` (W08-01)
- 후속 작업(W10-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 외부 알림(메일·메신저) (범위 밖)
- 자동 롤백 (사람이 결정)

## 수용 기준

- [ ] TST-MON-001 합성 데이터에서 기각 % 급증 주 → 알림 1건, 다시 집계해도 1건
- [ ] TST-MON-002 기준선 4주 미만 → 판정 보류
- [ ] 짧은 검토 % 계산이 `open_ms` 기준과 일치
- [ ] 화면: 알림 발생 → 상태 표시줄 배지·모니터 화면 실시간

## 확인 명령

```powershell
task gen lint test test-web check-headers
```

## 주의할 점

- 시연용 데이터가 적어 실제로는 알림이 거의 안 난다. 시험·데모는 합성 검토 데이터 생성기(`seed monitor-demo`)로.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(monitor): 기준선 이탈·판정 보류 시험 추가
feat(db): 0014 monitor_alert와 주간 뷰
feat(monitor): 주간 집계와 이탈 알림
    └ 본문 끝: Refs: REQ-MDL-001, HAZ-09, TST-MON-001
feat(web): 모니터링 화면과 알림 배지
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w09/W09-02-monitoring.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w09-02-monitoring
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W09-02] 검토 기반 모니터링 슬라이스 (주간 지표·기준선 이탈 알림·연구 화면)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 좌표·식별 정보·결과 연결 규칙 위반 없음 (해당 시 TST 통과)
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 커밋 계획대로 커밋, 위험 통제 커밋에 `Refs:` 꼬리말
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
