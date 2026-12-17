<!--
파일: docs/ai-tasks/w07/W07-02-measure-sr.md
목적: [W07-02] 크기·위치·후보 SR 슬라이스 (지름 측정·위치 라벨·TID 1500·제외됨 기록·화면 마커) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w07/README.md — 7주차 개요
  - docs/ai-tasks/w07/W07-01-candidates.md — 선행 작업
  - docs/ai-tasks/w08/W08-01-eval-report.md — 후속 작업
  - 요구사항: REQ-DET-001, REQ-DET-002, REQ-OUT-001, REQ-OUT-002 / HAZ-03, HAZ-05, HAZ-13 / TST-MEAS-001, TST-OUT-004, TST-COORD-005
-->

# [W07-02] 크기·위치·후보 SR 슬라이스 (지름 측정·위치 라벨·TID 1500·제외됨 기록·화면 마커)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w07-02-measure-sr` (최신 `master`에서 생성) |
| 주차 | 7주차 — 동맥류 후보·해부학 필터·크기·SR ✚ |
| 계획 시간 | 7h |
| 선행 작업 (master 병합 필요) | [W07-01](../w07/W07-01-candidates.md) `feat/w07-01-candidates` |
| 요구사항 / 위험 / 시험 | REQ-DET-001, REQ-DET-002, REQ-OUT-001, REQ-OUT-002 / HAZ-03, HAZ-05, HAZ-13 / TST-MEAS-001, TST-OUT-004, TST-COORD-005 |

## 목표

후보마다 추정 지름과 위치 라벨을 붙이고 후보 목록을 **DICOM SR(TID 1500)** 로 PACS에 보낸다. **해부학 필터로 제외한 후보도 SR에 '제외됨'과 사유로 남기고**, 판독 화면에서는 기본 접힘 목록으로 펼쳐 볼 수 있게 한다 (v3.0 시나리오 ②·③).

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 없음 — 후보 컬럼은 W07-01에서 만들었다 (지름·위치 라벨 값을 채운다) |
| 백엔드 | Python `stages/measure.py`(PASSED·EXCLUDED 모두 측정), `detect/location.py`, `dicomout/sr.py`(통과 후보 그룹 + **제외 후보 그룹**), 후보 구 SEG(선택) |
| 캐싱 | 없음 |
| 통신 | 후보 SR C-STORE, 후보 API에 지름·라벨 |
| 프론트 | `viewer/CandidateMarkers`(통과: 실선 번호 / 제외: 펼쳤을 때만 회색 점선·'제외' 라벨), `viewer/CandidatePanel`(통과 목록 + 접힌 제외 목록, 사유 문장) |
| 시험 | TST-MEAS-001, TST-COORD-005, TST-OUT-004(SR 통과 그룹 수 = PASSED, 제외 그룹 수 = EXCLUDED, 사유 코드 일치), 마커 좌표 Vitest, 제외 목록 기본 접힘 Vitest |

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
    class MEAS,OUT hl
```

크기·위치를 붙이고 결과를 표준 형식(SR)으로 만든다. 제외 후보도 SR에 남겨 PACS만 보는 판독의도 필터가 무엇을 걸렀는지 알 수 있게 한다.

## 와이어프레임 (UI/UX)

```
/viewer/:jobId
┌ 축상 ───────────────────────┐ ┌ AI 후보 2개 ────────────────────────────┐
│        A                    │ │ ① L_MCA  추정 4.2mm  신뢰 높음  [이동]  │
│ R   ◯①          L          │ │ ② ACOM   추정 2.6mm  신뢰 낮음  [이동]  │
│          ◯②    ┆◌a┆ (펼침)  │ │ 지름은 연구용 추정값입니다              │
│        P                    │ │ ▸ 해부학 필터로 제외됨 (2)              │
└─────────────────────────────┘ │   a 두개강 밖 · 경계 밖 6.2mm   [이동] │
                                │   b 정맥 위 의심 · 동맥과 연결 없음 [이동]│
                                └────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
