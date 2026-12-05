<!--
파일: docs/ai-tasks/w10/W10-02-regulatory-trace.md
목적: [W10-02] 규제 문서 세트·추적표 슬라이스 (요구사항–위험–시험–결과 연결·SBOM·정보 화면) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w10/README.md — 10주차 개요
  - docs/ai-tasks/w10/W10-01-3d-view.md — 선행 작업
  - docs/ai-tasks/w10/W10-03-release-v0.1.0.md — 후속 작업
  - 요구사항: 전체 / 전체 / 전체
-->

# [W10-02] 규제 문서 세트·추적표 슬라이스 (요구사항–위험–시험–결과 연결·SBOM·정보 화면)

| 항목 | 내용 |
|---|---|
| 브랜치 | `chore/w10-02-regulatory-trace` (최신 `master`에서 생성) |
| 주차 | 10주차 — 3D 보기·규제 문서·릴리스 |
| 계획 시간 | 5h |
| 선행 작업 (master 병합 필요) | [W10-01](../w10/W10-01-3d-view.md) `feat/w10-01-3d-view` |
| 요구사항 / 위험 / 시험 | 전체 / 전체 / 전체 |

## 목표

헤더 주석의 `요구사항:` 줄과 CI 시험 결과를 모아 **요구사항–위험–구현–시험–결과 추적표**를 자동으로 만들고, 시험이 없는 요구사항이나 완화가 없는 위험이 있으면 CI를 실패시킨다. 규제 문서 세트를 채우고, 화면에 사용 목적·한계를 보여 주는 정보 페이지를 둔다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 없음 — 문서·도구 작업 |
| 백엔드 | `scripts/trace_check.py`(헤더 수집 + `docs/regulatory/trace/{requirements,hazards,tests}.csv` + JUnit XML → `trace-matrix.md`), `scripts/sbom.py`(`go list -m all`·`pip freeze`·`npm ls --json` → `sbom.md`), Go `GET /api/v1/about` |
| 캐싱 | 없음 |
| 통신 | 없음 (정보 API 하나) |
| 프론트 | `features/about/AboutPage`(사용 목적·제외 대상·한계·SW·모델 판·데이터 출처·연구용 고지) |
| 시험 | `trace_check` 픽스처 시험(시험 없는 REQ → 실패, 완화 없는 HAZ → 실패), SBOM 생성, CI `headers` job에 `trace` 추가 |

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
```

흐름 전체를 문서로 묶는다. 구현이 요구사항과 위험 통제에 어떻게 연결되는지 한 표로 보인다.

## 와이어프레임 (UI/UX)

```
/about
┌ NeuroVessel 정보 ──────────────────────────────────────────────┐
│ 사용 목적: 성인 뇌 TOF-MRA 영상에서 뇌동맥류 의심 부위를 표시해   │
│ 영상의학과 전문의의 판독을 보조 (연구용, 진단 아님)               │
│ 제외: 소아, 코일·클립 영상, CTA(현재), 기준 미달 영상            │
│ 한계: 3mm 미만 동맥류 민감도 낮음 (성능 보고서 링크)             │
│ SW 0.1.0 (abc1234) · seg 1.0.0 · det 1.0.0                     │
│ 데이터 출처: TopCoW (…), Lausanne TOF-MRA ds003949 (CC0)        │
└────────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
task trace          # trace-matrix.md 생성 + 빈칸 검사
python scripts/sbom.py --out docs/regulatory/sbom.md
```

## ERD

이번 작업은 DB 테이블을 만들거나 바꾸지 않는다. 전체 ERD는 [01-아키텍처 5장](../01-아키텍처.md).

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `scripts/trace_check.py · scripts/test_trace_check.py` | 추적표 생성·검사, 시험 | 백엔드·시험 |
| `scripts/sbom.py` | 의존성 목록 | 백엔드 |
| `docs/regulatory/trace/{requirements.csv,hazards.csv,tests.csv}` | 기획서 5.2·19·21장 표 | DX |
| `docs/regulatory/trace-matrix.md` | 자동 생성 (커밋) | DX |
| `docs/regulatory/{intended-use.md,classification-memo.md,risk-analysis.md,sw-lifecycle.md,cybersecurity.md,usability.md,ai-basic-act-review.md,data-governance.md,sbom.md}` | 규제 문서 세트 | DX |
| `internal/app/about_handlers.go` | 정보 API | 백엔드 |
| `web/src/features/about/AboutPage.tsx` | 정보 화면 | 프론트 |
| `Taskfile.yml · .github/workflows/ci.yml` | `trace` 태스크, CI headers job에 추가 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 추적표 생성

1. `requirements.csv`(REQ id, 문장, 근거), `hazards.csv`(HAZ id, 위해, S, P, 완화 REQ, 완화 후 P), `tests.csv`(TST id, 방법, 기준) — 기획서 표에서 옮긴다.
2. 모든 파일 헤더의 `- 요구사항: REQ… / HAZ… / TST…` 줄 → 구현 파일 목록.
3. CI JUnit XML(Go `go-junit-report`, pytest `--junitxml`) → 시험 결과 (시험 이름의 TST 번호로 매칭).
4. 출력 `trace-matrix.md`: REQ | HAZ | 구현 파일 | TST | 최근 결과.
5. 실패 조건: TST 없는 REQ, 완화 REQ 없는 HAZ, 어떤 시험 이름에도 없는 TST, CSV에 없는 번호를 쓴 헤더.

### 규제 문서 (기획서 5·11·19장, 적합성 주장 없음)

| 문서 | 핵심 |
|---|---|
| intended-use | 기획서 1장 문구 |
| classification-memo | 디지털의료제품법·분류 고시 기준으로 '제품이라면' 검토 |
| risk-analysis | HAZ 표 + 완화 + 시험 링크 (ISO 14971 구조 참고) |
| sw-lifecycle | 요구사항→설계→시험→추적표 흐름, 이 저장소의 지시문서 체계 (IEC 62304 구조 참고) |
| cybersecurity | 위협 모델(DICOM 통신·접근 통제·식별 정보), SBOM |
| usability | 사용 과제 5개, 오사용 시나리오와 설계 대응 (기획서 16.2) |
| performance-eval-plan/report | W08-01 |
| change-control-plan | W09-01 |
| ai-basic-act-review | 고영향 AI 해당 여부 검토 항목(설명·사람의 감독·기록)과 이 시스템의 대응 |
| data-governance | 공개 데이터만 사용, 실제 병원 데이터 사용 시 IRB·가명처리 필요 명시 |

- 각 문서 첫 줄: "연구·학습용 문서이며 인허가 제출 문서가 아니다." 가이드라인 판·날짜는 `docs/regulatory/refs.md`에 기록 (착수 시·이 작업 시 두 번 최신 판 확인).

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w10/W10-02-regulatory-trace.md`
- `- 요구사항: 전체 / 전체 / 전체` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `scripts/check_headers.py` (W01-01)
  - `docs/regulatory/performance-eval-plan.md` (W08-01)
  - `docs/regulatory/change-control-plan.md` (W09-01)
  - `docs/NeuroVessel/dicom-conformance.md` (W07-02)
  - `web/src/components/AssistBanner.tsx` (W01-03)
