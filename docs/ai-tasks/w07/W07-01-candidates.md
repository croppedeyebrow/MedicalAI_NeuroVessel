<!--
파일: docs/ai-tasks/w07/W07-01-candidates.md
목적: [W07-01] 동맥류 후보 슬라이스 (후보 생성·패치 분류 학습·NMS·임계값·후보 저장) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w07/README.md — 7주차 개요
  - docs/ai-tasks/w06/W06-02-seg-inference.md — 선행 작업
  - docs/ai-tasks/w07/W07-02-measure-sr.md — 후속 작업
  - 요구사항: REQ-DET-001 / HAZ-01, HAZ-02 / TST-DET-002~003
-->

# [W07-01] 동맥류 후보 슬라이스 (후보 생성·패치 분류 학습·NMS·임계값·후보 저장)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w07-01-candidates` (최신 `master`에서 생성) |
| 주차 | 7주차 — 동맥류 후보·크기·SR |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W06-02](../w06/W06-02-seg-inference.md) `feat/w06-02-seg-inference` |
| 요구사항 / 위험 / 시험 | REQ-DET-001 / HAZ-01, HAZ-02 / TST-DET-002~003 |

## 목표

혈관 마스크에서 동맥류 후보를 넉넉히 만들고(민감도 우선), 작은 3D CNN으로 걸러 점수를 매겨 저장한다. 결과 상태가 처음으로 실제 `CANDIDATES`/`NO_CANDIDATES`가 된다. **후보 생성기가 정답 동맥류를 얼마나 포함하는지**를 숫자로 남긴다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0010_candidate`: `candidate`, `job.det_model_id` |
| 백엔드 | Python `detect/{candidates,classify,nms}.py`, `stages/detect.py` · `ml/nvml/{train_cls,cand_recall}.py` · Go `GET /api/v1/jobs/{id}/candidates`, 판독 목록 후보 수 |
| 캐싱 | 없음 — 후보는 작업 결과(판정)라 DB에서 읽는다 |
| 통신 | `job.changed`에 `outcome`·후보 수 |
| 프론트 | 판독 목록 `AI 후보 n개`(OutcomeBadge), 작업 정보 후보 표(번호·점수 3단계·LPS 좌표) |
| 시험 | TST-DET-002(P3 팬텀 구 4개를 후보 생성이 100% 포함), TST-DET-003(NMS·임계값·outcome 매핑), 후보 포함률 보고(Lausanne train, ≥ 98% 목표 — 숫자 기록) |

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
    class DET hl
```

동맥류 후보 검출. 후보 생성에서 빠진 동맥류는 분류기가 되살릴 수 없으므로 첫 단계는 민감도 최대 (HAZ-01).

## 와이어프레임 (UI/UX)

```
작업 정보 칸
┌ AI 후보 3개 ─────────────────────────────────────┐
│ # │ 신뢰  │ 위치(LPS mm)            │ (W07-02: 위치 라벨·지름) │
│ 1 │ 높음  │ (-12.4, 30.1, 18.0)     │                         │
│ 2 │ 중간  │ ( 14.0, 28.2, 20.5)     │                         │
│ 3 │ 낮음  │ (  2.1, 35.9, 12.2)     │                         │
└──────────────────────────────────────────────────┘
(점수 숫자는 화면에 표시하지 않는다 — 확률로 오해, 기획서 16.2)
```

## 개발자 흐름 (DX)

```powershell
ml/.venv/Scripts/python -m nvml.cand_recall --split v1 --part train        # 후보 포함률 보고
ml/.venv/Scripts/python -m nvml.train_cls --config ml/configs/det_v1.json
ml/.venv/Scripts/python -m nvml.export_onnx --kind cls --ckpt … --out C:/nv-run/models/det-1.0.0.onnx
go run ./cmd/neurovessel models register --name det --semver 1.0.0 --onnx C:/nv-run/models/det-1.0.0.onnx …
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
    }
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
```

