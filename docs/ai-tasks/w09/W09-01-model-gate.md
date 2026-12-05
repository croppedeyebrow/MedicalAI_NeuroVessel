<!--
파일: docs/ai-tasks/w09/W09-01-model-gate.md
목적: [W09-01] 모델 변경 게이트 슬라이스 (게이트 실행·활성화·롤백·배포 이력) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w09/README.md — 9주차 개요
  - docs/ai-tasks/w08/W08-02-review.md — 선행 작업
  - docs/ai-tasks/w09/W09-02-monitoring.md — 후속 작업
  - 요구사항: REQ-MDL-001, REQ-MDL-002 / HAZ-09 / TST-MDL-001~003
-->

# [W09-01] 모델 변경 게이트 슬라이스 (게이트 실행·활성화·롤백·배포 이력)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w09-01-model-gate` (최신 `master`에서 생성) |
| 주차 | 9주차 — 모델 변경 게이트·모니터링 |
| 계획 시간 | 7h |
| 선행 작업 (master 병합 필요) | [W08-02](../w08/W08-02-review.md) `feat/w08-02-review` |
| 요구사항 / 위험 / 시험 | REQ-MDL-001, REQ-MDL-002 / HAZ-09 / TST-MDL-001~003 |

## 목표

새 모델은 **변경관리 계획서의 게이트(고정 평가셋·하위군 하한)를 통과해야만** 활성화되고, 이전 모델로 10분 안에 되돌릴 수 있다. 일부러 나쁘게 만든 모델이 거부되고, 롤백 후 결과 해시가 이전 판과 같음을 증명한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0013_deployment`: `model_deployment`(추가 전용), ACTIVE 제약 강화(게이트 합격 기록 없는 ACTIVE 금지 트리거), W06-01 개발 예외 제거 |
| 백엔드 | `ml/nvml/gate.py` + `ml/gate/thresholds.yaml`(기획서 18장 숫자), Go `models.Service.Activate`·`Rollback`, `POST /api/v1/ops/models/{id}/activate`, `POST /api/v1/ops/models/rollback`, worker가 `model.changed`를 받아 **작업 사이에서만** 모델 교체 |
| 캐싱 | `models:list` 무효화 / worker ONNX 세션 캐시 교체 |
| 통신 | `model.changed {model_id, name, status}`, worker `LISTEN nv_events` 필터 |
| 프론트 | `ops/ModelsPage`: 게이트 결과(지표·기준·통과 여부) 표, 활성화·롤백 확인 대화상자(되돌릴 모델 이름·판 표시), 배포 이력 |
| 시험 | TST-MDL-001(나쁜 모델 → 게이트 불합격 → 활성화 422), TST-MDL-002(롤백 ≤ 10분, 같은 입력 결과 해시 = 이전 판 기록), TST-MDL-003(작업 도중 모델 교체 없음), 불변식 5 |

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
    class GATE,SEG,DET hl
```

모델을 바꾸는 문. 재학습 후 특정 하위군(작은 동맥류 등) 성능이 떨어지는 위험(HAZ-09)을 여기서 막는다.

## 와이어프레임 (UI/UX)

```
/ops/models
┌ det 1.1.0 · CANDIDATE · 게이트 실행 2027-… ──────────────────────────────┐
│ 기준                                 │ 현행 1.0.0 │ 후보 1.1.0 │ 결과 │
│ 민감도(≥3mm) 95% 하한 ≥ 현행−0.05     │ 0.76       │ 0.74(하한 0.73)│ ✔ │
│ 검사당 오탐 ≤ 현행×1.2               │ 1.04       │ 1.10       │ ✔   │
│ 하위군 민감도 하락 ≤ 0.10            │            │ 3mm미만 −0.14 │ ✕ │
│ 좌표·재현성·비식별 시험               │            │ 통과        │ ✔   │
│ 종합: 불합격                                       [활성화 ✕ 비활성] │
├ 배포 이력 ─────────────────────────────────────────────────────────────┤
│ 2027-… ops1 ACTIVATE det 1.0.0     [이전 모델로 되돌리기]               │
```

## 개발자 흐름 (DX)

```powershell
ml/.venv/Scripts/python -m nvml.gate --candidate det:1.1.0 --current det:1.0.0 --thresholds ml/gate/thresholds.yaml
$KEY = [guid]::NewGuid()
curl.exe -s -b "$env:TEMP\o.txt" -X POST localhost:8090/api/v1/ops/models/7/activate -H "Idempotency-Key: $KEY" | jq   # 422 MODEL_GATE_NOT_PASSED
Measure-Command { curl.exe -s -b "$env:TEMP\o.txt" -X POST localhost:8090/api/v1/ops/models/rollback -H "Idempotency-Key: $([guid]::NewGuid())" -d '{"name":"det"}' }
```

## ERD

```mermaid
erDiagram
    model_version ||--o{ model_deployment : "배포 이력"
    model_version ||--o{ eval_run : "평가"
    model_version {
        bigint id PK
        text name "seg|det"
        text semver
        text onnx_sha256
        text train_manifest_sha256
        text code_git_sha
        jsonb train_config
        jsonb gate_report
        text status
    }
    model_deployment {
        bigint id PK
        bigint model_id FK
        text action "ACTIVATE|ROLLBACK"
        bigint previous_model_id
        text actor
        timestamptz at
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
```

