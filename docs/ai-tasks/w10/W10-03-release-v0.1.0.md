<!--
파일: docs/ai-tasks/w10/W10-03-release-v0.1.0.md
목적: [W10-03] 릴리스 점검·데모·v0.1.0 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w10/README.md — 10주차 개요
  - docs/ai-tasks/w10/W10-02-regulatory-trace.md — 선행 작업
  - 요구사항: 전체 / 전체 / 전체
-->

# [W10-03] 릴리스 점검·데모·v0.1.0

| 항목 | 내용 |
|---|---|
| 브랜치 | `chore/w10-03-release-v0.1.0` (최신 `master`에서 생성) |
| 주차 | 10주차 — 3D 보기·규제·사이버보안·릴리스 ✚ |
| 계획 시간 | 3h |
| 선행 작업 (master 병합 필요) | [W10-02](../w10/W10-02-regulatory-trace.md) `chore/w10-02-regulatory-trace` |
| 요구사항 / 위험 / 시험 | 전체 / 전체 / 전체 |

## 목표

모든 시험·검증·평가를 한 번에 돌려 결과를 기록하고, 5분 데모 대본을 완주한 뒤 `v0.1.0`을 태그한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 마이그레이션 전체 up→down→up, 불변식 1~6 확인 |
| 백엔드 | `task build` 단일 바이너리, worker 실행 묶음, `seed demo`(팬텀 + 로컬 공개 데이터 경로) |
| 캐싱 | 상태 API 캐시 통계 기록 |
| 통신 | PACS 왕복·SSE·NOTIFY 재연결 결과 기록 |
| 프론트 | `task test-web`, `DemoBanner`, 전 화면 점검 캡처 |
| 시험 | lint·test·test-py·test-web·test-stack·concurrency(1000)·chaos·headers·trace·권한 전수·성능 평가 재실행 |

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
    class SCAN,PACS,ROUTE,DEID,SEG,DET,MEAS,OUT,SEND,READ,REV,MON,GATE hl
```

흐름 전체를 데모로 한 번에 보여 준다.

## 와이어프레임 (UI/UX)

```
(화면 변경 없음 — 데모 모드일 때 상단에 '데모 데이터' 배너)
```

## 개발자 흐름 (DX)

```powershell
task lint test test-py test-web check-headers trace
task test-stack; task test-concurrency ROUNDS=1000; task test-chaos
task build
git tag -a v0.1.0 -m "NeuroVessel MVP (연구용)"     # master 병합 후 사람이 실행
```

## ERD

이번 작업은 DB 테이블을 만들거나 바꾸지 않는다. 전체 ERD는 [01-아키텍처 5장](../01-아키텍처.md).

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `docs/release-check-v0.1.0.md` | 점검 결과 (측정 환경 포함) | DX |
| `docs/demo-script.md` | 5분 데모 대본 | DX |
| `CHANGELOG.md` | 변경 기록 | DX |
| `README.md` | 완성: 데모 GIF, 구조도, 실행법, 연구용 고지, 데이터 출처, 성능 요약 링크 | DX |
| `cmd/neurovessel/seed.go · internal/seed/demo.go` | `seed demo` | 백엔드 |
| `web/src/components/DemoBanner.tsx` | 데모 배너 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 점검 항목

| 항목 | 명령 | 기준 |
|---|---|---|
| 린트·시험 | `task lint test test-py test-web` | 녹색 |
| 헤더·추적표 | `task check-headers trace` | 0건 / 빈칸 0 |
| PACS 왕복 | `task test-stack` | 통과 |
| 동시성 | `task test-concurrency ROUNDS=1000` | 중복 0, 시간 기록 |
| 강제 종료 | `task test-chaos` | 전 지점 |
| 식별 정보 | TST-DEID-002 재실행 | 0건 |
| 결과 연결 | TST-DEID-004~005 | 0건 |
| 좌표 | TST-COORD-001~005, TST-VIEW-001·003 | 통과 |
| 성능 | `nvml.eval_det` 재실행 | 보고서 숫자와 같음 |
| 해부학 필터 | TST-AF-001~006 + 필터 전·후 보고서 | 통과, 걸러진 진짜 병변 건수 기록 |
| 게이트·롤백 (공통 모듈) | TST-MDL-001~005 | 통과 |
| 사이버보안 | TST-SEC-003~007, `audit verify` | 통과, SBOM·취약점 결과 저장 |
| 데모 | 대본 완주 | 5분 이내 |

측정 환경(CPU·RAM·Windows·Docker Desktop·PG·Orthanc 태그·Go·Python·Node 판)과 미룬 요구사항·V1 계획(CTA, C++ 가속, 단계별 이어하기, Secondary Capture, 정맥 분할 모델, 외부 검증)을 문서 끝에.

### 데모 대본 (5분)

1. 상태 표시줄 — PACS·AI 노드·worker 정상 (20초)
2. 공개 데이터 검사 업로드 → 판독 목록 실시간 → 단계 진행 (60초)
3. 뷰어: 혈관 마스크·후보 마커·패널, **해부학 필터로 제외됨 목록 펼치기**, 3D 보기 (60초)
4. 검토: 확정·기각·놓친 병변 추가·서명 (45초)
5. CT 업로드 → 대상 아님 / 손상 시리즈 → 분석 실패 SR (30초)
6. 평가 화면: **필터 전·후** 크기 구간별 성능, 걸러진 진짜 병변, 한계 (30초)
7. 공통 MLOps 모듈 게이트 불합격 → 활성화 거부 → 롤백, 서명 안 된 모델 로드 거부 (35초)

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w10/W10-03-release-v0.1.0.md`
- `- 요구사항: 전체 / 전체 / 전체` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `Taskfile.yml` (W01-01)
  - `scripts/trace_check.py` (W10-02)
  - `docs/regulatory/trace-matrix.md` (W10-02)
  - `web/src/features/about/AboutPage.tsx` (W10-02)
- 후속 작업(없음)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 새 기능

## 수용 기준

- [ ] 점검 문서 모든 항목에 결과
- [ ] 미통과 항목은 원인·계획 기록
- [ ] 데모 녹화 (README에 GIF·링크)
- [ ] README에 연구용 고지·데이터 출처·인용

## 확인 명령

```powershell
task lint test test-py test-web check-headers trace
task test-stack; task test-concurrency ROUNDS=1000; task test-chaos
```

## 주의할 점

- 데모 녹화에 실제 환자 정보가 보일 일은 없지만(공개·비식별 데이터), 화면에 개인 경로·계정 비밀번호가 보이지 않게 한다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
chore(tools): 데모 시드와 데모 배너
docs: README 완성·데모 대본·CHANGELOG
docs: v0.1.0 릴리스 점검 결과
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w10/W10-03-release-v0.1.0.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c chore/w10-03-release-v0.1.0
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W10-03] 릴리스 점검·데모·v0.1.0"의 PR 본문 초안을 보여줘.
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
