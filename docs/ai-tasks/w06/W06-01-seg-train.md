<!--
파일: docs/ai-tasks/w06/W06-01-seg-train.md
목적: [W06-01] 분할 모델 학습 슬라이스 (매니페스트·환자 단위 분할·누수 검사·학습·ONNX 등록) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w06/README.md — 6주차 개요
  - docs/ai-tasks/w05/W05-02-uid-relink.md — 선행 작업
  - docs/ai-tasks/w06/W06-02-seg-inference.md — 후속 작업
  - 요구사항: REQ-MDL-001(등록), REQ-PERF-001 / HAZ-09 / TST-DATA-001~003
-->

# [W06-01] 분할 모델 학습 슬라이스 (매니페스트·환자 단위 분할·누수 검사·학습·ONNX 등록)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w06-01-seg-train` (최신 `master`에서 생성) |
| 주차 | 6주차 — 분할 모델 학습·추론 |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W05-02](../w05/W05-02-uid-relink.md) `feat/w05-02-uid-relink` |
| 요구사항 / 위험 / 시험 | REQ-MDL-001(등록), REQ-PERF-001 / HAZ-09 / TST-DATA-001~003 |

## 목표

공개 데이터(TopCoW, Lausanne)를 **환자 단위로 나누고 데이터셋 간 같은 사람을 찾아 뺀 뒤**, 윌리스 고리 다중 클래스 분할 모델을 학습해 ONNX로 내보내고 해시와 함께 등록한다. 성능 목표는 없다 — 학습이 재현되고 기록이 남는 것이 완료 조건이다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0008_models`: `model_version`, `job.seg_model_id` |
| 백엔드 | `ml/nvml/{manifest,split,leakage,train_seg,export_onnx}.py`, `ml/configs/seg_v1.json` · Go `neurovessel models register|list`(해시 계산·`C:/nv-run/models/{name}/{semver}.onnx` 복사·등록), `GET /api/v1/ops/models` |
| 캐싱 | `models:list` 60초, `model.changed`로 무효화 |
| 통신 | 이벤트 `model.changed` |
| 프론트 | `features/ops/ModelsPage`(이름·판·상태·ONNX 해시 앞 12자·학습 데이터 수·코드 SHA, 읽기 전용) |
| 시험 | TST-DATA-001(환자 단위 분할 서로소), TST-DATA-002(누수 검사기가 합성 중복을 찾음), TST-DATA-003(봉인 평가셋을 학습 코드가 열면 예외), 등록 해시 검증, ONNX 내보내기 일치(학습 환경에서만, 마커 `train`) |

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
    class SEG,GATE hl
```

혈관 분할 단계의 모델을 만든다. 모델이 어떤 데이터·코드로 만들어졌는지 기록이 없으면 변경관리(HAZ-09)가 불가능하다.

## 와이어프레임 (UI/UX)

```
/ops/models   (운영자·연구자 읽기)
┌ 모델 ─────────────────────────────────────────────────────────────────┐
├──────┬────────┬────────┬────────────┬──────────┬─────────┬───────────┤
│ 이름  │ 판      │ 상태    │ ONNX 해시   │ 학습 데이터 │ 코드     │ 게이트     │
│ seg  │ 1.0.0  │ ACTIVE* │ 3f9a1c2e…  │ 90명/v1  │ a1b2c3d │ 미실행(W09)│
└──────┴────────┴────────┴────────────┴──────────┴─────────┴───────────┘
* 개발 초기 예외: 첫 등록 모델은 게이트 없이 ACTIVE (W09-01에서 제거)
```

## 개발자 흐름 (DX)

```powershell
ml/.venv/Scripts/python -m nvml.manifest --topcow C:/nv-data/raw/topcow --lausanne C:/nv-data/raw/lausanne --out C:/nv-data/manifest
ml/.venv/Scripts/python -m nvml.split --manifest C:/nv-data/manifest/manifest.csv --version v1
ml/.venv/Scripts/python -m nvml.leakage --manifest C:/nv-data/manifest/manifest.csv      # 중복 후보 보고
ml/.venv/Scripts/python -m nvml.train_seg --config ml/configs/seg_v1.json               # 로컬 CPU 또는 노트북
ml/.venv/Scripts/python -m nvml.export_onnx --ckpt … --out C:/nv-run/models/seg-1.0.0.onnx
go run ./cmd/neurovessel models register --name seg --semver 1.0.0 --onnx C:/nv-run/models/seg-1.0.0.onnx --manifest-sha … --config ml/configs/seg_v1.json
```