- 후속 작업(W10-03)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 인허가 제출 형식 맞추기 (범위 밖)
- 외부 감사 (범위 밖)

## 수용 기준

- [ ] `task trace` → `trace-matrix.md` 생성, 빈칸 0 (미룬 요구사항은 `DEFERRED` 표시)
- [ ] 픽스처: TST 없는 REQ·완화 없는 HAZ → 검사 실패
- [ ] CI headers job에서 `trace` 실행
- [ ] 규제 문서 세트 전 파일 존재, 각 첫 줄 고지
- [ ] 화면: 정보 페이지가 모든 역할에 보이고 버전이 상태 API와 같음

## 확인 명령

```powershell
task lint test test-web check-headers trace
```

## 주의할 점

- 추적표는 생성물이지만 커밋한다 (PR 리뷰에서 변화를 보기 위해).
- 법·가이드라인 날짜는 문서 작성 당일 다시 확인한다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(ci): 추적표 빈칸 검사 시험 추가
feat(ci): 추적표 생성·검사와 SBOM
docs(regulatory): 규제 문서 세트
feat(web): 정보 화면
ci: headers job에 추적표 검사 추가
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w10/W10-02-regulatory-trace.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c chore/w10-02-regulatory-trace
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W10-02] 규제 문서 세트·추적표 슬라이스 (요구사항–위험–시험–결과 연결·SBOM·정보 화면)"의 PR 본문 초안을 보여줘.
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
