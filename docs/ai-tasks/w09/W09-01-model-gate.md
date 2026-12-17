<!--
파일: docs/ai-tasks/w09/W09-01-model-gate.md
목적: [W09-01] 공통 MLOps 모듈 연결 슬라이스 (모델 원장 등록·변경 게이트·롤백 — PackVision 모듈 재사용) ✚v3.0 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w09/README.md — 9주차 개요
  - docs/ai-tasks/w08/W08-02-review.md — 선행 작업
  - docs/ai-tasks/w09/W09-02-monitoring.md — 후속 작업
  - 요구사항: REQ-MDL-001, REQ-MDL-002 / HAZ-09, HAZ-13 / TST-MDL-001~005
-->

# [W09-01] 공통 MLOps 모듈 연결 슬라이스 (모델 원장 등록·변경 게이트·롤백 — PackVision 모듈 재사용) ✚v3.0

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w09-01-model-gate` (최신 `master`에서 생성) |
| 주차 | 9주차 — 공통 MLOps 모듈 연결·모니터링 ✚ |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W08-02](../w08/W08-02-review.md) `feat/w08-02-review` |
| 요구사항 / 위험 / 시험 | REQ-MDL-001, REQ-MDL-002 / HAZ-09, HAZ-13 / TST-MDL-001~005 |

## 목표

모델 원장·변경 게이트·배포·롤백을 **NeuroVessel 안에서 다시 만들지 않고 PackVision에서 만든 공통 MLOps 모듈에 연결**한다. NeuroVessel이 하는 일은 (1) 모듈 계약에 맞춘 얇은 어댑터, (2) 게이트가 부를 NeuroVessel 평가 플러그인(필터 후 민감도 하한 포함), (3) 원장 상태를 로컬 사본으로 받아 worker가 쓰게 하는 것이다. 나쁜 모델이 게이트에서 막히고, 10분 안에 되돌릴 수 있고, 모듈이 내려가도 현재 모델로 안전하게 계속 도는 것을 증명한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0013_mlops_link`: `model_version.ledger_id`, `gate_report`·`status`를 **원장 사본**으로 전환(직접 쓰기 금지 — 동기화만), ACTIVE는 `ledger_id`·게이트 합격 사본이 있어야 한다는 트리거, W06-01 개발 예외 제거 |
| 백엔드 | Go `internal/mlops/`(모듈 클라이언트 어댑터: 등록·조회·게이트 요청·배포·롤백·상태 동기화), `internal/models/{sync,activate,rollback}.go`(모듈 경유) · `ml/nvml/gate_plugin.py`(모듈 게이트가 부르는 NeuroVessel 평가기: W08-01 지표 + 필터 후 민감도) · `ml/gate/thresholds.yaml` · worker 작업 사이 모델 교체(v2.2와 같음) |
| 캐싱 | `models:list` 무효화. 모듈 응답은 판정에 캐시하지 않는다 (활성화 판단은 매번 모듈·DB) |
| 통신 | 공통 모듈 API(계약 문서대로), 동기화 후 `model.changed` 발행, 모듈 장애 시 503 `MLOPS_UNAVAILABLE` |
| 프론트 | `ops/ModelsPage`: 원장 ID, 게이트 결과 표(모듈 결과 + 기준), 활성화·롤백 확인 대화상자, 배포 이력(모듈에서 조회), 모듈 화면 링크 |
| 시험 | TST-MDL-001(나쁜 모델 → 모듈 게이트 불합격 → 활성화 422), TST-MDL-002(롤백 ≤ 10분·해시 동일), TST-MDL-003(작업 중 교체 없음), TST-MDL-004(모듈 중지 → 활성화 503, worker는 현재 ACTIVE로 계속), TST-MDL-005(어댑터 계약 시험: 모듈 시험 서버·고정 응답), 불변식 5 |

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
    class GATE,SEG,DET,AF hl
