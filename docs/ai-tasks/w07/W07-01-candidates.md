<!--
파일: docs/ai-tasks/w07/W07-01-candidates.md
목적: [W07-01] 동맥류 후보 + 해부학 필터 슬라이스 (후보 생성·패치 분류·NMS·두개강 밖·정맥 위 제외·제외 사유) ✚v3.0 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w07/README.md — 7주차 개요
  - docs/ai-tasks/w06/W06-02-seg-inference.md — 선행 작업
  - docs/ai-tasks/w07/W07-02-measure-sr.md — 후속 작업
  - 요구사항: REQ-DET-001, REQ-DET-002 / HAZ-01, HAZ-02, HAZ-13 / TST-DET-002~003, TST-AF-001~005
-->

# [W07-01] 동맥류 후보 + 해부학 필터 슬라이스 (후보 생성·패치 분류·NMS·두개강 밖·정맥 위 제외·제외 사유) ✚v3.0

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w07-01-candidates` (최신 `master`에서 생성) |
| 주차 | 7주차 — 동맥류 후보·해부학 필터·크기·SR ✚ |
| 계획 시간 | 10h |
| 선행 작업 (master 병합 필요) | [W06-02](../w06/W06-02-seg-inference.md) `feat/w06-02-seg-inference` |
| 요구사항 / 위험 / 시험 | REQ-DET-001, REQ-DET-002 / HAZ-01, HAZ-02, HAZ-13 / TST-DET-002~003, TST-AF-001~005 |

## 목표

혈관 마스크에서 동맥류 후보를 넉넉히 만들고 작은 3D CNN으로 점수를 매긴 뒤, **해부학적으로 동맥류일 수 없는 후보(두개강 밖·정맥 위·혈관에서 떨어진 곳)를 해부학 필터로 걸러 낸다.** 걸러 낸 후보는 지우지 않고 '제외됨'과 사유·근거를 함께 저장한다. 결과 상태는 필터를 통과한 후보로만 정한다.

v3.0 근거: 문제해결기획 05 — AI 오탐이 판독의의 판단을 흔들고(자동화 편향), 딥러닝 오탐의 상당수가 두개강 밖에 있었으며 뇌·정맥 마스크 기반 후처리가 오탐을 줄였다는 연구. 임계값을 올리는 안은 작은 동맥류 놓침을 늘려 탈락했다. 이 프로젝트에서 같은 수치를 재현했다고 주장하지 않는다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0010_candidate`: `candidate`(`filter_status` PASSED/EXCLUDED, `filter_reasons[]`, `filter_evidence` jsonb, `filter_version`), `job.det_model_id`·`job.filter_version`. 제약: `EXCLUDED`이면 사유 1개 이상 (**제외 사유 기록 100%를 DB가 보장**) |
| 백엔드 | Python `detect/{candidates,classify,nms}.py`, **`anatomy/{intracranial,venous,rules,filter}.py`**, `stages/{detect,anatomy_filter}.py` · `ml/nvml/{train_cls,cand_recall}.py`, `ml/configs/anatomy_filter_v1.json` · `tools/phantom` P5(해부학 팬텀) 추가 · Go `GET /api/v1/jobs/{id}/candidates?status=passed|excluded|all`, 판독 목록 후보·제외 수 |
| 캐싱 | 없음 — 후보와 필터 결과는 판정이라 DB에서 읽는다 |
| 통신 | `job.changed`에 `outcome`·`passed_count`·`excluded_count` |
| 프론트 | 판독 목록 `AI 후보 n개 · 제외 m`(OutcomeBadge), 작업 정보 후보 표 두 탭: 통과 / 해부학 필터로 제외됨(사유 문장·근거 거리) |
| 시험 | TST-DET-002~003, TST-AF-001(P5 두개강 밖 구 → `AF_EXTRACRANIAL`), TST-AF-002(정맥 성분 위 → `AF_VENOUS`), TST-AF-003(혈관에서 떨어진 점 → `AF_OFF_VESSEL`), TST-AF-004(동맥 분지부 구는 통과 — 경계 여유 포함), TST-AF-005(사유 없는 EXCLUDED → DB 오류, 결정성) |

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
    class DET,AF hl
