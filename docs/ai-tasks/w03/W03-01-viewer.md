<!--
파일: docs/ai-tasks/w03/W03-01-viewer.md
목적: [W03-01] 판독 화면 슬라이스 (DICOMweb 프록시·메타 캐시·3면 뷰어·혈관 마스크 겹쳐 보기) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w03/README.md — 3주차 개요
  - docs/ai-tasks/w02/W02-02-pacs-roundtrip.md — 선행 작업
  - docs/ai-tasks/w03/W03-02-routing-rules.md — 후속 작업
  - 요구사항: REQ-SEC-001, REQ-VIEW-001 / HAZ-05, HAZ-10 / TST-VIEW-001~002
-->

# [W03-01] 판독 화면 슬라이스 (DICOMweb 프록시·메타 캐시·3면 뷰어·혈관 마스크 겹쳐 보기)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w03-01-viewer` (최신 `master`에서 생성) |
| 주차 | 3주차 — 판독 화면·라우팅 |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W02-02](../w02/W02-02-pacs-roundtrip.md) `feat/w02-02-pacs-roundtrip` |
| 요구사항 / 위험 / 시험 | REQ-SEC-001, REQ-VIEW-001 / HAZ-05, HAZ-10 / TST-VIEW-001~002 |

## 목표

판독의가 판독 목록에서 검사를 열면 원본 영상과 AI 혈관 마스크를 3면으로 겹쳐 보고, 방향 표시(R/L·A/P·S/I)가 항상 보이게 한다. 영상은 PACS의 DICOMweb을 서버 프록시로 읽고, 불변 메타데이터는 캐시한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 없음 — 영상은 PACS에 있고, 작업↔시리즈 연결은 W02-02 테이블로 충분 |
| 백엔드 | `pacs/proxy.go`(DICOMweb QIDO·WADO-RS 읽기 전용 프록시, READER·AUDITOR만, GET만), `GET /api/v1/jobs/{id}`(뷰어가 열 Study·SEG 시리즈 UID) |
| 캐싱 | `dicomweb:qido:{hash}` 30초, `dicomweb:meta:{series_uid}` 만료 없음, `study.received`·`job.changed(RESULT_SENT)`로 무효화 / 브라우저 `['dicomweb',…]` 무한 |
| 통신 | DICOMweb(QIDO-RS `studies/{uid}/series`, WADO-RS `metadata`·`frames`) |
| 프론트 | Cornerstone3D 설치(`@cornerstonejs/core`·`tools`·`dicom-image-loader`·`adapters`), `features/viewer/{ViewerPage,useVolume,SegOverlay,OrientationMarkers}` |
| 시험 | 프록시 메서드·권한·경로 제한, 캐시 적중, TST-VIEW-001(P4 마스크 왼쪽 표시 — 캡처 + 좌표 유틸 단위 시험), TST-VIEW-002(방향 표시 항상 렌더) |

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
    class READ hl
