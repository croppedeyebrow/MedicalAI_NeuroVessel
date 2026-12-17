<!--
파일: docs/ai-tasks/w06/W06-02-seg-inference.md
목적: [W06-02] 분할 추론 슬라이스 (전처리·ONNX CPU 추론·품질 검사·SEG·재현성·진행률) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w06/README.md — 6주차 개요
  - docs/ai-tasks/w06/W06-01-seg-train.md — 선행 작업
  - docs/ai-tasks/w07/W07-01-candidates.md — 후속 작업
  - 요구사항: REQ-SEG-001, REQ-PERF-001, REQ-NFR-001 / HAZ-05, HAZ-12 / TST-PERF-001, TST-SEG-002
-->

# [W06-02] 분할 추론 슬라이스 (전처리·ONNX CPU 추론·품질 검사·SEG·재현성·진행률)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w06-02-seg-inference` (최신 `master`에서 생성) |
| 주차 | 6주차 — 분할 모델 학습·추론 |
| 계획 시간 | 7h |
| 선행 작업 (master 병합 필요) | [W06-01](../w06/W06-01-seg-train.md) `feat/w06-01-seg-train` |
| 요구사항 / 위험 / 시험 | REQ-SEG-001, REQ-PERF-001, REQ-NFR-001 / HAZ-05, HAZ-12 / TST-PERF-001, TST-SEG-002 |

## 목표

참조 마스크 단계를 실제 모델로 바꾼다. **LOAD → PREPROCESS → SEGMENT(ONNX CPU) → 품질 검사 → SEG**가 돌고, 같은 입력·모델·전처리로 세 번 돌리면 결과 해시가 같으며, 한 검사 처리 시간을 기록한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0009_volume`: `volume`(기하·화소 해시), `job.pipeline_hash`·`result_hash` |
| 백엔드 | Python `stages/{load,preprocess,segment}.py`, `qc.py`, `models.py`(ACTIVE 모델 로드·해시 검증·세션 재사용), `stages/refmask.py` 삭제, `pipeline.py`(단계 표·`pipeline_hash`) |
| 캐싱 | worker 프로세스 안 ONNX 세션 재사용(모델 해시 키). 서버 캐시 변경 없음 |
| 통신 | `job.changed`에 단계 진행률 `pct`, 작업 상세 API에 단계 시간·모델 판 |
| 프론트 | `worklist/StageProgress` 진행률, `viewer/JobInfoPanel` 단계 시간·모델 판, `AssistBanner` 모델 판 표시 |
| 시험 | TST-PERF-001(3회 재실행 해시 동일), TST-SEG-002(문턱값 ONNX로 P3 관을 분할해 원본 격자에서 위치 일치 — 기하 경로 검증), QC 실패 → `E_QC_VESSEL` 실패 SR, 모델 해시 불일치 → `E_MODEL` |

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
    class SEG hl
```

혈관 분할. 결과 마스크가 원본 격자로 정확히 돌아와야 뷰어·SEG에서 위치가 맞는다 (HAZ-05).

## 와이어프레임 (UI/UX)

```
판독 목록 AI 상태 칸
│ ◐ 분할 중 ▓▓▓▓░░░░ 52%  (DEID ✓ LOAD ✓ PRE ✓ SEG …) │
작업 정보 칸
┌ 처리 시간 ───────────────────────────┐
│ DEID 4s · LOAD 3s · PRE 6s · SEG 71s │
│ 모델 seg 1.0.0 (3f9a1c2e…)           │
│ 파이프라인 9c1e…  결과 해시 51ab…     │
└─────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
task dev
worker/.venv/Scripts/python -m tools.upload C:/nv-data/dicom/topcow_042 --to pacs
worker/.venv/Scripts/python -m nvworker rerun --job 42 --times 3     # 재현성 확인(개발 명령)
task test-py -- -k "segment or reproducib"
```

## ERD

```mermaid
erDiagram
    job ||--o| volume : "볼륨 기하"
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
    volume {
        bigint id PK
        bigint job_id FK
        int size_x
        int size_y
        int size_z
        float8x3 spacing_mm
        float8x3 origin_lps
        float8x9 direction
        text voxel_sha256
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

이번 작업에서 **새로 만드는 테이블**: `volume` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0009_volume.up.sql / .down.sql` | 볼륨 기하, 해시 컬럼 | DB |
| `worker/nvworker/stages/{load.py,preprocess.py,segment.py}` | 볼륨 읽기·기하 검증, 재표본·정규화·crop, 슬라이딩 윈도 추론 | 백엔드 |
| `worker/nvworker/{qc.py,models.py,pipeline.py}` | 품질 검사, 모델 로드, 단계 표·해시 | 백엔드 |
| `worker/nvworker/stages/refmask.py` | 삭제 | 백엔드 |
| `worker/nvworker/sql/{volume.sql,models.sql}` | 볼륨 기록, ACTIVE 모델 조회 | DB |
| `worker/nvworker/__main__.py` | `rerun` 개발 명령 | 백엔드 |
| `worker/tests/fixtures/make_tiny_onnx.py` | 문턱값 ONNX·무작위 ONNX 생성 | 시험 |
| `worker/tests/{test_segment_geometry.py,test_reproducibility.py,test_qc.py}` | TST-SEG-002, TST-PERF-001, QC | 시험 |
| `internal/results/job_detail.go` | 단계 시간·모델 판 | 백엔드 |
| `web/src/features/worklist/StageProgress.tsx · web/src/features/viewer/JobInfoPanel.tsx · web/src/components/AssistBanner.tsx` | 진행률·시간·모델 판 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 단계 (상세설계 13.1~13.2)

