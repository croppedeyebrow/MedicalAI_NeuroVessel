<!--
파일: docs/ai-tasks/w02/W02-01-geometry-phantom.md
목적: [W02-01] 좌표 규약·팬텀·DICOM 변환·업로드 슬라이스 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w02/README.md — 2주차 개요
  - docs/ai-tasks/w01/W01-03-login.md — 선행 작업
  - docs/ai-tasks/w02/W02-02-pacs-roundtrip.md — 후속 작업
  - 요구사항: REQ-SEG-001 / HAZ-05 / TST-COORD-001~004
-->

# [W02-01] 좌표 규약·팬텀·DICOM 변환·업로드 슬라이스

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w02-01-geometry-phantom` (최신 `master`에서 생성) |
| 주차 | 2주차 — 좌표·팬텀·PACS 왕복 |
| 계획 시간 | 7h |
| 선행 작업 (master 병합 필요) | [W01-03](../w01/W01-03-login.md) `feat/w01-03-login` |
| 요구사항 / 위험 / 시험 | REQ-SEG-001 / HAZ-05 / TST-COORD-001~004 |

## 목표

좌표가 뒤바뀌는 위험(HAZ-05)을 처음부터 막기 위해 **LPS 좌표 규약 모듈, 정답을 아는 합성 팬텀 4종, NIfTI→DICOM 변환기, PACS 업로드 도구**를 만든다. 이후 모든 영상 시험은 여기서 만든 팬텀으로 돈다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 없음 — 영상 메타는 W02-02에서 수신할 때 기록한다 |
| 백엔드 | `nvworker/geometry.py`(유일한 좌표 변환 모듈), `tools/phantom`(P1~P4 + 정답 JSON), `tools/nifti2dcm`(RAS→LPS, MR·CT, 가짜 환자 정보 옵션), `tools/upload`(pacs REST 병렬 업로드) |
| 캐싱 | 없음 — 개발 도구 |
| 통신 | pacs REST `POST /instances` 업로드 (촬영 장비 모사) |
| 프론트 | 없음 — 업로드 결과는 Orthanc Explorer로 확인, 판독 목록은 W02-02 |
| 시험 | TST-COORD-001~004, NIfTI↔DICOM 왕복(TST-COORD-002), 업로드 stack 시험(인스턴스 수 일치) |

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
    class SCAN,PACS hl
```

촬영 장비 역할. 공개 데이터와 팬텀을 실제 병원 영상처럼 DICOM으로 만들어 PACS에 넣는다.

## 와이어프레임 (UI/UX)

```
(화면 없음)
```

## 개발자 흐름 (DX)

```powershell
worker/.venv/Scripts/python -m tools.phantom --out C:/nv-data/phantom          # P1~P4 NIfTI + truth.json
worker/.venv/Scripts/python -m tools.nifti2dcm C:/nv-data/phantom/P4.nii.gz --modality MR --out C:/nv-data/dicom/P4 --fake-phi
worker/.venv/Scripts/python -m tools.upload C:/nv-data/dicom/P4 --to pacs
task seed-phantoms        # 위 세 줄을 P1~P4 전부
task test-py -- -k coord
```

## ERD

이번 작업은 DB 테이블을 만들거나 바꾸지 않는다. 전체 ERD는 [01-아키텍처 5장](../01-아키텍처.md).

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `worker/nvworker/geometry.py` | index↔LPS, RAS↔LPS, 볼륨 기하 추출·검증, 슬라이스 간격 계산 | 백엔드 |
| `worker/tests/test_geometry.py` | TST-COORD-001·003·004 | 시험 |
| `tools/__init__.py · tools/README.md` | 개발 도구 패키지 (worker venv 사용) | DX |
| `tools/phantom/{__init__.py,make.py}` | P1 기준점, P2 비등방·경사, P3 관+구, P4 좌우 | 백엔드 |
| `tools/nifti2dcm/{__init__.py,convert.py}` | NIfTI → DICOM 시리즈, 참조 마스크 보관 | 백엔드 |
| `tools/upload/{__init__.py,upload.py}` | 폴더 → pacs 업로드 | 통신 |
| `tools/tests/{test_phantom.py,test_nifti2dcm.py,test_upload_stack.py}` | 팬텀 정답, 왕복, 업로드 | 시험 |
| `docs/NeuroVessel/coordinate-convention.md` | 좌표 규약 설명 (그림 포함) | DX |
| `Taskfile.yml` | `seed-phantoms` 태스크 추가 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### geometry.py (다른 파일에서 좌표 계산 금지 — 00-공통규칙 3-5)

```python
def index_to_lps(img_geom: Geometry, ijk: tuple[float, float, float]) -> np.ndarray: ...   # 인덱스(연속) → LPS mm
def lps_to_index(img_geom: Geometry, lps: np.ndarray) -> np.ndarray: ...                   # LPS mm → 인덱스(연속)
def ras_affine_to_lps(affine_ras: np.ndarray) -> np.ndarray: ...                           # NIfTI affine → LPS
def slice_spacing(positions: list[np.ndarray], normal: np.ndarray) -> SpacingReport: ...   # 인접 IPP 차이, 불균일 비율
def volume_geometry(sitk_img) -> Geometry: ...                                             # origin, spacing, direction(3x3)
```