```

판독의가 실제로 보는 화면. 좌우가 뒤바뀌면 치명적이므로(HAZ-05) 방향 표시를 고정하고 P4 팬텀으로 확인한다.

## 와이어프레임 (UI/UX)

```
/viewer/:jobId
┌ ⚠ 고지 띠 ───────────────────────────────────────────────────────────────┐
├ 검사 #11 · MR TOF · 결과: (W04-02에서 상태 배지) ─── [마스크 ☑] [MIP ☐] ──┤
│ ┌─ 축상 ───────┐ ┌─ 관상 ───────┐ ┌─ 시상 ───────┐ │ 후보 패널         │
│ │      A       │ │      S       │ │      S       │ │ (W07-02)          │
│ │ R         L  │ │ R         L  │ │ A         P  │ │                   │
│ │      P       │ │      I       │ │      I       │ │                   │
│ └──────────────┘ └──────────────┘ └──────────────┘ │                   │
│ 슬라이스 64/128 · 창 너비/수준 · 0.5mm                                    │
└──────────────────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
cd web; npm install @cornerstonejs/core @cornerstonejs/tools @cornerstonejs/dicom-image-loader @cornerstonejs/adapters; cd ..
task dev
curl.exe -s -b "$env:TEMP\r.txt" "localhost:8090/dicomweb/studies?limit=5" | jq length
curl.exe -s -b "$env:TEMP\r.txt" -X DELETE localhost:8090/dicomweb/studies/x   # 405
start http://localhost:5174/viewer/11
```

## ERD

이번 작업은 DB 테이블을 만들거나 바꾸지 않는다. 전체 ERD는 [01-아키텍처 5장](../01-아키텍처.md).

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `internal/pacs/{proxy.go,proxy_test.go}` | DICOMweb 읽기 전용 프록시·캐시 | 통신·캐싱 |
| `internal/results/job_detail.go` | `GET /api/v1/jobs/{id}` (원본·SEG UID, 상태) | 백엔드 |
| `internal/app/router.go` | `/dicomweb/*` 등록, 권한 표 행 추가 | 백엔드 |
| `web/package.json` | Cornerstone3D 의존성 | 프론트 |
| `web/src/features/viewer/{ViewerPage.tsx,useVolume.ts,SegOverlay.tsx,OrientationMarkers.tsx,cornerstoneInit.ts}` | 뷰어 | 프론트 |
| `web/src/features/viewer/coords.ts (+ .test.ts)` | LPS ↔ 화면 방향 라벨 계산 | 프론트 |
| `web/src/features/worklist/WorklistPage.tsx` | 행 클릭 → 뷰어 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 프록시 규칙

- 경로: `/dicomweb/*` → `{pacs}/dicom-web/*`. 허용 메서드 GET만, 나머지 405.
- 권한: READER·AUDITOR (권한 표 갱신). RESEARCHER는 W08 이후 필요하면 추가 (지금은 아님).
- 요청 헤더 중 `Accept`·`Range`만 전달, 응답의 Orthanc 내부 헤더 제거. pacs 계정은 서버만 안다.
- 캐시: QIDO 응답(JSON)만 `dicomweb:qido:{sha256(path+query)}` 30초. `…/series/{uid}/metadata` 는 `dicomweb:meta:{uid}` 만료 없음 (인스턴스 불변). 프레임(픽셀)은 캐시하지 않는다(메모리).
- **캐시 값은 READER 권한 확인 뒤에만 읽는다** (01-아키텍처 3장).

### 뷰어

- Cornerstone3D 볼륨 뷰포트 3개(축상·관상·시상) + MIP 토글. 원본 시리즈를 `wadors:` 이미지 ID로 로드.
- SEG는 `@cornerstonejs/adapters`로 라벨맵 변환 → 세그멘테이션 표현(반투명 30%). 토글 상태는 URL 쿼리에 유지.
- 방향 표시: 뷰포트 카메라 방향에서 계산 (`coords.ts`). 하드코딩 금지. 모든 뷰포트 네 변에 상시.
- 창 너비/수준 기본값: MR은 볼륨 0.5~99.5 백분위.
- 판독 목록 → `/viewer/:jobId`. 결과가 없으면 원본만.

### TST-VIEW-001 (좌우)

- 단위: `coords.ts`가 LPS 방향 벡터 → 라벨(R/L/A/P/S/I) 변환을 표대로 하는지.
- 수동: P4 팬텀 결과를 열어 구가 화면의 `L` 표시 쪽에 있는 캡처를 PR에 첨부.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w03/W03-01-viewer.md`
- `- 요구사항: REQ-SEC-001, REQ-VIEW-001 / HAZ-05, HAZ-10 / TST-VIEW-001~002` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `internal/pacs/client.go` (W01-02)
  - `internal/platform/cache/cache.go` (W01-02)
  - `internal/platform/auth/roles.go` (W01-03)
  - `web/src/features/worklist/WorklistPage.tsx` (W02-02)
  - `worker/nvworker/dicomout/seg.py` (W02-02)
- 후속 작업(W03-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 후보 마커·패널 (W07-02)
- 검토 버튼 (W08-02)
- 3D 메시 (W10-01)
- 측정·주석 도구 저장

## 수용 기준

- [ ] 프록시: GET 외 405, 미로그인 401, OPERATOR 403, `/dicomweb/../` 같은 경로 탈출 400
- [ ] QIDO 같은 요청 2회 → pacs 호출 1회 (캐시), `job.changed(RESULT_SENT)` 후 다시 호출
- [ ] TST-VIEW-001 P4 결과에서 마스크의 구가 `L` 쪽에 보임 (캡처) + `coords.test.ts`
- [ ] TST-VIEW-002 방향 표시가 모든 뷰포트에 렌더 (Vitest)
- [ ] 고지 띠가 뷰어에서도 보임

## 확인 명령

```powershell
task lint test test-web check-headers
task test-stack
task dev   # P3·P4 팬텀으로 뷰어 확인, 캡처 첨부
```

## 주의할 점

- Cornerstone3D는 web worker·WASM 코덱을 쓴다. Vite 설정에서 `optimizeDeps`·worker 형식을 문서대로 맞춘다.
- MR TOF는 압축 전송 구문일 수 있다. 팬텀은 비압축이므로 공개 데이터 변환본으로도 한 번 연다.
- Cornerstone3D·adapters 판은 같은 메이저로 맞춘다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(pacs): DICOMweb 프록시 권한·메서드·캐시 시험 추가
feat(pacs): DICOMweb 읽기 전용 프록시와 메타 캐시
feat(results): 작업 상세 API
test(web): 방향 라벨 계산 시험 추가
feat(web): Cornerstone3D 3면 뷰어와 SEG 겹쳐 보기
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w03/W03-01-viewer.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w03-01-viewer
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W03-01] 판독 화면 슬라이스 (DICOMweb 프록시·메타 캐시·3면 뷰어·혈관 마스크 겹쳐 보기)"의 PR 본문 초안을 보여줘.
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