task test-py -- -k "measure or location or sr"
task dev    # 후보·제외 후보가 있는 검사 열기 → 제외 목록 펼치기
worker/.venv/Scripts/python -c "import pydicom,sys; d=pydicom.dcmread(sys.argv[1]); print(len(d.ContentSequence))" C:/nv-run/work/42/out/sr.dcm
```

## ERD

이번 작업은 DB 테이블을 만들거나 바꾸지 않는다. 전체 ERD는 [01-아키텍처 5장](../01-아키텍처.md).

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `worker/nvworker/stages/measure.py` | 국소 분리·지름 (통과·제외 모두) | 백엔드 |
| `worker/nvworker/detect/location.py · worker/nvworker/detect/labels.py` | 위치 라벨, TopCoW 라벨 표 | 백엔드 |
| `worker/nvworker/dicomout/sr.py` | 후보 SR (통과 그룹·제외 그룹) | 백엔드 |
| `worker/nvworker/dicomout/seg.py` | 후보 구 세그먼트(선택, 통과만) | 백엔드 |
| `worker/nvworker/stages/export.py` | SEG + 후보 SR, relink 경유 | 백엔드 |
| `worker/tests/{test_measure.py,test_location.py,test_candidate_sr.py}` | TST-MEAS-001, TST-COORD-005, TST-OUT-004 | 시험 |
| `internal/results/candidates.go` | 지름·라벨 제공 | 백엔드 |
| `web/src/features/viewer/{CandidateMarkers.tsx,CandidatePanel.tsx,ExcludedList.tsx,lpsToWorld.ts}` | 마커·패널·제외 목록·좌표 변환 | 프론트 |
| `web/src/features/viewer/lpsToWorld.test.ts · web/src/features/viewer/ExcludedList.test.tsx` | 좌표 변환, 제외 목록 기본 접힘 | 시험 |
| `docs/NeuroVessel/dicom-conformance.md` | 보내는 SOP Class·SR 구조·사설 코드 표 (AF_* 포함) | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 지름·위치 (v2.2와 같음, 상세설계 13.4)

- 최대 Feret 지름(보고값), 등가구 지름(참고). 표기 **"추정 지름(연구용)"**. 제외 후보도 측정한다 (판독의가 펼쳐 볼 때 같은 정보).
- 위치 라벨: 다중 클래스 분할에서 가장 가까운 혈관 클래스, 5mm 초과 `OTHER`, 좌우는 LPS x 부호로 재확인해 충돌하면 `OTHER` + `location_conflict`.

### 후보 SR (상세설계 14.2 + v3.0)

| 항목 | 통과 후보 | 제외 후보 (v3.0) |
|---|---|---|
| 측정 그룹 | 후보 1개당 1개, 추적 ID = `ordinal` | 후보 1개당 1개, 추적 ID = `X{ordinal}` |
| 소견 | `Aneurysm (suspected)` | `Aneurysm (suspected)` + 정성 평가 `NV-FILTER = EXCLUDED` |
| 사유 | — | `NV-FILTER-REASON` = `AF_EXTRACRANIAL`·`AF_VENOUS`·`AF_OFF_VESSEL` (여럿이면 여러 항목) |
| 영역·측정·신뢰 | `ImageRegion3D` POINT(LPS, 원본 FoR), 지름, 점수 | 같음 |
| 필터 판 | — | `filter_version` 텍스트 항목 |

- 사설 코드 체계 `99NV`에 `NV-FILTER`, `NV-FILTER-REASON`과 사유 코드 3개를 추가하고 `dicom-conformance.md` 표에 적는다.
- 결과 상태 항목은 W04-02와 같음 (PASSED 기준). 고지 문구에 "해부학 필터로 제외된 후보도 이 보고서에 포함되어 있습니다" 한 줄 추가 (`notices.py`·`notices.ts` 동시에).

### 화면

- 마커는 `/candidates?status=all` 응답의 LPS 좌표 (SR 파싱 안 함). `lpsToWorld.ts` 시험으로 고정.
- 제외 목록은 **기본 접힘**, 펼친 상태는 세션 안에서만 유지 (기본값으로 저장하지 않음 — 매번 의식적으로 펼치게).
- 제외 마커는 펼쳤을 때만, 회색 점선 + '제외' 글자 (색만으로 구분하지 않는다 — 공통 원칙 화면 규칙).
- 마커 끄기 토글 유지 (자동화 편향 대응), 기본값 켬.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w07/W07-02-measure-sr.md`
- `- 요구사항: REQ-DET-001, REQ-DET-002, REQ-OUT-001, REQ-OUT-002 / HAZ-03, HAZ-05, HAZ-13 / TST-MEAS-001, TST-OUT-004, TST-COORD-005` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/detect/candidates.py` (W07-01)
  - `worker/nvworker/anatomy/filter.py` (W07-01)
  - `worker/nvworker/stages/segment.py` (W06-02)
  - `worker/nvworker/dicomout/common_sr.py` (W04-02)
  - `worker/nvworker/dicomout/relink.py` (W05-02)
  - `web/src/features/viewer/ViewerPage.tsx` (W03-01)
  - `web/src/features/viewer/CandidateTable.tsx` (W07-01)
- 후속 작업(W08-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 검토 버튼·제외 후보 복원 (W08-02)
- 형태 분석·파열 위험 (범위 밖)
- Secondary Capture (V1)

## 수용 기준

- [ ] TST-MEAS-001 P3 지름 4·6·8mm 측정 오차 ≤ 0.5mm, 2mm 결과는 숫자만 기록
- [ ] TST-COORD-005 P4 후보 위치 라벨이 `L_`로 시작, 좌우 충돌 시 `OTHER`
- [ ] TST-OUT-004 SR 통과 그룹 수 = PASSED 수, 제외 그룹 수 = EXCLUDED 수, 제외 그룹마다 사유 코드 ≥ 1, 좌표·FoR 원본과 일치
- [ ] pacs에서 원본 Study 아래 SEG·SR 존재, SR 고지 문구에 제외 포함 안내
- [ ] 화면: 제외 목록 기본 접힘·펼치면 회색 점선 '제외' 마커, 클릭 이동
- [ ] `lpsToWorld.test.ts`·`ExcludedList.test.tsx` 통과

## 확인 명령

```powershell
task lint test test-py test-web check-headers
task test-stack
```

## 주의할 점

- SR 좌표는 3D 환자 좌표(SCOORD3D)다.
- 제외 후보를 SR에서 빼면 PACS만 보는 판독의는 필터가 무엇을 걸렀는지 모른다 — 빼지 않는다.
- OHIF·3D Slicer 표시 캡처는 참고용, 호환성 주장 금지.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(pipeline): 팬텀 지름·좌우 라벨 시험 추가
feat(pipeline): 지름 측정과 위치 라벨
    └ 본문 끝: Refs: REQ-DET-001, HAZ-03, TST-MEAS-001
test(dicomout): 통과·제외 그룹 후보 SR 시험 추가
feat(dicomout): 후보 SR TID 1500과 제외됨 기록
    └ 본문 끝: Refs: REQ-OUT-001, REQ-DET-002, HAZ-13, TST-OUT-004
feat(web): 후보 마커·패널·접힌 제외 목록
docs: DICOM 적합성 표 (AF 사설 코드)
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
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W07-02] 크기·위치·후보 SR 슬라이스 (지름 측정·위치 라벨·TID 1500·제외됨 기록·화면 마커)"의 PR 본문 초안을 보여줘.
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
