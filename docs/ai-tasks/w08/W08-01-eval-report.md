<!--
파일: docs/ai-tasks/w08/W08-01-eval-report.md
목적: [W08-01] 성능 평가 슬라이스 (필터 전·후 크기 구간별 민감도·건당 오탐·걸러진 진짜 병변·보고서·연구 화면) ✚v3.0 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w08/README.md — 8주차 개요
  - docs/ai-tasks/w07/W07-02-measure-sr.md — 선행 작업
  - docs/ai-tasks/w08/W08-02-review.md — 후속 작업
  - 요구사항: REQ-PERF-001, REQ-DET-002 / HAZ-01, HAZ-09, HAZ-13 / TST-SEG-001, TST-DET-001, TST-EVAL-001~002, TST-AF-006
-->

# [W08-01] 성능 평가 슬라이스 (필터 전·후 크기 구간별 민감도·건당 오탐·걸러진 진짜 병변·보고서·연구 화면) ✚v3.0

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w08-01-eval-report` (최신 `master`에서 생성) |
| 주차 | 8주차 — 성능 평가(필터 전·후)·판독 검토 ✚ |
| 계획 시간 | 7h |
| 선행 작업 (master 병합 필요) | [W07-02](../w07/W07-02-measure-sr.md) `feat/w07-02-measure-sr` |
| 요구사항 / 위험 / 시험 | REQ-PERF-001, REQ-DET-002 / HAZ-01, HAZ-09, HAZ-13 / TST-SEG-001, TST-DET-001, TST-EVAL-001~002, TST-AF-006 |

## 목표

봉인 평가셋으로 분할·검출 성능을 재되, **해부학 필터 전·후를 같은 실행 결과에서 나란히** 크기 구간별로 보고한다. 건당 오탐이 얼마나 줄었는지와 함께 **필터가 걸러 낸 진짜 병변 건수**를 사유별로 따로 보고한다 (v3.0 문제 기준 성공 지표). 목표에 못 미쳐도 숫자를 그대로 싣는다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0011_eval`: `eval_run` (`metrics`에 `pre_filter`·`post_filter`·`filter_delta`·`excluded_true_lesions` 구획, `filter_version` 기록) |
| 백엔드 | `ml/nvml/{eval_seg,eval_det,metrics,bootstrap,report}.py` — 같은 추론 결과에서 필터 전(모든 후보)·필터 후(PASSED) 지표를 계산, 환자 단위 **짝지은 부트스트랩**으로 차이의 구간 · Go `GET /api/v1/research/evals`·`/{id}` |
| 캐싱 | 없음 — 평가 목록은 드물게 바뀌고 작다 (브라우저 캐시만) |
| 통신 | 이벤트 `eval.finished` |
| 프론트 | `features/research/EvalsPage`: 필터 전·후·차이 표, 걸러진 진짜 병변(사유별·크기별), FROC 두 곡선(필터 전·후) SVG |
| 시험 | TST-EVAL-001(적중 경계), TST-EVAL-002(합성: 필터가 FP 1·TP 1 제거 → 오탐 감소 1, 손실 1 정확히), TST-AF-006(사유별 손실 집계가 후보 `filter_reasons`와 일치), 부트스트랩 시드 결정성, 보고서 스냅숏 |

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
    class MON,AF hl
