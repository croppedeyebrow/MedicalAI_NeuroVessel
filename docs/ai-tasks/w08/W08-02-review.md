<!--
파일: docs/ai-tasks/w08/W08-02-review.md
목적: [W08-02] 판독 검토 슬라이스 (확정·수정·기각·놓친 병변 추가·개정·서명) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w08/README.md — 8주차 개요
  - docs/ai-tasks/w08/W08-01-eval-report.md — 선행 작업
  - docs/ai-tasks/w09/W09-01-model-gate.md — 후속 작업
  - 요구사항: REQ-REV-001, REQ-AUD-001 / HAZ-10 / TST-REV-001~002
-->

# [W08-02] 판독 검토 슬라이스 (확정·수정·기각·놓친 병변 추가·개정·서명)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w08-02-review` (최신 `master`에서 생성) |
| 주차 | 8주차 — 성능 평가·판독 검토 |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W08-01](../w08/W08-01-eval-report.md) `feat/w08-01-eval-report` |
| 요구사항 / 위험 / 시험 | REQ-REV-001, REQ-AUD-001 / HAZ-10 / TST-REV-001~002 |

## 목표

판독의가 후보마다 확정·수정·기각하고, AI가 놓친 병변을 직접 추가하며, 저장할 때마다 개정이 지워지지 않고 쌓인다. 두 판독의가 동시에 고치면 한쪽은 409로 최신 개정을 다시 본다. 이 기록이 사람의 감독과 성능 모니터링의 근거가 된다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0012_review`: `review`, `review_revision`(추가 전용), 판독 화면 열람 시간 `open_ms` |
| 백엔드 | `internal/review/{service,handlers}.go`: `POST /api/v1/jobs/{id}/review/revisions`(멱등·`expected_rev`), `POST …/sign`, `GET …/review`, 검증(후보 소속·추가 병변 좌표가 `volume` 범위 안), 감사 |
| 캐싱 | 없음 — 검토 저장은 판정 / 브라우저 `['review', jobId]`, `['candidates', jobId]` |
| 통신 | 이벤트 `review.changed {job_id, rev_no, status}` |
| 프론트 | `viewer/ReviewControls`(버튼·기각 사유·지름 수정·마커 끌기), `viewer/AddLesionTool`, `viewer/RevisionHistory`, 서명 버튼, 409 안내, 열람 시간 측정 |
| 시험 | TST-REV-001(확정·수정·기각·추가 → 개정 2개, 이력 보존), TST-REV-002(두 판독의 동시 저장 → 한쪽 409), 서명 후 수정 → `REVIEW_ALREADY_SIGNED`, 불변식 6, 화면 Vitest |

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
    class REV hl
```

사람이 최종 판단을 내리는 자리. 자동화 편향(HAZ-10)을 줄이려면 AI 결과를 '고칠 수 있다'는 것이 화면에서 분명해야 한다.

## 와이어프레임 (UI/UX)

```
후보 패널
┌ AI 후보 2개 ─────────────────────────────── 검토: 진행 중 (개정 1) ┐
│ ① L_MCA 추정 4.2mm 높음 [✔ 확정] [✎ 수정] [✕ 기각▾]               │
│ ② ACOM  추정 2.6mm 낮음 [✔ 확정] [✎ 수정] [✕ 기각▾ 혈관 고리]      │
│ ＋ 놓친 병변 추가 (영상 클릭 → 지름 입력)                          │
│   ➊ 판독의 추가: R_PCOM 2.5mm  "PCom 놓침"                        │
│ [저장]                                      [검토 완료 서명]       │
├ 이력 ─────────────────────────────────────────────────────────────┤
│ 개정 2 · reader1 · 14:21 · 확정1 기각1 추가1                       │
│ 개정 1 · reader1 · 14:18 · 확정1                                   │
└───────────────────────────────────────────────────────────────────┘
409 → "다른 사용자가 먼저 저장했습니다. 최신 개정을 불러왔습니다." 
```

## 개발자 흐름 (DX)

```powershell
$KEY = [guid]::NewGuid()
curl.exe -s -b "$env:TEMP\r.txt" -X POST localhost:8090/api/v1/jobs/42/review/revisions -H "Idempotency-Key: $KEY" -d '@rev.json' | jq
curl.exe -s -b "$env:TEMP\r.txt" localhost:8090/api/v1/jobs/42/review | jq '.revisions | length'
task psql -- -c "update review_revision set decisions='[]' where id=1"     # 오류 (추가 전용)
```

## ERD

```mermaid
erDiagram
    job ||--o{ candidate : "후보"
    job ||--o| review : "검토"
    review ||--|{ review_revision : "개정"
    app_user ||--o{ review_revision : "작성"
    review {
        bigint id PK
        bigint job_id FK UK
        text status "UNREVIEWED|IN_PROGRESS|SIGNED"
        int current_rev
        bigint signed_by FK
        timestamptz signed_at
        int open_ms
    }
    review_revision {
        bigint id PK
        bigint review_id FK
        int rev_no
        bigint author_id FK
        jsonb decisions
        jsonb added_lesions
        timestamptz created_at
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
    app_user {
        bigint id PK
        text login UK
        text display_name
        text role "READER|RESEARCHER|OPERATOR|AUDITOR"
        text pw_hash
        boolean active
    }
```

