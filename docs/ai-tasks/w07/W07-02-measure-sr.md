<!--
파일: docs/ai-tasks/w07/W07-02-measure-sr.md
목적: [W07-02] 크기·위치·후보 SR 슬라이스 (지름 측정·위치 라벨·TID 1500·화면 마커) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w07/README.md — 7주차 개요
  - docs/ai-tasks/w07/W07-01-candidates.md — 선행 작업
  - docs/ai-tasks/w08/W08-01-eval-report.md — 후속 작업
  - 요구사항: REQ-DET-001, REQ-OUT-001, REQ-OUT-002 / HAZ-03, HAZ-05 / TST-MEAS-001, TST-OUT-004, TST-COORD-005
-->

# [W07-02] 크기·위치·후보 SR 슬라이스 (지름 측정·위치 라벨·TID 1500·화면 마커)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w07-02-measure-sr` (최신 `master`에서 생성) |
| 주차 | 7주차 — 동맥류 후보·크기·SR |
| 계획 시간 | 7h |
| 선행 작업 (master 병합 필요) | [W07-01](../w07/W07-01-candidates.md) `feat/w07-01-candidates` |
| 요구사항 / 위험 / 시험 | REQ-DET-001, REQ-OUT-001, REQ-OUT-002 / HAZ-03, HAZ-05 / TST-MEAS-001, TST-OUT-004, TST-COORD-005 |

## 목표

후보마다 추정 지름과 위치 라벨(ACom, L_MCA …)을 붙이고, 후보 목록을 **DICOM SR(TID 1500)** 로 PACS에 보낸다. 판독 화면에는 후보 마커와 패널이 보인다. 팬텀으로 측정 오차와 좌우 라벨을 검증한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 없음 — `candidate.diameter_mm`·`location_label`·`size_bin`은 W07-01 표에 있다 (이번에 값을 채운다) |
| 백엔드 | Python `stages/measure.py`(국소 분리·최대 Feret·등가구 지름), `detect/location.py`(다중 클래스 분할에서 가장 가까운 혈관, 5mm 초과 `OTHER`), `dicomout/sr.py`(후보 SR), 후보 구 SEG(선택 세그먼트) |
| 캐싱 | 없음 |
| 통신 | 후보 SR C-STORE, 후보 API에 지름·라벨 |
| 프론트 | `viewer/CandidateMarkers`(Cornerstone 주석, LPS → 월드 좌표), `viewer/CandidatePanel`(위치·지름 `추정`·신뢰 3단계, 클릭 이동) |
| 시험 | TST-MEAS-001(P3 지름 4·6·8mm 오차 ≤ 0.5mm, 2mm는 보고만), TST-COORD-005(P4 → `L_` 라벨), TST-OUT-004(SR 다시 읽어 측정 그룹 수·좌표·FoR 일치), 마커 좌표 변환 Vitest |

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
    class MEAS,OUT hl