| 단계 | 내용 | 산출물 (`work/{job_id}/`) |
|---|---|---|
| LOAD | 비식별 사본 → SimpleITK 볼륨, `geometry.volume_geometry`, 간격 불균일 > 10% → `E_GEOMETRY`, `volume` 기록 | `vol.nii.gz` |
| PREPROCESS | LPS 정렬 → 0.5mm 등방 선형 보간 → 0.5~99.5 백분위 정규화 → 윌리스 고리 상자 crop(160×160×96mm, 볼륨 위쪽 절반에서 밝은 혈관 영역 중심) | `pre.nii.gz`, `crop.json`(상자 LPS 좌표) |
| SEGMENT | 96³ 슬라이딩 윈도(겹침 0.25, 가우시안 가중) ONNX → argmax → crop 되돌리기 → **원본 격자로 최근접 재표본** | `seg_multi.nii.gz`, `vessel.nii.gz` |
| QC | 혈관 부피(mL)·연결 요소 수가 학습셋 1~99 백분위(모델 설정에 기록) 밖 → `E_QC_VESSEL` | `qc.json` |
| EXPORT·SEND | 기존 (SEG: 혈관 1세그먼트, 다중 클래스는 W07-02에서 위치 라벨용으로만) | — |

- 전처리 함수는 `ml`이 그대로 import한다 (학습·추론 불일치 방지). 이 파일 헤더 `연관:`에 `ml/nvml/datasets.py`.
- 진행률: 각 단계 시작·끝 + SEGMENT 윈도 10%마다 `job.changed`(트랜잭션 짧게, 임대 연장 겸용).

### 재현성 (TST-PERF-001, 상세설계 13.5)

- `pipeline_hash` = sha256(전처리 설정 JSON + `nvworker` 패키지 판 + 단계 표).
- ONNX Runtime: `intra_op_num_threads=4`, `inter_op=1`, 그래프 최적화 수준 고정, 결정적 실행 옵션.
- `result_hash` = sha256(마스크 화소) (+ W07 이후 후보 목록 0.01mm 반올림).
- 같은 작업 3회 → `result_hash` 동일.

### 모델 로드

- ACTIVE `seg` 모델 행 → 파일 SHA-256 = `onnx_sha256` 아니면 `E_MODEL`(재시도 없음, 운영자 알림).
- 작업 시작 시 모델 id를 `job.seg_model_id`에 기록. **작업 도중 모델을 바꾸지 않는다** (W09-01 시험의 전제).

### 처리 시간 (REQ-NFR-001)

- 단계별 `elapsed_ms`를 `job_event.detail`에. 개발 PC에서 공개 데이터 5건 평균을 PR에 기록 (목표 5분, 넘어도 숫자 그대로).

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w06/W06-02-seg-inference.md`
- `- 요구사항: REQ-SEG-001, REQ-PERF-001, REQ-NFR-001 / HAZ-05, HAZ-12 / TST-PERF-001, TST-SEG-002` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/runner.py` (W02-02)
  - `worker/nvworker/stages/deid.py` (W05-01)
  - `worker/nvworker/stages/export.py` (W02-02)
  - `worker/nvworker/geometry.py` (W02-01)
  - `ml/nvml/datasets.py` (W06-01)
  - `db/migrations/0008_models.up.sql` (W06-01)
- 후속 작업(W07-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 후보 검출 (W07-01)
- C++ 가속 (V1 — 프로파일 결과만 기록)
- GPU 추론

## 수용 기준

- [ ] TST-PERF-001 같은 입력·모델·전처리 3회 → `result_hash` 동일
- [ ] TST-SEG-002 문턱값 ONNX로 P3를 돌리면 SEG 관 위치가 팬텀 정답 마스크와 Dice ≥ 0.99 (기하 경로 검증)
- [ ] QC 범위 밖 → `E_QC_VESSEL` → 실패 SR
- [ ] 모델 파일 바꿔치기 → `E_MODEL`
- [ ] 공개 데이터 1건이 실제 모델로 PACS까지 왕복, 3D Slicer 또는 뷰어에서 정렬 확인 (캡처)
- [ ] 처리 시간 5건 평균 기록

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
task test-stack
```

## 주의할 점

- 재표본을 두 번(원본→등방→원본) 하므로 최근접·선형을 섞지 않게 마스크는 언제나 최근접.
- crop 상자를 원본 격자로 되돌릴 때 반올림 한 칸 오차가 생기기 쉽다 — 팬텀 시험이 잡는다.
- ONNX Runtime 메모리: 96³×14채널 float32 출력이 크다. 윈도 단위로 누적하고 바로 버린다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(pipeline): 재현성·분할 기하·QC 시험 추가
feat(db): 0009 volume·해시 컬럼
feat(pipeline): LOAD·PREPROCESS 단계
    └ 본문 끝: Refs: REQ-SEG-001, HAZ-05, TST-SEG-002
feat(pipeline): ONNX CPU 분할 추론과 품질 검사
refactor(worker): 참조 마스크 단계 제거
feat(web): 단계 진행률·처리 시간·모델 판 표시
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w06/W06-02-seg-inference.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w06-02-seg-inference
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W06-02] 분할 추론 슬라이스 (전처리·ONNX CPU 추론·품질 검사·SEG·재현성·진행률)"의 PR 본문 초안을 보여줘.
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