```

성능 모니터링의 출발점. 필터 전·후를 나란히 보지 않으면 '오탐이 줄었다'만 보이고 '진짜 병변을 걸렀다'(HAZ-13)가 묻힌다.

## 와이어프레임 (UI/UX)

```
/research/evals
┌ ⚠ 공개 데이터(TopCoW, Lausanne) 범위의 연구용 성능입니다. 임상 성능이 아닙니다. ┐
├ 검출 · det 1.0.0 + seg 1.0.0 · 필터 a1b2c3d4e5f6 · 분할 v1                    ┤
│ 크기      │ 병변 │ 민감도 필터 전 │ 필터 후        │ 차이 (95% 구간)      │
│ 3mm 미만  │ 14 ⚑ │ 0.29          │ 0.29           │ 0.00 (0.00~0.00)    │
│ 3~7mm     │ 41   │ 0.78          │ 0.76           │ −0.02 (−0.07~0.00)  │
│ 7mm 이상  │ 12 ⚑ │ 0.92          │ 0.92           │ 0.00                │
│ 검사당 오탐 │      │ 1.31          │ 0.84           │ −0.47 (−0.62~−0.33) │
├ 필터가 걸러 낸 진짜 병변 1건 ────────────────────────────────────────────────┤
│ 사유 AF_VENOUS 1 · AF_EXTRACRANIAL 0 · AF_OFF_VESSEL 0 · 크기 3~7mm 1        │
│ [FROC: 필터 전 ─ ─  필터 후 ───]                                             │
```

## 개발자 흐름 (DX)

```powershell
ml/.venv/Scripts/python -m nvml.eval_seg --model seg:1.0.0 --split v1
ml/.venv/Scripts/python -m nvml.eval_det --seg seg:1.0.0 --det det:1.0.0 --split v1 --bootstrap 2000 --seed 7
ml/.venv/Scripts/python -m nvml.report --eval-run 3 --out docs/regulatory/performance-eval-report.md
```

## ERD

```mermaid
erDiagram
    model_version ||--o{ eval_run : "평가"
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
```

이번 작업에서 **새로 만드는 테이블**: `eval_run` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0011_eval.up.sql / .down.sql` | 평가 기록 | DB |
| `db/queries/research.sql` | 평가 목록·상세 | DB |
| `ml/nvml/{metrics.py,bootstrap.py,eval_seg.py,eval_det.py,report.py,db.py}` | 지표(필터 전·후)·짝지은 구간·평가·보고서·DB 기록 | 백엔드 |
| `ml/nvml/sql/eval.sql` | eval_run INSERT, `nv_publish` | DB |
| `ml/tests/{test_metrics.py,test_bootstrap.py,test_report.py,test_filter_delta.py}` | TST-EVAL-001~002, TST-AF-006 | 시험 |
| `internal/research/{service.go,handlers.go}` | 연구 API | 백엔드 |
| `web/src/features/research/{EvalsPage.tsx,FrocChart.tsx,FilterDeltaTable.tsx,api.ts}` | 평가 화면, 필터 전·후 표, SVG FROC | 프론트 |
| `docs/regulatory/performance-eval-plan.md` | 평가 계획서 (필터 전·후 비교 절 포함) | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 지표 (상세설계 17.2 + v3.0)

| 지표 | 정의 |
|---|---|
| Dice·clDice | 환자별 → 중앙값·사분위 (분할) |
| 병변 적중 | 예측 중심–정답 중심 거리 ≤ max(정답 반지름, 3mm), 정답 하나에 TP 1개 |
| 병변 민감도 / 검사당 오탐 | **필터 전**: 임계값 이상 모든 후보 / **필터 후**: PASSED만 |
| 필터 차이 | 필터 후 − 필터 전 (민감도·검사당 오탐), 크기 구간별 |
| 걸러진 진짜 병변 | 필터 전 TP였는데 EXCLUDED가 된 정답 수, **사유별·크기 구간별** |
| 걸러진 오탐 | 필터 전 FP였는데 EXCLUDED가 된 후보 수, 사유별 |
| FROC | 필터 전·후 두 곡선, 검사당 오탐 0.25·0.5·1·2·4 |
| 환자 민감도·특이도 | 필터 후 PASSED ≥ 1이면 양성 (필터 전 값도 함께) |

- **같은 실행**에서 두 값을 계산한다 (필터를 다시 돌리지 않는다). 필터 전 = `filter_status`와 무관하게 모든 후보, 필터 후 = PASSED.
- 부트스트랩: 환자 단위 재표집 2,000회, 시드 고정. 차이의 구간은 **같은 재표집 표본에서 전·후를 함께 계산한 짝지은 차이**로 낸다.
- 하위군: 크기, 위치(전방·후방 순환), 성별, 자장 세기(있을 때). 병변 < 20개면 `⚑`.
- 걸러진 진짜 병변이 1건이라도 있으면 보고서에 해당 사례의 MIP 이미지와 사유·근거 숫자를 싣는다 (위험 분석 HAZ-13 근거 자료).

### 문제 기준 성공 지표 (문제해결기획 05 §8)

| 지표 | 보고 방식 |
|---|---|
| 건당 오탐 수 | 필터 전 대비 감소 수치와 구간 |
| 민감도 손실 | 크기 구간별 차이 + 걸러진 진짜 병변 건수 |
| 제외 사유 기록 | 제외 후보 중 사유가 있는 비율 (DB 제약으로 100%여야 함 — 보고서에 확인값) |

### 봉인·보고서

- 봉인 평가셋, 누수 제외 목록 적용 (W06-01). `eval_run`에 `split_version`·매니페스트 해시·`filter_version`.
- `report.py`는 표·그림만 생성하고 해석 문단 자리는 사람이 쓴다. 첫 줄 '연구용 성능' 고지 고정.
- 필터 설정을 평가 결과를 보고 바꾸면 봉인이 깨진다. 필터 값은 val 분할에서만 조정하고, 바꾸면 `anatomy_filter_v2`로 새 판을 만든다.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w08/W08-01-eval-report.md`
- `- 요구사항: REQ-PERF-001, REQ-DET-002 / HAZ-01, HAZ-09, HAZ-13 / TST-SEG-001, TST-DET-001, TST-EVAL-001~002, TST-AF-006` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `ml/nvml/split.py` (W06-01)
  - `ml/nvml/paths.py` (W06-01)
  - `worker/nvworker/detect/classify.py` (W07-01)
  - `worker/nvworker/anatomy/filter.py` (W07-01)
  - `worker/nvworker/stages/measure.py` (W07-02)
  - `db/migrations/0008_models.up.sql` (W06-01)
  - `internal/platform/auth/roles.go` (W01-03)
- 후속 작업(W08-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 외부 기관 데이터 검증 (후속, IRB)
- 통계 검정 (구간만)
- 판독의 비교 연구 (범위 밖)
- 필터 값을 시험셋 결과로 조정

## 수용 기준

- [ ] TST-EVAL-001 적중 경계(거리 = 3mm 적중, 3.01mm 아님)·중복 예측
- [ ] TST-EVAL-002 합성 사례에서 필터가 FP 1·TP 1을 제거 → 오탐 감소 1, 걸러진 진짜 병변 1
- [ ] TST-AF-006 사유별 손실 합계 = 해당 사유를 가진 EXCLUDED 중 TP 수
- [ ] 같은 시드 부트스트랩 2회 → 같은 구간
- [ ] TST-SEG-001·TST-DET-001 봉인 평가셋으로 실행, 필터 전·후 보고서 생성, 숫자를 PR에 (목표 미달이어도)
- [ ] 화면: 필터 전·후·차이 표와 걸러진 진짜 병변 표, FROC 두 곡선, 고지 상시

## 확인 명령

```powershell
task gen lint test test-web check-headers
ml/.venv/Scripts/python -m pytest ml -m "not train" -q
```

## 주의할 점

- FROC는 SVG로 직접 그린다.
- 임계값·필터 값은 val에서만 정한다.
- 걸러진 진짜 병변이 0건이어도 '0건'을 표에 쓴다 (안 보이게 두지 않는다).

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(eval): 적중 경계·필터 전후 차이·사유별 손실 시험 추가
feat(eval): 필터 전·후 지표와 짝지은 부트스트랩
    └ 본문 끝: Refs: REQ-PERF-001, REQ-DET-002, HAZ-13, TST-EVAL-002
feat(db): 0011 eval_run
feat(eval): 보고서 자동 생성 (필터 전·후 절)
feat(research): 평가 조회 API
feat(web): 필터 전·후 평가 화면과 SVG FROC
docs(regulatory): 성능 평가 계획서
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w08/W08-01-eval-report.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w08-01-eval-report
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W08-01] 성능 평가 슬라이스 (필터 전·후 크기 구간별 민감도·건당 오탐·걸러진 진짜 병변·보고서·연구 화면) ✚v3.0"의 PR 본문 초안을 보여줘.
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