```

크기·위치를 붙이고 결과를 표준 형식(SR)으로 만든다. 크기가 틀리면 추적 판단이 틀린다 (HAZ-03).

## 와이어프레임 (UI/UX)

```
/viewer/:jobId
┌ 축상 ───────────────────────┐ ┌ AI 후보 2개 ───────────────────────────┐
│        A                    │ │ ① L_MCA  추정 4.2mm  신뢰 높음  [이동] │
│ R   ◯①          L          │ │ ② ACOM   추정 2.6mm  신뢰 낮음  [이동] │
│          ◯②                 │ │ 지름은 연구용 추정값입니다             │
│        P                    │ │ (W08-02: 확정·수정·기각 버튼)          │
└─────────────────────────────┘ └────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
task test-py -- -k "measure or location or sr"
task dev    # 후보 있는 검사 열기 → 마커 클릭
worker/.venv/Scripts/python -c "import pydicom,sys; d=pydicom.dcmread(sys.argv[1]); print(len(d.ContentSequence))" C:/nv-run/work/42/out/sr.dcm
```

## ERD

이번 작업은 DB 테이블을 만들거나 바꾸지 않는다. 전체 ERD는 [01-아키텍처 5장](../01-아키텍처.md).

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `worker/nvworker/stages/measure.py` | 국소 분리·지름 | 백엔드 |
| `worker/nvworker/detect/location.py · worker/nvworker/detect/labels.py` | 위치 라벨, TopCoW 라벨 표(`seg_v1.json`과 같은 표) | 백엔드 |
| `worker/nvworker/dicomout/sr.py` | 후보 SR (TID 1500) | 백엔드 |
| `worker/nvworker/dicomout/seg.py` | 후보 구 세그먼트(선택) | 백엔드 |
| `worker/nvworker/stages/export.py` | SEG + 후보 SR, relink 경유 | 백엔드 |
| `worker/tests/{test_measure.py,test_location.py,test_candidate_sr.py}` | TST-MEAS-001, TST-COORD-005, TST-OUT-004 | 시험 |
| `internal/results/candidates.go` | 지름·라벨 제공 | 백엔드 |
| `web/src/features/viewer/{CandidateMarkers.tsx,CandidatePanel.tsx,lpsToWorld.ts}` | 마커·패널·좌표 변환 | 프론트 |
| `web/src/features/viewer/lpsToWorld.test.ts` | 좌표 변환 시험 | 시험 |
| `docs/NeuroVessel/dicom-conformance.md` | 보내는 SOP Class·SR 구조·사설 코드 표 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 지름 (기획서 13.4)

- 후보 중심 16mm 패치에서 혈관 마스크와 분류 점수 지도로 동맥류 영역 국소 분리 → 최대 Feret 지름(보고값), 등가구 지름(참고).
- 화면·SR 표기 **"추정 지름(연구용)"**. `size_bin`은 최대 지름 기준.

### 위치 라벨

- W06-02 `seg_multi.nii.gz`에서 후보 중심에 가장 가까운 혈관 클래스(유클리드, LPS mm). 거리 > 5mm → `OTHER`.
- 좌우는 클래스 이름이 아니라 **LPS x 부호**로 다시 확인해, 둘이 어긋나면 `OTHER` + `job_event.detail.location_conflict=true` (분할 좌우 오류 탐지용).
- 라벨 표는 `detect/labels.py` 하나 (`ml/configs/seg_v1.json`과 내용 비교 시험).

### 후보 SR (기획서 14.2)

| 항목 | 값 |
|---|---|
| 문서 | `Comprehensive3DSR`, TID 1500 `MeasurementReport`, 공통부(`common_sr.py`) 그대로 |
| 측정 그룹 | 후보 1개당 1개, 추적 ID = `ordinal` |
| 소견 | `Aneurysm (suspected)` 코드 + 보조 문구 |
| 소견 위치 | 위치 라벨 → SNOMED CT 혈관 코드 (표는 `dicom-conformance.md`, 코드값은 구현 시 확인), `OTHER`는 사설 `99NV` |
| 영역 | `ImageRegion3D` POINT (LPS mm), Frame of Reference = **원본** (relink 결과) |
| 측정 | 지름 mm, 방법 `추정(연구용)` |
| 신뢰 | 점수(0~1)를 정성 평가로 (화면은 3단계만) |
| 결과 상태 | `CANDIDATES` (상태 항목은 W04-02와 같은 코드) |

### 화면

- 마커: SR이 아니라 `/candidates` API의 LPS 좌표를 쓴다 (화면은 PACS SR 파싱을 하지 않음). `lpsToWorld.ts` — Cornerstone 월드 좌표가 LPS와 같은지 시험으로 고정.
- 패널 클릭 → 세 뷰포트를 그 점으로 이동.
- 마커 끄기 토글 (기획서 16.2 자동화 편향 대응), 기본값 켬.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w07/W07-02-measure-sr.md`
- `- 요구사항: REQ-DET-001, REQ-OUT-001, REQ-OUT-002 / HAZ-03, HAZ-05 / TST-MEAS-001, TST-OUT-004, TST-COORD-005` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/detect/candidates.py` (W07-01)
  - `worker/nvworker/stages/segment.py` (W06-02)
  - `worker/nvworker/dicomout/common_sr.py` (W04-02)
  - `worker/nvworker/dicomout/relink.py` (W05-02)
  - `web/src/features/viewer/ViewerPage.tsx` (W03-01)
  - `web/src/features/viewer/CandidateTable.tsx` (W07-01)
- 후속 작업(W08-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 검토 버튼 (W08-02)
- 형태 분석·파열 위험 (범위 밖)
- Secondary Capture (V1)

## 수용 기준

- [ ] TST-MEAS-001 P3 지름 4·6·8mm 측정 오차 ≤ 0.5mm, 2mm 결과는 숫자만 기록
- [ ] TST-COORD-005 P4 후보 위치 라벨이 `L_`로 시작, 좌우 충돌 시 `OTHER`
- [ ] TST-OUT-004 후보 SR을 다시 읽어 측정 그룹 수 = 후보 수, 점 좌표·FoR가 원본과 일치
- [ ] pacs에서 원본 Study 아래 SEG·SR 모두 존재
- [ ] 화면: 마커 번호와 패널 번호 일치, 클릭 이동, 마커 끄기
- [ ] `lpsToWorld.test.ts` 통과

## 확인 명령

```powershell
task lint test test-py test-web check-headers
task test-stack
```

## 주의할 점

- SR 좌표는 픽셀이 아니라 3D 환자 좌표(SCOORD3D)다. 2D SCOORD와 섞지 않는다.
- OHIF·3D Slicer가 이 SR을 어떻게 보여 주는지는 '참고 캡처'로만 남기고 호환성을 주장하지 않는다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(pipeline): 팬텀 지름·좌우 라벨 시험 추가
feat(pipeline): 지름 측정과 위치 라벨
    └ 본문 끝: Refs: REQ-DET-001, HAZ-03, TST-MEAS-001
test(dicomout): 후보 SR 다시 읽기 시험 추가
feat(dicomout): 후보 SR TID 1500
    └ 본문 끝: Refs: REQ-OUT-001, HAZ-05, TST-OUT-004
feat(web): 후보 마커·패널·위치 이동
docs: DICOM 적합성 표
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w07/W07-02-measure-sr.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w07-02-measure-sr
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W07-02] 크기·위치·후보 SR 슬라이스 (지름 측정·위치 라벨·TID 1500·화면 마커)"의 PR 본문 초안을 보여줘.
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
