<!--
파일: docs/ai-tasks/w03/W03-02-routing-rules.md
목적: [W03-02] 라우팅 규칙 슬라이스 (규칙 테이블·순수 평가기·거부 사유·운영 화면) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w03/README.md — 3주차 개요
  - docs/ai-tasks/w03/W03-01-viewer.md — 선행 작업
  - docs/ai-tasks/w04/W04-01-job-queue.md — 후속 작업
  - 요구사항: REQ-RTE-001 / HAZ-06 / TST-RTE-001~009
-->

# [W03-02] 라우팅 규칙 슬라이스 (규칙 테이블·순수 평가기·거부 사유·운영 화면)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w03-02-routing-rules` (최신 `master`에서 생성) |
| 주차 | 3주차 — 판독 화면·라우팅 |
| 계획 시간 | 6h |
| 선행 작업 (master 병합 필요) | [W03-01](../w03/W03-01-viewer.md) `feat/w03-01-viewer` |
| 요구사항 / 위험 / 시험 | REQ-RTE-001 / HAZ-06 / TST-RTE-001~009 |

## 목표

분석 대상이 아닌 영상(다른 부위, 해상도 부족, 소아, CTA 등)을 분석하지 않고 사유 코드를 남긴다. 규칙은 코드가 아니라 DB 행으로 관리하고, 운영자가 화면에서 새 버전을 만들면 감사 기록이 남는다. 이번 작업에서 첫 사용자 쓰기 API가 생기므로 멱등키도 완성한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0004_routing`: `routing_rule`(규칙 집합 버전), `api_idempotency`, 기본 규칙 시드 |
| 백엔드 | `routing.Evaluate`(순수 함수), `routing.Service`(규칙 조회·새 버전 저장), gateway가 수신 시 평가 → `QUEUED`/`SKIPPED`, `platform/idempotency`, `platform/audit` |
| 캐싱 | 없음 — 라우팅은 판정이므로 매번 DB에서 활성 규칙을 읽는다 (00-공통규칙 0장) |
| 통신 | `GET/PUT /api/v1/ops/routing-rules`, 이벤트 `routing.changed` |
| 프론트 | `lib/idempotency.ts`(`useIdempotentMutation`), `components/ProblemAlert`, `features/ops/RoutingRulesPage`, 판독 목록 `대상 아님` 행 + 사유 |
| 시험 | TST-RTE-001~009(규칙별 합격·불합격 표 시험), 멱등키 6종, 규칙 저장 감사, gateway stack 시험(CT 영상 → SKIPPED RT_CTA_DISABLED) |

## 도메인: 판독 흐름에서 이 작업의 위치

```mermaid
flowchart LR
    SCAN["촬영 (모사)"]
    PACS["PACS 저장"]
    ROUTE["라우팅 판정"]
    DEID["비식별"]
    SEG["혈관 분할"]
    DET["동맥류 후보"]
    AF["해부학 필터"]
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
    DET --> AF
    AF --> MEAS
    AF -.->|"제외됨 (SR에 기록)"| OUT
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
    class ROUTE,NE hl