이번 작업에서 **새로 만드는 테이블**: `candidate` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0010_candidate.up.sql / .down.sql` | 후보, det 모델 연결 | DB |
| `db/queries/results.sql` | 후보 조회, 목록 후보 수 | DB |
| `worker/nvworker/detect/{__init__.py,candidates.py,classify.py,nms.py}` | 후보 생성·분류·NMS | 백엔드 |
| `worker/nvworker/stages/detect.py · worker/nvworker/sql/candidates.sql` | DETECT 단계, 후보 저장 | 백엔드·DB |
| `ml/nvml/{train_cls.py,cand_recall.py}` | 패치 분류 학습, 후보 포함률 | 백엔드 |
| `ml/configs/det_v1.json` | 분류기·임계값 설정 | 백엔드 |
| `worker/tests/{test_candidates.py,test_nms.py,test_outcome.py}` | TST-DET-002~003 | 시험 |
| `internal/results/{candidates.go,handlers.go}` | 후보 API | 백엔드 |
| `web/src/features/viewer/CandidateTable.tsx · web/src/components/OutcomeBadge.tsx` | 후보 표, 후보 수 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 1단계 후보 생성 (규칙, 기획서 13.3)

- 혈관 마스크 거리 변환의 국소 최대점 + 헤시안 고유값 기반 구 모양 점수(blobness, σ = 1·1.5·2mm).
- 3D 골격(`skimage.morphology.skeletonize`)의 분지점 8mm 이내 가중.
- 윌리스 고리 상자(PREPROCESS `crop.json`) 밖 제외.
- 환자당 30~80개 목표(설정값), 중심 간 2mm 이내 병합.
- 모든 좌표는 `geometry.index_to_lps`로 LPS mm 변환 후 저장.

### 2단계 패치 분류

- 후보 중심 32³(0.5mm → 16mm) 패치, 채널 2(강도·혈관 마스크).
- 작은 3D CNN(4층) — `ml/nvml/train_cls.py`. 양성 = Lausanne 정답 중심과 거리 ≤ max(정답 반지름, 3mm)인 후보.
- 증강: 회전·뒤집기 (좌우 뒤집기 시 위치 라벨도 뒤집기 — W07-02와 공유하는 표).
- **임계값:** val 분할에서 '검사당 오탐 1개'가 되는 점수 → `det_v1.json.threshold`에 고정, 모델 등록 설정에 포함.

### NMS·결과 상태

- 점수 내림차순 3D NMS(4mm) → 임계값 이상만 저장, `ordinal` 1부터.
- `outcome = CANDIDATES` (≥1) / `NO_CANDIDATES` (0). 화면 신뢰 3단계: 임계값~+0.15 낮음, ~+0.3 중간, 그 위 높음 (설정).

### 후보 포함률 (기획서 13.3 목표 ≥ 98%)

`cand_recall`이 train 분할에서 정답 동맥류 중 후보에 포함된 비율을 크기 구간별로 보고 → `C:/nv-run/reports/cand_recall_v1.md`, 숫자를 PR에.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w07/W07-01-candidates.md`
- `- 요구사항: REQ-DET-001 / HAZ-01, HAZ-02 / TST-DET-002~003` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/stages/segment.py` (W06-02)
  - `worker/nvworker/geometry.py` (W02-01)
  - `worker/nvworker/models.py` (W06-02)
  - `ml/nvml/split.py` (W06-01)
  - `internal/models/register.go` (W06-01)
  - `web/src/components/OutcomeBadge.tsx` (W04-02)
- 후속 작업(W07-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 지름·위치 라벨·후보 SR (W07-02)
- 화면 마커 (W07-02)
- 히트맵 방식 비교 실험 (V1 ADR)

## 수용 기준

- [ ] TST-DET-002 P3 팬텀 구 4개(2·4·6·8mm)가 후보 생성 결과에 모두 포함 (거리 ≤ 2mm)
- [ ] TST-DET-003 NMS·임계값·outcome 매핑 단위 시험
- [ ] 후보 포함률(train)을 크기 구간별로 PR에 기록
- [ ] 분류 모델 학습·등록 1회, val 검사당 오탐 1개 지점의 민감도 기록 (목표 미달이어도 그대로)
- [ ] 공개 데이터 1건 왕복 → 판독 목록 `AI 후보 n개`, 작업 정보에 후보 표
- [ ] 점수 숫자가 화면에 나오지 않음

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
task test-stack
```

## 주의할 점

- 후보 생성이 너무 많으면 분류 시간이 길어진다. 처리 시간(W06-02)을 다시 재서 PR에 적는다.
- Lausanne 라벨은 구 근사(약한 라벨)일 수 있다 — 내려받은 뒤 실제 형식을 확인하고 `data-sources.md`에 적는다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(pipeline): 팬텀 후보 포함·NMS·결과 상태 시험 추가
feat(db): 0010 candidate
feat(pipeline): 규칙 기반 후보 생성
    └ 본문 끝: Refs: REQ-DET-001, HAZ-01, TST-DET-002
feat(ml): 패치 분류 학습·후보 포함률 보고
feat(pipeline): 패치 분류·NMS·임계값
feat(results): 후보 API와 목록 후보 수
feat(web): 후보 표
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
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W07-01] 동맥류 후보 슬라이스 (후보 생성·패치 분류 학습·NMS·임계값·후보 저장)"의 PR 본문 초안을 보여줘.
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