이번 작업에서 **새로 만드는 테이블**: `review`, `review_revision` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0012_review.up.sql / .down.sql` | 검토·개정, 추가 전용 트리거 | DB |
| `db/queries/review.sql` | 검토 잠금·개정 INSERT·서명 | DB |
| `internal/review/{service.go,validate.go,handlers.go}` | 검토 서비스·검증·API | 백엔드 |
| `internal/review/service_test.go · test/concurrency/review_test.go` | TST-REV-001~002 | 시험 |
| `web/src/features/viewer/{ReviewControls.tsx,AddLesionTool.tsx,RevisionHistory.tsx,useOpenTime.ts}` | 검토 화면 | 프론트 |
| `web/src/lib/eventInvalidation.ts` | `review.changed` → `['review', id]`, `['candidates', id]`, `['worklist']` | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 개정 저장 (기획서 12.2)

```json
POST /api/v1/jobs/42/review/revisions   (READER, Idempotency-Key)
{"expected_rev": 1,
 "decisions": [{"candidate_id":101,"action":"CONFIRM"},
               {"candidate_id":102,"action":"MODIFY","new_center_lps":[-12.4,30.1,18.0],"new_diameter_mm":4.1},
               {"candidate_id":103,"action":"REJECT","reason":"VESSEL_LOOP"}],
 "added_lesions": [{"center_lps":[14.0,28.2,20.5],"diameter_mm":2.5,"note":"R-PCom 놓침"}],
 "open_ms": 84000}
```

- 서비스 트랜잭션: `review` 행 잠금(없으면 생성) → `current_rev ≠ expected_rev`면 409 `VERSION_CONFLICT`(`detail.current_version`) → 검증(위반 전부 422 사유 배열) → `review_revision` INSERT(`rev_no = current_rev + 1`) → `review.current_rev` 갱신 → 감사 `review.revise` → `review.changed` → `idempotency.Complete`.
- 검증: 후보가 이 작업 소속(`CANDIDATE_NOT_IN_JOB`), 추가·수정 좌표가 `volume` LPS 범위 안(`LESION_OUT_OF_VOLUME`), 기각 사유는 00-공통규칙 3-9 목록, `note` 200자.
- **`note`는 판독의 자유 입력이라 식별 정보가 들어갈 수 있다** → 로그·이벤트·감사 `after`에서 `note`는 길이만 기록.
- 서명: `SIGNED` 이후 개정 저장 → `REVIEW_ALREADY_SIGNED`.
- 열람 시간 `open_ms`: 화면이 검사 열람 동안 누적해 개정과 함께 보냄 (미검토·짧은 검토 지표, W09-02).

### 화면

- 수정: 마커 끌기(축상 평면) 또는 숫자 입력. 지름은 0.5~30mm.
- 추가: 도구 켜고 영상 클릭 → LPS 좌표(`lpsToWorld` 역변환) → 지름 입력.
- 마커 색: AI 후보(주황) / 확정(파랑) / 기각(회색 점선) / 판독의 추가(보라). 초록 금지.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w08/W08-02-review.md`
- `- 요구사항: REQ-REV-001, REQ-AUD-001 / HAZ-10 / TST-REV-001~002` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `internal/results/candidates.go` (W07-01)
  - `web/src/features/viewer/CandidatePanel.tsx` (W07-02)
  - `web/src/features/viewer/CandidateMarkers.tsx` (W07-02)
  - `web/src/features/viewer/lpsToWorld.ts` (W07-02)
  - `internal/platform/idempotency/middleware.go` (W03-02)
  - `db/migrations/0009_volume.up.sql` (W06-02)
- 후속 작업(W09-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 판독문 작성 (범위 밖 — 기획서 4.1)
- 검토 결과를 PACS SR로 다시 보내기 (V1)
- 판독의 간 합의 절차 (범위 밖)

## 수용 기준

- [ ] TST-REV-001 확정·수정·기각·추가 → 개정 2개, 이전 개정 그대로
- [ ] TST-REV-002 두 세션 동시 저장 → 하나 201, 하나 409 + 최신 개정 번호
- [ ] 서명 후 저장 → 422 `REVIEW_ALREADY_SIGNED`
- [ ] `review_revision` UPDATE·DELETE → DB 오류, 불변식 6
- [ ] 감사·로그·이벤트에 `note` 원문 없음
- [ ] 화면: 다른 브라우저에서 저장하면 이력이 실시간 갱신, 409 안내 표시

## 확인 명령

```powershell
task gen lint test test-web check-headers
task test-concurrency ROUNDS=200
```

## 주의할 점

- 마커 끌기와 뷰 이동(팬) 도구가 충돌하기 쉽다. 검토 모드에서만 끌기를 켠다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(review): 개정·동시 저장·서명 시험 추가
feat(db): 0012 review·review_revision 추가 전용
feat(review): 검토 개정·서명 서비스와 API
    └ 본문 끝: Refs: REQ-REV-001, HAZ-10, TST-REV-001~002
feat(web): 확정·수정·기각·추가 도구와 개정 이력
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w08/W08-02-review.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w08-02-review
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W08-02] 판독 검토 슬라이스 (확정·수정·기각·놓친 병변 추가·개정·서명)"의 PR 본문 초안을 보여줘.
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