- `Geometry`는 불변 dataclass. direction 행렬은 직교성 검사(오차 1e-4), 실패 시 `GeometryError(E_GEOMETRY)`.
- `SpacingReport.irregular_ratio > 0.10`이면 `E_GEOMETRY` (상세설계 11장).

### 팬텀 (상세설계 9.5)

| 이름 | 크기·간격 | 내용 | 정답 |
|---|---|---|---|
| P1 | 96³, 0.5mm 등방 | 비대칭 위치 1화소 점 8개 | `points_lps` |
| P2 | 128×128×64, 0.4×0.4×1.0mm, 경사 20° | P1과 같은 점 | `points_lps` |
| P3 | 160×160×96, 0.5mm | 지름 3mm 관 Y자 분지 + 분지부에 지름 2·4·6·8mm 구 | `spheres[{center_lps, diameter_mm}]`, 혈관 마스크 |
| P4 | 128³, 0.5mm | 환자 **왼쪽**에만 지름 6mm 구 + 관 | `spheres[{…, side:"L"}]` |

- 밝기: 혈관·구 = 1000, 배경 = 100 + 가우시안 잡음(σ=20, 시드 고정).
- `truth.json`에는 좌표만 (LPS mm). 파일 이름 `P{n}.nii.gz`, `P{n}.mask.nii.gz`, `P{n}.truth.json`.

### nifti2dcm

| 태그 | 값 |
|---|---|
| SOP Class | MR Image Storage (`--modality MR`), CT Image Storage (`CT`, RescaleSlope/Intercept로 HU 보존) |
| ImagePositionPatient | 슬라이스 k의 LPS 위치 (`ras_affine_to_lps`) |
| ImageOrientationPatient | LPS 행·열 방향 코사인 |
| PixelSpacing | **[행 간격, 열 간격]** 순서 (흔한 실수) |
| SliceThickness / SpacingBetweenSlices | 간격 |
| SeriesDescription / StudyDescription | `TOF 3D MRA` / `NV PHANTOM` (라우팅 통과용, W03-02) |
| BodyPartExamined / PatientAge | `HEAD` / `045Y` |
| UID | `2.25.{uuid 정수}` 새로 생성 |
| `--fake-phi` | 가짜 이름·ID·생년월일·기관명 (W05-01 비식별 시험용, `tools/fakephi`와 같은 가짜 목록) |

- 참조 마스크가 있으면 `C:/nv-data/refmask/{sha256(SeriesInstanceUID)[:16]}.nii.gz`로 복사한다 (W02-02 참조 마스크 단계가 찾는 위치, W06-02에서 제거).

### upload

- `POST {pacs}/instances` 병렬 4, 실패 3회 재시도, 끝에 업로드 수·Orthanc 시리즈 ID 출력. 식별 정보 출력 금지.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w02/W02-01-geometry-phantom.md`
- `- 요구사항: REQ-SEG-001 / HAZ-05 / TST-COORD-001~004` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/pyproject.toml` (W01-01)
  - `worker/nvworker/log.py` (W01-02)
  - `Taskfile.yml` (W01-01)
- 후속 작업(W02-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 공개 데이터 내려받기·매니페스트 (W06-01)
- DB 기록 (W02-02)
- 비식별 (W05-01)

## 수용 기준

- [ ] TST-COORD-001 P1 기준점 인덱스→LPS→인덱스 왕복 오차 ≤ 0.5 voxel
- [ ] TST-COORD-002 NIfTI→DICOM→SimpleITK 볼륨: 화소 동일, affine 오차 ≤ 1e-4
- [ ] TST-COORD-003 P2(경사·비등방) 0.5mm 등방 재표본 후 기준점 위치 오차 ≤ 0.5mm
- [ ] TST-COORD-004 P4 구 중심의 LPS x 부호가 '왼쪽'(+x)
- [ ] 업로드 후 pacs의 인스턴스 수 = 슬라이스 수 (stack)
- [ ] `geometry.py` 밖에서 `origin + spacing *` 패턴이 없음 (`rg`로 확인, PR에 출력)

## 확인 명령

```powershell
task lint test-py check-headers
task stack-up; task seed-phantoms; task test-stack
```

## 주의할 점

- NIfTI는 qform·sform이 다를 수 있다. nibabel `get_best_affine()` 대신 sform 우선·없으면 qform을 명시적으로 고르고 이유를 주석으로.
- SimpleITK 방향 행렬은 열 우선/행 우선을 헷갈리기 쉽다. 시험은 반드시 비대칭 팬텀으로.
- LPS +x는 환자 왼쪽이다. 화면의 왼쪽이 아니다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(worker): 좌표 왕복·좌우 팬텀 시험 추가
feat(worker): LPS 좌표 규약 모듈 geometry
    └ 본문 끝: Refs: REQ-SEG-001, HAZ-05, TST-COORD-001~004
feat(tools): 합성 팬텀 P1~P4 생성기
feat(tools): NIfTI→DICOM 변환기
feat(tools): pacs 업로드 도구와 seed-phantoms 태스크
docs: 좌표 규약 문서
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w02/W02-01-geometry-phantom.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w02-01-geometry-phantom
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W02-01] 좌표 규약·팬텀·DICOM 변환·업로드 슬라이스"의 PR 본문 초안을 보여줘.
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