```

동맥류 후보 검출과 해부학 필터. 후보 생성은 민감도 최대(HAZ-01), 필터는 해부학적으로 불가능한 오탐만 걸러 판독의를 흔드는 오탐을 줄인다(HAZ-02). 필터가 진짜 병변을 걸러 내는 위험(HAZ-13)은 '제외 목록'과 W08-01의 손실 보고로 보완한다.

## 와이어프레임 (UI/UX)

```
작업 정보 칸
┌ AI 후보 3개 · 해부학 필터로 제외됨 2개 ─────────────────────────────┐
│ [통과 3] [해부학 필터로 제외됨 2]                                    │
│ ── 통과 ──                                                          │
│ # │ 신뢰 │ 위치(LPS mm)        │ (W07-02: 위치 라벨·지름)            │
│ 1 │ 높음 │ (-12.4, 30.1, 18.0) │                                     │
│ ── 해부학 필터로 제외됨 ──                                           │
│ # │ 사유                         │ 근거                             │
│ a │ 두개강 밖 (AF_EXTRACRANIAL)   │ 두개강 경계 밖 6.2mm             │
│ b │ 정맥 위 의심 (AF_VENOUS)      │ 동맥 트리와 연결 안 된 혈관 성분 │
└────────────────────────────────────────────────────────────────────┘
(점수 숫자는 표시하지 않는다. 제외 탭은 기본 접힘 — W07-02에서 뷰어 패널로 옮긴다)
```

## 개발자 흐름 (DX)

```powershell
worker/.venv/Scripts/python -m tools.phantom --only P5 --out C:/nv-data/phantom     # 해부학 팬텀
ml/.venv/Scripts/python -m nvml.cand_recall --split v1 --part train
ml/.venv/Scripts/python -m nvml.train_cls --config ml/configs/det_v1.json
go run ./cmd/neurovessel models register --name det --semver 1.0.0 --onnx C:/nv-run/models/det-1.0.0.onnx …
task test-py -- -k "anatomy or candidates"
task psql -- -c "select filter_status, filter_reasons, count(*) from candidate group by 1,2"
```

## ERD

```mermaid
erDiagram
    job ||--o{ candidate : "후보"
    model_version ||--o{ job : "사용 모델"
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
    candidate {
        bigint id PK
        bigint job_id FK
        smallint ordinal
        float8x3 center_lps
        float8 diameter_mm
        real score
        text location_label
        text size_bin
        text filter_status "PASSED|EXCLUDED"
        textarr filter_reasons "AF_*"
        jsonb filter_evidence "거리·마스크 값"
        text filter_version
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

이번 작업에서 **새로 만드는 테이블**: `candidate` (필터 상태·사유·근거 포함) (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0010_candidate.up.sql / .down.sql` | 후보·필터 컬럼·제외 사유 제약, det 모델·필터 판 연결 | DB |
| `db/queries/results.sql` | 후보 조회(상태별), 목록 후보·제외 수 | DB |
| `worker/nvworker/detect/{__init__.py,candidates.py,classify.py,nms.py}` | 후보 생성·분류·NMS | 백엔드 |
| `worker/nvworker/anatomy/{__init__.py,intracranial.py,venous.py,rules.py,filter.py}` | 두개강 안 마스크, 정맥 성분 판정, 규칙 표, 필터 실행 | 백엔드 |
| `worker/nvworker/stages/detect.py · worker/nvworker/stages/anatomy_filter.py · worker/nvworker/sql/candidates.sql` | DETECT·ANATOMY_FILTER 단계, 후보 저장 | 백엔드·DB |
| `worker/nvworker/pipeline.py` | 단계 표에 ANATOMY_FILTER 추가, `filter_version`을 `pipeline_hash`에 포함 | 백엔드 |
| `ml/nvml/{train_cls.py,cand_recall.py}` | 패치 분류 학습, 후보 포함률 | 백엔드 |
| `ml/configs/det_v1.json · ml/configs/anatomy_filter_v1.json` | 분류기·임계값, 필터 규칙 값 (`_meta` 헤더) | 백엔드 |
| `tools/phantom/make.py` | P5 해부학 팬텀 추가 | 시험 |
| `worker/tests/{test_candidates.py,test_nms.py,test_outcome.py,test_anatomy_filter.py}` | TST-DET-002~003, TST-AF-001~005 | 시험 |
| `internal/results/{candidates.go,handlers.go}` | 후보 API (상태 필터) | 백엔드 |
| `web/src/features/viewer/CandidateTable.tsx · web/src/components/OutcomeBadge.tsx` | 통과·제외 탭, 후보·제외 수 | 프론트 |
| `docs/NeuroVessel/adr/0001-intracranial-mask.md` | 두개강 안 마스크 방법 결정 기록 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 1단계 후보 생성·2단계 분류 (v2.2와 같음, 상세설계 13.3)

- 후보 생성: 혈관 마스크 거리 변환 국소 최대점 + 헤시안 구 모양 점수(σ = 1·1.5·2mm) + 3D 골격 분지점 8mm 가중, 윌리스 고리 상자 밖 제외, 환자당 30~80개, 2mm 병합. 좌표는 `geometry.index_to_lps`.
- 분류: 후보 중심 32³(16mm) 패치 2채널 3D CNN, 양성 = 정답 중심 거리 ≤ max(반지름, 3mm). 임계값은 val에서 검사당 오탐 1개 지점 — **필터 적용 전 기준으로 정하고 고정**한다 (필터 효과를 W08-01에서 같은 임계값으로 비교하기 위해).
- 3D NMS(4mm) → 임계값 이상만 다음 단계로.

### 3단계 해부학 필터 (v3.0 추가)

순서: 후보 → 분류 → NMS → 임계값 → **ANATOMY_FILTER** → (W07-02) 측정. 필터는 후보를 **지우지 않고** `filter_status`만 정한다.

| 사유 코드 | 규칙 | 기본값 (`anatomy_filter_v1.json`) | 화면 문장 |
|---|---|---|---|
| `AF_EXTRACRANIAL` | 후보 중심이 두개강 안 마스크 밖 | 마스크를 **2mm 팽창한 뒤** 판정 (경계 부위 진짜 병변 보호) | 두개강 밖 |
| `AF_VENOUS` | 후보가 붙은 혈관 연결 성분이 동맥 트리와 연결되지 않았고, 그 성분의 동맥 라벨 비율 < 5% | 비율 0.05 | 정맥 위 의심 |
| `AF_OFF_VESSEL` | 후보 중심에서 가장 가까운 혈관 화소까지 거리 > 3mm | 3.0mm | 혈관에서 떨어짐 |

- 한 후보가 여러 규칙에 걸리면 사유를 **전부** 기록한다.
- `filter_evidence` = `{intracranial_margin_mm, vessel_dist_mm, component_artery_ratio, component_id}` (숫자만, LPS mm). 화면 '근거' 칸이 이 값을 문장으로 보여 준다.
- `filter_version` = sha256(필터 설정 JSON + `anatomy` 패키지 판) 앞 12자 → `job.filter_version`, `pipeline_hash`에 포함 (재현성 TST-PERF-001이 필터까지 덮는다).
- **결과 상태는 PASSED 후보로만:** PASSED ≥ 1 → `CANDIDATES`, 0 → `NO_CANDIDATES` (제외 후보만 있어도 `NO_CANDIDATES`. 화면·SR이 제외 수를 따로 보여 준다).
- 설정 `enabled=false`로 필터를 끌 수 있다 (시험·비교용). 운영 기본값은 켬. 꺼져 있으면 작업 정보에 '해부학 필터 꺼짐' 표시.

### 두개강 안 마스크 (`anatomy/intracranial.py`)

착수 첫날 ADR(`docs/NeuroVessel/adr/0001-intracranial-mask.md`)로 고른다. 기준: TOF-MRA에서 동작, CPU 60초 이내, 라이선스, 외부 다운로드 없이 재현 가능.

| 후보 | 장점 | 확인할 것 |
|---|---|---|
| 규칙 기반 (기본값) | 의존성 없음, 설명 쉬움 | 배경 제거 → 두피·두개골 저신호 경계 → 가장 큰 연결 성분 → 구멍 메우기 → 침식·팽창. TOF-MRA 뼈 신호 특성 |
| SynthStrip | 대조도에 덜 민감한 공개 모델 | 라이선스, TOF-MRA 결과, CPU 시간, 모델 파일 해시 고정 |
| HD-BET | 널리 쓰임 | 라이선스, CPU 시간, T1 이외 입력에서의 품질 |

외부 모델을 고르면 그 모델 파일도 해시를 기록하고(W10-02에서 서명 대상), 판을 `filter_version`에 포함한다.

### 정맥 판정 (`anatomy/venous.py`)

- 혈관 이진 마스크의 연결 성분마다 W06-02 다중 클래스 분할(TopCoW 13 동맥)의 동맥 라벨 화소 비율을 잰다.
- 윌리스 고리 동맥 라벨을 가진 성분들과 이어진 성분 = 동맥 트리. 이어지지 않고 동맥 비율 < 5%인 성분 = 정맥 의심.
- **근사임을 문서에 명시한다.** TOF-MRA는 포화 띠로 정맥 신호를 줄이지만 S상·횡 정맥동 등이 밝게 남을 수 있다. 별도 정맥 분할 모델은 V1.

### P5 해부학 팬텀 (`tools/phantom`, W02-01 생성기에 추가)

| 구성 | 기대 결과 |
|---|---|
| 타원체 두개골 껍질(저신호) + 안쪽 뇌(중간 신호) | 두개강 안 마스크 |
| 두개강 안 Y자 동맥 + 분지부 지름 5mm 구 | **PASSED** |
| 두개골 바깥 지름 5mm 밝은 구 | `AF_EXTRACRANIAL` |
| 동맥과 떨어진 관(정맥 역할) 위 지름 5mm 구 | `AF_VENOUS` |
| 동맥에서 6mm 떨어진 밝은 점 | `AF_OFF_VESSEL` |
| 두개강 경계 안쪽 1mm의 동맥 분지부 구 | **PASSED** (2mm 여유 확인) |

P5의 동맥 라벨은 팬텀 정답 마스크로 대신한다 (분할 모델 없이 필터 로직만 시험).

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w07/W07-01-candidates.md`
- `- 요구사항: REQ-DET-001, REQ-DET-002 / HAZ-01, HAZ-02, HAZ-13 / TST-DET-002~003, TST-AF-001~005` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/stages/segment.py` (W06-02)
  - `worker/nvworker/geometry.py` (W02-01)
  - `worker/nvworker/models.py` (W06-02)
  - `worker/nvworker/pipeline.py` (W06-02)
  - `ml/nvml/split.py` (W06-01)
  - `internal/models/register.go` (W06-01)
  - `web/src/components/OutcomeBadge.tsx` (W04-02)
  - `tools/phantom/make.py` (W02-01)
- 후속 작업(W07-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 정맥 분할 모델 (V1)
- 필터 후 임계값 재조정 (임계값은 필터 전 기준으로 고정)
- 지름·위치 라벨·후보 SR (W07-02)
- 화면 마커 (W07-02)
- 독립 판독 후 AI 공개 방식 (문제해결기획에서 탈락)

## 수용 기준

- [ ] TST-DET-002 P3 팬텀 구 4개가 후보 생성 결과에 모두 포함 (거리 ≤ 2mm)
- [ ] TST-DET-003 NMS·임계값·outcome 매핑 (PASSED 0개·EXCLUDED 2개 → `NO_CANDIDATES`)
- [ ] TST-AF-001~003 P5 팬텀에서 두개강 밖·정맥 위·혈관 밖 후보가 각 사유 코드로 EXCLUDED
- [ ] TST-AF-004 동맥 분지부 구와 경계 안쪽 1mm 구는 PASSED
- [ ] TST-AF-005 사유 없는 EXCLUDED INSERT → DB 오류, 같은 입력 3회 → 필터 결과 동일
- [ ] 필터를 끄면 모든 후보 PASSED, 작업 정보에 '해부학 필터 꺼짐'
- [ ] 후보 포함률(train)과 val 검사당 오탐 1개 지점 민감도를 PR에 숫자 그대로
- [ ] 공개 데이터 1건 왕복 → 판독 목록 `AI 후보 n개 · 제외 m`, 제외 탭에 사유 문장
- [ ] ADR 0001 작성 (두개강 안 마스크 방법)

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
task test-stack
```

## 주의할 점

- 필터가 진짜 병변을 걸러 낼 수 있다 (HAZ-13). 제외 후보를 지우는 코드를 절대 만들지 않는다.
- 임계값을 필터 뒤 기준으로 다시 맞추고 싶어진다 — 맞추지 않는다. 필터 효과 비교가 깨진다.
- 정맥 판정은 근사다. 판정 근거(성분 동맥 비율)를 숫자로 남겨 W08-01에서 사유별 손실을 볼 수 있게 한다.
- Lausanne 라벨이 구 근사일 수 있다 — 내려받은 뒤 형식을 `data-sources.md`에 적는다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(pipeline): 팬텀 후보 포함·NMS·결과 상태 시험 추가
test(anatomy): P5 해부학 팬텀 필터 시험 추가
feat(tools): P5 해부학 팬텀
feat(db): 0010 candidate와 제외 사유 제약
    └ 본문 끝: Refs: REQ-DET-002, HAZ-13, TST-AF-005
feat(pipeline): 규칙 기반 후보 생성
    └ 본문 끝: Refs: REQ-DET-001, HAZ-01, TST-DET-002
feat(ml): 패치 분류 학습·후보 포함률 보고
feat(pipeline): 패치 분류·NMS·임계값
docs: ADR 0001 두개강 안 마스크 방법
feat(anatomy): 두개강 밖·정맥 위·혈관 밖 해부학 필터
    └ 본문 끝: Refs: REQ-DET-002, HAZ-02, HAZ-13, TST-AF-001~004
feat(results): 상태별 후보 API와 목록 후보·제외 수
feat(web): 후보 표 통과·제외 탭
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w07/W07-01-candidates.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w07-01-candidates
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W07-01] 동맥류 후보 + 해부학 필터 슬라이스 (후보 생성·패치 분류·NMS·두개강 밖·정맥 위 제외·제외 사유) ✚v3.0"의 PR 본문 초안을 보여줘.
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