이번 작업에서 **새로 만드는 테이블**: `model_deployment` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0013_deployment.up.sql / .down.sql` | 배포 이력, ACTIVE 게이트 제약 | DB |
| `db/queries/models.sql` | 활성화·롤백·이력 | DB |
| `internal/models/{activate.go,rollback.go,handlers.go}` | 활성화·롤백 서비스·API | 백엔드 |
| `internal/models/register.go` | 개발 예외 제거 | 백엔드 |
| `ml/nvml/gate.py · ml/gate/thresholds.yaml` | 게이트 실행·기준값 (문서와 같은 숫자) | 백엔드 |
| `worker/nvworker/models.py · worker/nvworker/runner.py` | `model.changed` 수신, 작업 사이 교체 | 백엔드 |
| `internal/models/activate_test.go · worker/tests/test_model_switch.py` | TST-MDL-001~003 | 시험 |
| `web/src/features/ops/{ModelsPage.tsx,GateTable.tsx,ConfirmDialog.tsx}` | 게이트 표·활성화·롤백 | 프론트 |
| `docs/regulatory/change-control-plan.md` | 변경관리 계획서 (기획서 18장 + 구현 연결) | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 게이트 기준 (`thresholds.yaml` = 기획서 18장 = 변경관리 계획서 — 숫자를 세 곳에 따로 쓰지 않는다: 문서는 yaml을 인용)

| 키 | 값 |
|---|---|
| `lesion_sens_ge3_ci_low_min_delta` | −0.05 (후보 하한 ≥ 현행 점추정 − 0.05) |
| `fp_per_case_max_ratio` | 1.2 |
| `subgroup_sens_max_drop` | 0.10 (크기·위치 하위군 전부) |
| `required_tests` | `TST-COORD-*`, `TST-PERF-001`, `TST-DEID-001~005` (CI 최근 결과 XML) |

- 첫 모델(현행 없음)은 절대 기준: 민감도(≥3mm) 하한 ≥ 0.5, 검사당 오탐 ≤ 2 (yaml `bootstrap_absolute`).
- `gate.py`는 W08-01 평가 함수를 그대로 쓰고 `eval_run(kind=GATE)` + `model_version.gate_report = {passed, rows[], thresholds_sha}` 기록.

### 활성화·롤백

- 활성화(OPERATOR, 멱등): 모델 잠금 → `gate_report.passed`가 아니면 `MODEL_GATE_NOT_PASSED` → 파일 해시 재검사(`MODEL_HASH_MISMATCH`) → 기존 ACTIVE → `STANDBY`, 새 모델 `ACTIVE` → `model_deployment` → 감사 → `model.changed`.
- 롤백: 이름별 가장 최근 `STANDBY`를 ACTIVE로, 현재 ACTIVE는 `STANDBY` (없으면 `MODEL_NO_STANDBY`).
- worker: `model.changed` 수신 → 플래그만 세움 → **현재 작업이 끝난 뒤** 새 모델 로드. 작업은 시작 때 기록한 모델 id로 끝까지 간다.

### TST-MDL-002 롤백 시험

1. 모델 A로 팬텀·공개 데이터 3건 처리 → `result_hash` 기록.
2. 모델 B 활성화(시험용 게이트 통과 처리) → 같은 3건 처리.
3. 롤백 요청 시각 ~ worker가 A로 처리한 첫 작업 완료 시각 ≤ 10분, 해시 = 1단계 값.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w09/W09-01-model-gate.md`
- `- 요구사항: REQ-MDL-001, REQ-MDL-002 / HAZ-09 / TST-MDL-001~003` (파일마다 해당하는 번호만 남긴다)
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
- 후속 작업(W09-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 자동 재학습 파이프라인 (범위 밖)
- A/B 동시 운영 (범위 밖)
- 모델 파일 원격 저장소

## 수용 기준

- [ ] TST-MDL-001 일부러 나쁜 모델(가중치 섞기) → 게이트 불합격 → 활성화 422
- [ ] TST-MDL-002 롤백 10분 이내, 결과 해시 = 이전 판
- [ ] TST-MDL-003 처리 중 활성화해도 진행 중 작업의 `seg_model_id`·`det_model_id`는 시작 때 값
- [ ] 게이트 합격 기록 없는 ACTIVE를 SQL로 만들려 하면 DB 오류, 불변식 5
- [ ] `thresholds.yaml` 값과 `change-control-plan.md` 표가 같음 (시험이 문서 표를 읽어 비교)
- [ ] 화면: 불합격 모델 활성화 버튼 비활성, 확인 대화상자, 이력 실시간

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
task test-stack
```

## 주의할 점

- W06-01 개발 예외(첫 모델 자동 ACTIVE)를 이 PR에서 반드시 지운다. 기존 ACTIVE 모델은 게이트를 돌려 기록을 채운 뒤 마이그레이션한다.
- 게이트 숫자를 코드에 박지 않는다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(models): 게이트 불합격·롤백·작업 중 교체 금지 시험 추가
feat(db): 0013 배포 이력과 ACTIVE 게이트 제약
feat(ml): 변경관리 게이트 실행
    └ 본문 끝: Refs: REQ-MDL-001, HAZ-09, TST-MDL-001
feat(models): 활성화·롤백 서비스와 API
    └ 본문 끝: Refs: REQ-MDL-002, HAZ-09, TST-MDL-002
feat(worker): 작업 사이 모델 교체
feat(web): 게이트 표·활성화·롤백 화면
docs(regulatory): 변경관리 계획서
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
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W09-01] 모델 변경 게이트 슬라이스 (게이트 실행·활성화·롤백·배포 이력)"의 PR 본문 초안을 보여줘.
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