```

PACS에서 온 모든 시리즈가 여기서 '분석 대상'과 '대상 아님'으로 갈린다. 대상 아닌 영상을 분석하면 엉뚱한 결과가 나온다 (HAZ-06).

## 와이어프레임 (UI/UX)

```
/ops/routing-rules   (운영자)
┌ 라우팅 규칙 · 현재 버전 v3 (2026-…, ops1) ─────────────── [새 버전 만들기] ┐
├────┬──────────────┬───────────────────────────────┬──────────────┬──────┤
│ 순 │ 규칙          │ 조건                           │ 실패 사유     │ 사용 │
│ 10 │ 영상 종류     │ Modality ∈ {MR, CT}            │ RT_MODALITY  │ ☑    │
│ 20 │ CTA 비활성    │ Modality = CT 이면 불합격       │ RT_CTA_DISABLED │ ☑ │
│ 30 │ TOF 기법      │ 설명 ~ (?i)tof|mra|angio       │ RT_NOT_TOF   │ ☑    │
│ …  │               │                               │              │      │
└────┴──────────────┴───────────────────────────────┴──────────────┴──────┘
판독 목록:  #14  CT  방금  ○ 분석 대상 아님 (RT_CTA_DISABLED)
```

## 개발자 흐름 (DX)

```powershell
curl.exe -s -b "$env:TEMP\o.txt" localhost:8090/api/v1/ops/routing-rules | jq '.rules[].code'
$KEY = [guid]::NewGuid()
curl.exe -s -b "$env:TEMP\o.txt" -X PUT localhost:8090/api/v1/ops/routing-rules -H "Idempotency-Key: $KEY" -d '@rules-v4.json'
worker/.venv/Scripts/python -m tools.nifti2dcm C:/nv-data/phantom/P3.nii.gz --modality CT --out C:/nv-data/dicom/P3ct
worker/.venv/Scripts/python -m tools.upload C:/nv-data/dicom/P3ct --to pacs     # → 대상 아님
```

## ERD

```mermaid
erDiagram
    routing_rule {
        bigint id PK
        int rule_set_version
        int priority
        text code
        jsonb condition
        text reason_code
        boolean active
    }
    api_idempotency {
        bigint user_id PK
        text endpoint PK
        uuid key PK
        bytea body_sha256
        text status
        int http_status
        jsonb response
    }
    job {
        bigint id PK
        bigint series_id FK
        text state
        text stage
        smallint attempts
        timestamptz run_after
        text lease_owner
        timestamptz lease_until
        bigint seg_model_id FK
        bigint det_model_id FK
        text pipeline_hash
        jsonb routing_decision "사유 코드·숫자만"
        text outcome
        text error_code
        boolean notice_pending
        text result_hash
        int version
    }
```

이번 작업에서 **새로 만드는 테이블**: `routing_rule`, `api_idempotency` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0004_routing.up.sql / .down.sql` | 규칙·멱등키, 기본 규칙 v1 | DB |
| `db/queries/{routing.sql,idempotency.sql}` | 활성 규칙, 새 버전, 멱등 레코드 | DB |
| `internal/routing/{evaluate.go,rules.go,service.go,handlers.go}` | 순수 평가기, 규칙 형식, 저장, API | 백엔드 |
| `internal/routing/evaluate_test.go` | TST-RTE-001~009 표 시험 | 시험 |
| `internal/gateway/ingest.go` | 수신 시 태그 수집 → 평가 → QUEUED/SKIPPED | 백엔드 |
| `internal/pacs/series.go` | 라우팅용 태그·슬라이스 위치 조회 | 통신 |
| `internal/platform/idempotency/{middleware.go,complete.go}` | 멱등키 (공통 개발 규칙과 같은 규약) | 백엔드 |
| `internal/platform/audit/audit.go` | 감사 기록 | 백엔드 |
| `web/src/lib/idempotency.ts · web/src/components/ProblemAlert.tsx` | 멱등 변이 훅, 오류 표시 | 프론트 |
| `web/src/features/ops/{RoutingRulesPage.tsx,api.ts}` | 규칙 화면 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 규칙 형식 (`routing_rule.condition` JSON)

| `type` | 인자 | 의미 |
|---|---|---|
| `in` | `tag`, `values[]` | 태그 값이 목록 안 |
| `not_equal` | `tag`, `value` | 같으면 불합격 (CTA 비활성용) |
| `regex_any` | `tags[]`, `pattern` | 태그 중 하나라도 정규식 일치 (RE2, 대소문자 무시는 `(?i)`) |
| `max` / `min` | `fact`, `value` | 수치 사실(`slice_spacing_mm`, `pixel_spacing_mm`, `num_slices`, `age_years`) 비교 |
| `not_duplicate` | `hours` | gateway가 미리 계산한 `duplicate_within_hours` 사실 사용 |

기본 규칙 v1 = 상세설계 7.2 표 + `RT_CTA_DISABLED`(MVP는 CTA 분석 안 함). 값이 없을 때 처리: `BodyPartExamined` 없음 → 설명 문구로 판단, `PatientAge` 없음 → 통과 + `warnings: ["AGE_MISSING"]`.

### 평가기 (순수 함수)

```go
type Facts struct { Tags map[string]string; Num map[string]float64; DuplicateWithinHours bool }
type Decision struct { Eligible bool; Reasons []string; Warnings []string; RuleSetVersion int }
func Evaluate(f Facts, rules []Rule) Decision   // 불합격 사유는 전부 모은다
```