## ERD

```mermaid
erDiagram
    model_version ||--o{ job : "사용 모델"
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

이번 작업에서 **새로 만드는 테이블**: `model_version` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0008_models.up.sql / .down.sql` | 모델 표, job 연결 | DB |
| `db/queries/models.sql` | 등록·목록 | DB |
| `internal/models/{service.go,register.go,handlers.go}` | 등록(해시·복사)·목록 API | 백엔드 |
| `cmd/neurovessel/models.go` | `models register|list` | 백엔드 |
| `ml/pyproject.toml · ml/requirements-core.txt · ml/requirements-train.txt` | ml 패키지, CI용·학습용 의존성 분리 | 백엔드 |
| `ml/nvml/{__init__.py,manifest.py,split.py,leakage.py,paths.py}` | 매니페스트, 환자 단위 층화 분할, 누수 검사, 봉인 경로 가드 | 백엔드 |
| `ml/nvml/{train_seg.py,export_onnx.py,datasets.py}` | MONAI 학습, ONNX 내보내기 | 백엔드 |
| `ml/configs/seg_v1.json` | 학습 설정 (`_meta` 헤더) | 백엔드 |
| `ml/tests/{test_split.py,test_leakage.py,test_paths.py,test_export_train.py}` | TST-DATA-001~003, 내보내기(train 마커) | 시험 |
| `web/src/features/ops/ModelsPage.tsx` | 모델 목록 | 프론트 |
| `docs/NeuroVessel/data-sources.md` | 데이터 출처·이용 조건·인용 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 데이터와 이용 조건 (상세설계 9.1)

| 데이터 | 쓰임 | 이용 조건 |
|---|---|---|
| TopCoW (Zenodo, MRA·CTA 쌍, 13개 혈관 라벨) | 분할 학습·평가 | 출처 표기 시 비상업 자유 이용. README·`data-sources.md`에 인용 |
| Lausanne TOF-MRA (OpenNeuro ds003949, CC0) | 검출 학습·평가 (W07) | CC0. 인용 권장 |
| ADAM | **쓰지 않는다** | 기밀유지 서약·목적 외 사용 금지 |

내려받기는 사람이 한다 (`C:/nv-data/raw/`). 스크립트는 내려받지 않는다.

### 매니페스트 (`manifest.csv`, 커밋하지 않음 — 해시만 기록)

열: `dataset, source_id, subject_key, modality, image_path, label_path, voxel_sha256, spacing, has_aneurysm, n_aneurysm, max_diameter_mm, size_bin`. 파일 해시 = 매니페스트 SHA-256 → `model_version.train_manifest_sha256`.

### 분할 (TST-DATA-001)

- 환자(`subject_key`) 단위, 시드 고정, train/val/test = 70/15/15. Lausanne는 크기 구간(`LT3`/`3TO7`/`GE7`/대조군) 층화.
- 결과 `split_v1.csv`는 `C:/nv-data/manifest/`에, **해시는 `ml/configs/splits.json`에 커밋**. 분할을 바꾸면 `v2`로 새로 만든다.
- test 분할 영상은 `C:/nv-data/sealed-test/`로 복사. `nvml/paths.py`의 가드: 학습 모듈(`train_*`)이 `sealed-test` 경로를 열면 `SealedTestAccess` 예외 (TST-DATA-003).

### 누수 검사 (TST-DATA-002, 상세설계 9.4)

1. 화소 배열 SHA-256 완전 일치.
2. 64³로 줄여 정규화한 볼륨의 상관계수 ≥ 0.98 → 동일인 의심 목록.
3. TopCoW의 `MRA_Lausanne` 20건 ↔ ds003949 대조군을 특히 확인. 의심 쌍은 **검출 평가셋(Lausanne test)에서 제외**하고 `leakage_report.md`(C:/nv-run/reports/)에 남긴다. 사람 눈 확인 칸을 둔다.

### 분할 모델 (상세설계 13.2, 다중 클래스로 시작)