```

모델을 바꾸는 문. 게이트는 공통 모듈이 실행하고, NeuroVessel은 '무엇을 재서 어떤 기준으로 막을지'(평가 플러그인·기준값)만 제공한다. 해부학 필터 설정도 결과를 바꾸므로 같은 게이트를 거친다.

## 와이어프레임 (UI/UX)

```
/ops/models
┌ det 1.1.0 · 원장 ID mdl_7f3a… · CANDIDATE · 게이트(공통 모듈) 2027-… ─────┐
│ 기준 (thresholds.yaml)                   │ 현행 1.0.0 │ 후보 1.1.0 │ 결과│
│ 필터 후 민감도(≥3mm) 95% 하한 ≥ 현행−0.05 │ 0.76       │ 0.74 (0.73)│ ✔   │
│ 필터 후 검사당 오탐 ≤ 현행×1.2           │ 0.84       │ 0.90       │ ✔   │
│ 하위군 민감도 하락 ≤ 0.10                │            │ 3mm미만 −0.14 │ ✕ │
│ 걸러진 진짜 병변 증가 ≤ 1건              │ 1          │ 1          │ ✔   │
│ 좌표·재현성·비식별 시험                  │            │ 통과       │ ✔   │
│ 종합: 불합격                    [활성화 ✕]  [공통 모듈에서 보기 ↗]       │
├ 배포 이력 (공통 모듈) ──────────────────────────────────────────────────┤
│ 2027-… ops1 ACTIVATE det 1.0.0                  [이전 모델로 되돌리기]   │
```

## 개발자 흐름 (DX)

```powershell
# 0. 공통 모듈 문서·시험 서버 확인 (PackVision 저장소)
# 1. 후보 모델 원장 등록 + 게이트 요청
go run ./cmd/neurovessel models register --name det --semver 1.1.0 --onnx C:/nv-run/models/det-1.1.0.onnx
go run ./cmd/neurovessel models gate --name det --semver 1.1.0          # 모듈이 nvml.gate_plugin 을 호출
$KEY = [guid]::NewGuid()
curl.exe -s -b "$env:TEMP\o.txt" -X POST localhost:8090/api/v1/ops/models/7/activate -H "Idempotency-Key: $KEY" | jq   # 422
Measure-Command { curl.exe -s -b "$env:TEMP\o.txt" -X POST localhost:8090/api/v1/ops/models/rollback -H "Idempotency-Key: $([guid]::NewGuid())" -d '{"name":"det"}' }
```

## ERD

```mermaid
erDiagram
    model_version ||--o{ job : "사용 모델"
    model_version ||--o{ eval_run : "평가"
    model_version {
        bigint id PK
        text name "seg|det"
        text semver
        text onnx_sha256
        text train_manifest_sha256
        text code_git_sha
        jsonb train_config
        text ledger_id "공통 모듈 원장 ID"
        jsonb gate_report "원장 사본"
        text status "원장 사본"
        bytea signature
        text signature_key_id
    }
    eval_run {
        bigint id PK
        text kind "SEG|DET|GATE"
        bigint seg_model_id FK
        bigint det_model_id FK
        text split_version
        jsonb metrics
        text report_path
        timestamptz at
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

이번 작업에서 **새로 만드는 테이블**: (없음 — `model_version`에 원장 연결 컬럼) (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `docs/NeuroVessel/mlops-contract.md` | 공통 모듈 계약: NeuroVessel이 쓰는 기능·필드·오류 대응표 (착수 첫 단계) | DX |
| `db/migrations/0013_mlops_link.up.sql / .down.sql` | 원장 연결 컬럼, ACTIVE 제약, 개발 예외 제거 | DB |
| `db/queries/models.sql` | 원장 사본 동기화·조회 | DB |
| `internal/mlops/{client.go,types.go,errors.go,doc.go}` | 공통 모듈 어댑터 (계약 문서와 1:1) | 백엔드·통신 |
| `internal/mlops/contract_test.go` | TST-MDL-005 계약 시험 | 시험 |
| `internal/models/{sync.go,activate.go,rollback.go,handlers.go}` | 원장 동기화, 모듈 경유 활성화·롤백, API | 백엔드 |
| `internal/models/register.go` | 등록을 모듈 원장으로, 개발 예외 제거 | 백엔드 |
| `cmd/neurovessel/models.go` | `models register|gate|list` (모듈 경유) | 백엔드 |
| `ml/nvml/gate_plugin.py · ml/gate/thresholds.yaml` | NeuroVessel 평가 플러그인, 기준값 | 백엔드 |
| `worker/nvworker/models.py · worker/nvworker/runner.py` | `model.changed` 수신, 작업 사이 교체 | 백엔드 |
| `internal/models/activate_test.go · worker/tests/test_model_switch.py` | TST-MDL-001~004 | 시험 |
| `web/src/features/ops/{ModelsPage.tsx,GateTable.tsx,ConfirmDialog.tsx}` | 게이트 표·활성화·롤백 | 프론트 |
| `docs/regulatory/change-control-plan.md` | 변경관리 계획서 — 공통 모듈의 게이트로 실행 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 0. 계약부터 (코드 쓰기 전)

공통 MLOps 모듈은 PackVision(대표작 ③, P06 티켓)에서 먼저 만들어진다. 이 문서를 쓰는 시점에는 모듈의 실제 인터페이스가 정해지지 않았으므로, **착수 첫 단계에서 모듈 저장소 문서를 읽고 `docs/NeuroVessel/mlops-contract.md`를 쓴다.** 아래 표는 NeuroVessel이 모듈에 요구하는 것(공통 원칙 12장 기능 기준)이다.

| 필요 기능 | NeuroVessel이 넘기는 것 | 받는 것 |
|---|---|---|
| 모델 원장 등록 | 이름(`seg`·`det`·`anatomy_filter`), 판, ONNX·설정 파일 해시, 학습 데이터 매니페스트 해시, 코드 SHA | `ledger_id` |
| 변경 게이트 실행 | 후보·현행 `ledger_id`, 고정 평가셋 ID(봉인 분할 v1), 평가 플러그인 이름, 기준 파일 해시 | 합격 여부, 지표 행, 기준 해시 |
| 배포·롤백 | `ledger_id`, 실행자, 사유 | 새 활성 상태, 배포 이력 |
| 상태 조회 | 이름 | 활성·대기 모델, 게이트 기록 |
| 모니터링 입력 (W09-02) | 주간 지표, 점수 분포 | 드리프트 경보 |

- 모듈이 HTTP 서비스든 라이브러리든, Go 쪽은 `internal/mlops`의 인터페이스 하나로 감싼다. 모듈 형식이 바뀌어도 어댑터만 고친다.
- **모듈이 준비되지 않았거나 필요한 기능이 없으면 멈추고 사람에게 묻는다.** 대안 B는 상세설계 18장·v2.2 W09-01의 자체 게이트(`model_deployment` 테이블)다 (기획서 v3.0 리스크 표).

### 평가 플러그인 (`ml/nvml/gate_plugin.py`)

- 모듈 게이트가 호출하는 함수 하나: `evaluate(candidate_ref, current_ref, eval_set) -> {rows:[...], passed:bool}`. 내부는 W08-01 평가 함수를 그대로 쓴다 (평가용 별도 구현 금지).
- 기준(`thresholds.yaml` = 변경관리 계획서 표 — 숫자는 yaml 한 곳, 문서는 인용):

| 키 | 값 | v3.0 |
|---|---|---|
| `post_filter_sens_ge3_ci_low_min_delta` | −0.05 (필터 후 민감도 하한 ≥ 현행 점추정 − 0.05) | 필터 후 기준으로 변경 |
| `post_filter_fp_per_case_max_ratio` | 1.2 | 필터 후 기준 |
| `subgroup_sens_max_drop` | 0.10 (필터 후, 크기·위치 하위군) | |
| `excluded_true_lesions_max_increase` | 1 (걸러진 진짜 병변이 현행보다 1건 넘게 늘면 불합격) | 추가 (HAZ-13) |
| `required_tests` | `TST-COORD-*`, `TST-PERF-001`, `TST-DEID-001~005`, `TST-AF-001~005` | AF 추가 |

- **해부학 필터 설정 변경도 모델 변경으로 다룬다:** `anatomy_filter` 구성요소로 원장에 등록하고 같은 게이트를 거친다 (결과를 바꾸는 변경이므로).

### 활성화·롤백·동기화

- 활성화(OPERATOR, 멱등) → 모듈 배포 요청 → 성공 응답 후 트랜잭션: 원장 사본 갱신(`status`, `gate_report`) → 감사 → `model.changed`. 모듈 거부 → 모듈 사유를 422 사유 배열로 전달 (`MODEL_GATE_NOT_PASSED` 등).
- 롤백도 모듈 경유. 로컬에 배포 이력 테이블을 두지 않는다 (모듈이 원본, 화면은 모듈에서 조회).
- 동기화: gateway가 1분마다 모듈 상태를 읽어 원장 사본과 다르면 갱신·`model.changed`. 모듈 장애 시 사본을 그대로 두고 상태 표시줄에 '공통 MLOps 모듈 연결 끊김'.
- worker는 언제나 **로컬 사본의 ACTIVE**를 쓴다 → 모듈이 내려가도 분석은 계속, 모델 변경만 멈춤 (TST-MDL-004).
- worker 교체 규칙(작업 사이에서만, 시작 때 모델 id 고정)은 v2.2와 같다.

### TST-MDL-002 롤백 시험

모델 A로 3건 → 해시 기록 → B 활성화(시험용 게이트 통과) → 같은 3건 → 롤백 요청부터 A로 처리한 첫 작업 완료까지 ≤ 10분, 해시 = A 값.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w09/W09-01-model-gate.md`
- `- 요구사항: REQ-MDL-001, REQ-MDL-002 / HAZ-09, HAZ-13 / TST-MDL-001~005` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `internal/models/register.go` (W06-01)
  - `ml/nvml/eval_det.py` (W08-01)
  - `ml/nvml/bootstrap.py` (W08-01)
  - `worker/nvworker/models.py` (W06-02)
  - `web/src/features/ops/ModelsPage.tsx` (W06-01)
  - `db/migrations/0011_eval.up.sql` (W08-01)
  - `worker/nvworker/anatomy/filter.py` (W07-01)
- 후속 작업(W09-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 원장·게이트·배포 이력을 NeuroVessel 안에 다시 구현 (모듈이 없을 때의 대안 B는 사람이 결정)
- 자동 재학습 파이프라인
- A/B 동시 운영

## 수용 기준

- [ ] `mlops-contract.md` 작성, 계약 표의 모든 기능이 모듈에서 확인됨 (없으면 멈추고 질문한 기록)
- [ ] TST-MDL-001 일부러 나쁜 모델 → 모듈 게이트 불합격 → 활성화 422
- [ ] TST-MDL-002 롤백 10분 이내, 결과 해시 = 이전 판
- [ ] TST-MDL-003 처리 중 활성화해도 진행 중 작업의 모델 id는 시작 때 값
- [ ] TST-MDL-004 모듈 중지 → 활성화 503 `MLOPS_UNAVAILABLE`, 분석은 현재 ACTIVE로 계속, 상태 표시줄 경고
- [ ] TST-MDL-005 어댑터 계약 시험 통과
- [ ] `ledger_id` 없는 ACTIVE를 SQL로 만들려 하면 DB 오류, 불변식 5, W06-01 개발 예외 코드 없음
- [ ] 필터 설정 변경(`anatomy_filter_v2`)이 같은 게이트를 거침
- [ ] `thresholds.yaml`과 변경관리 계획서 표 일치 (시험이 비교)

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
task test-stack
```

## 주의할 점

- 모듈 기능이 모자란다고 NeuroVessel 안에 같은 것을 만들기 시작하지 않는다 — 멈추고 묻는다.
- 게이트 숫자를 코드에 박지 않는다.
- W06-01 개발 예외를 반드시 지운다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
docs: 공통 MLOps 모듈 계약 문서
test(mlops): 어댑터 계약·모듈 장애 시험 추가
feat(mlops): 공통 MLOps 모듈 어댑터
feat(db): 0013 원장 연결과 ACTIVE 제약
feat(ml): NeuroVessel 게이트 평가 플러그인 (필터 후 기준)
    └ 본문 끝: Refs: REQ-MDL-001, HAZ-09, HAZ-13, TST-MDL-001
feat(models): 모듈 경유 활성화·롤백·원장 동기화
    └ 본문 끝: Refs: REQ-MDL-002, HAZ-09, TST-MDL-002
feat(worker): 작업 사이 모델 교체
feat(web): 원장·게이트·롤백 화면
docs(regulatory): 변경관리 계획서 (공통 모듈 게이트)
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w09/W09-01-model-gate.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w09-01-model-gate
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W09-01] 공통 MLOps 모듈 연결 슬라이스 (모델 원장 등록·변경 게이트·롤백 — PackVision 모듈 재사용) ✚v3.0"의 PR 본문 초안을 보여줘.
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