- gateway는 태그를 **메모리에서만** 쓰고, `job.routing_decision`에는 `{eligible, reasons, warnings, rule_set_version, facts: {slice_spacing_mm, pixel_spacing_mm, num_slices}}`만 저장한다. **설명 문구·나이 원문 저장 금지.**
- 슬라이스 간격은 인스턴스 IPP를 받아 계산 (Go에도 같은 규칙: 인접 위치 차이). 단위 시험으로 Python `slice_spacing`과 같은 결과인지 고정 입력으로 비교.

### 규칙 저장 API

- `PUT /api/v1/ops/routing-rules` (OPERATOR, 멱등): 본문 `{expected_version, rules[]}` → 정규식 컴파일·형식 검사(위반 전부 `RULE_INVALID` 사유 배열) → 새 `rule_set_version` 행들 INSERT(이전 버전은 남김) → 감사 `routing.update`(before/after) → `routing.changed`.
- `expected_version` 불일치 409.

### 멱등키

1. 쓰기 요청은 `Idempotency-Key`(UUID) 필수, 없으면 400 `IDEMPOTENCY_KEY_REQUIRED`.
2. 범위 = 사용자 · `METHOD 경로 패턴` · 키. 다른 사용자의 같은 키는 별개.
3. 같은 키에 본문 SHA-256이 다르면 409 `IDEMPOTENCY_KEY_REUSED`.
4. 같은 키가 처리 중(`IN_PROGRESS`, 30초 안)이면 409 `REQUEST_IN_PROGRESS`. 30초가 지나면 버려진 것으로 보고 다시 처리.
5. 완료된 키는 저장된 상태 코드·본문을 그대로 재생. `idempotency.Complete`는 업무 쓰기와 **같은 트랜잭션**에서 기록한다.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w03/W03-02-routing-rules.md`
- `- 요구사항: REQ-RTE-001 / HAZ-06 / TST-RTE-001~009` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `internal/gateway/ingest.go` (W02-02)
  - `internal/pacs/series.go` (W02-02)
  - `db/migrations/0003_ingest.up.sql` (W02-02)
  - `internal/platform/auth/roles.go` (W01-03)
  - `web/src/features/worklist/WorklistPage.tsx` (W02-02)
- 후속 작업(W04-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 대상 아님 SR을 PACS로 보내기 (W04-02)
- CTA 분석 (V1)
- 규칙 시뮬레이션 화면 (V1)

## 수용 기준

- [ ] TST-RTE-001~008 상세설계 7.2 규칙별 합격·불합격 사례가 사유 코드까지 일치
- [ ] TST-RTE-009 여러 규칙 동시 위반 → 사유 전부 반환
- [ ] CT 팬텀 업로드 → `SKIPPED` + `RT_CTA_DISABLED`, 화면에 사유 표시 (stack)
- [ ] `routing_decision`에 SeriesDescription·PatientAge 원문 없음 (시험)
- [ ] 멱등키: 같은 키 다른 본문 409, 재전송 재생, 동시 10개 같은 키 → 1회 실행
- [ ] 규칙 변경 → 감사 1건, `routing.changed`로 다른 브라우저 화면 갱신

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
task test-stack
```

## 주의할 점

- 정규식은 Go RE2 문법이다. 화면에서 저장 전에 서버가 컴파일 검사를 한다.
- 규칙 판정 경로에서 캐시를 쓰지 않는다 — 성능 문제가 보여도 이번 작업에서는 DB를 읽는다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(routing): 상세설계 7.2 규칙 표 시험 추가
feat(routing): 순수 평가기와 규칙 형식
    └ 본문 끝: Refs: REQ-RTE-001, HAZ-06, TST-RTE-001~009
feat(db): 0004_routing 규칙·멱등키
feat(platform): 멱등키 미들웨어와 감사 기록
feat(gateway): 수신 시 라우팅 판정
feat(routing): 규칙 조회·새 버전 저장 API
feat(web): 라우팅 규칙 화면과 대상 아님 표시
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w03/W03-02-routing-rules.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w03-02-routing-rules
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W03-02] 라우팅 규칙 슬라이스 (규칙 테이블·순수 평가기·거부 사유·운영 화면)"의 PR 본문 초안을 보여줘.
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