- MONAI 3D UNet, 채널 (16,32,64,128), 출력 14(배경 + TopCoW 13 혈관). 혈관 이진 마스크 = 배경 아님.
- 입력 96³ 패치, 0.5mm 등방, 강도 0.5~99.5 백분위 정규화 (전처리 코드는 W06-02 worker와 **같은 함수**를 import — `ml`이 `worker`를 editable 설치).
- 손실 Dice+CE (+clDice는 선택, 설정 플래그). 학습 기록(손실·val Dice)은 `C:/nv-run/reports/train/{run}/`.
- ONNX: opset 17, 입력 `[1,1,96,96,96]` 고정. 내보내기 후 같은 입력에서 torch와 ONNX 출력 최대 차이 < 1e-4 (`train` 마커 시험).

### 등록

- `models register`: 파일 SHA-256 계산 → `C:/nv-run/models/{name}/{semver}.onnx`로 복사(이미 있으면 해시 비교) → `model_version` INSERT(`code_git_sha`는 `git rev-parse HEAD`, 작업 트리가 더러우면 거부).
- **개발 초기 예외:** 해당 이름에 ACTIVE가 없으면 첫 등록을 ACTIVE로. 이 예외 코드에 `// W09-01(공통 MLOps 모듈 연결)에서 제거` 주석.
- 이 `model_version` 테이블은 **로컬 등록**이다. W09-01에서 공통 MLOps 모듈(PackVision)의 모델 원장에 연결되면, 원장이 원본이 되고 이 테이블은 `ledger_id`를 가진 사본이 된다. 그래서 원장 기능(게이트·배포 이력)을 여기서 미리 만들지 않는다.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w06/W06-01-seg-train.md`
- `- 요구사항: REQ-MDL-001(등록), REQ-PERF-001 / HAZ-09 / TST-DATA-001~003` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/geometry.py` (W02-01)
  - `db/migrations/0005_job_queue.up.sql` (W04-01)
  - `internal/platform/cache/cache.go` (W01-02)
  - `web/src/features/ops/JobsPage.tsx` (W04-01)
- 후속 작업(W06-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- worker 추론 (W06-02)
- 게이트·활성화 API (W09-01, 공통 MLOps 모듈 연결)
- CTA 학습 (V1)
- 하이퍼파라미터 탐색

## 수용 기준

- [ ] TST-DATA-001 train/val/test 환자 집합 서로소, 크기 구간 비율 차이 ≤ 5%p
- [ ] TST-DATA-002 합성 중복(같은 볼륨·잡음만 다른 볼륨)을 누수 검사기가 찾음
- [ ] TST-DATA-003 학습 모듈이 봉인 경로를 열면 예외
- [ ] 모델 1회 이상 학습·내보내기·등록 완료, val Dice를 PR에 숫자 그대로 기록 (목표 없음)
- [ ] 더러운 작업 트리에서 등록 거부, 같은 이름·판 재등록 거부
- [ ] 화면: 등록 직후 모델 목록에 실시간 표시 (`model.changed`)

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
ml/.venv/Scripts/python -m pytest ml -m "not train" -q
```

## 주의할 점

- torch·monai는 worker 가상환경에 설치하지 않는다 (CI·추론을 가볍게).
- TopCoW 라벨 번호와 혈관 이름 대응을 `ml/configs/seg_v1.json`에 표로 고정한다 — W07-02 위치 라벨이 이 표를 쓴다.
- 학습이 오래 걸리면 패치 수·epoch를 줄여서라도 한 번 끝까지 돌리고 숫자를 남긴다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(ml): 환자 단위 분할·누수·봉인 경로 시험 추가
feat(ml): 데이터 매니페스트·분할·누수 검사
    └ 본문 끝: Refs: REQ-PERF-001, HAZ-09, TST-DATA-001~003
feat(ml): 다중 클래스 분할 학습과 ONNX 내보내기
feat(db): 0008 model_version
feat(models): 모델 등록·목록 명령과 API
feat(web): 모델 목록 화면
docs: 데이터 출처·이용 조건
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w06/W06-01-seg-train.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w06-01-seg-train
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W06-01] 분할 모델 학습 슬라이스 (매니페스트·환자 단위 분할·누수 검사·학습·ONNX 등록)"의 PR 본문 초안을 보여줘.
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
