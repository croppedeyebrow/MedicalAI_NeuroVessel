<!--
파일: docs/ai-tasks/w08/W08-02-review.md
목적: [W08-02] 판독 검토 슬라이스 (확정·수정·기각·놓친 병변 추가·제외 후보 복원·개정·서명) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w08/README.md — 8주차 개요
  - docs/ai-tasks/w08/W08-01-eval-report.md — 선행 작업
  - docs/ai-tasks/w09/W09-01-model-gate.md — 후속 작업
  - 요구사항: REQ-REV-001, REQ-AUD-001, REQ-DET-002 / HAZ-10, HAZ-13 / TST-REV-001~003
-->

# [W08-02] 판독 검토 슬라이스 (확정·수정·기각·놓친 병변 추가·제외 후보 복원·개정·서명)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w08-02-review` (최신 `master`에서 생성) |
| 주차 | 8주차 — 성능 평가(필터 전·후)·판독 검토 ✚ |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W08-01](../w08/W08-01-eval-report.md) `feat/w08-01-eval-report` |
| 요구사항 / 위험 / 시험 | REQ-REV-001, REQ-AUD-001, REQ-DET-002 / HAZ-10, HAZ-13 / TST-REV-001~003 |

## 목표

판독의가 후보마다 확정·수정·기각하고, 놓친 병변을 추가하며, **해부학 필터로 제외된 후보를 펼쳐 보고 진짜라고 판단하면 '후보로 복원'** 한다. 복원은 필터 놓침 기록이 되어 W09-02 모니터링(필터 복원률)으로 이어진다. 저장할 때마다 개정이 지워지지 않고 쌓인다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0012_review`: `review`, `review_revision`(추가 전용, 결정에 `RESTORE` 포함), `open_ms` |
| 백엔드 | `internal/review/{service,validate,handlers}.go`: 개정 저장(멱등·`expected_rev`), 서명, 조회, 검증(후보 소속·`RESTORE`는 EXCLUDED에만·좌표 범위), 감사 |
| 캐싱 | 없음 — 검토 저장은 판정 |
| 통신 | 이벤트 `review.changed {job_id, rev_no, status}` |
| 프론트 | `viewer/ReviewControls`, `viewer/AddLesionTool`, `viewer/RevisionHistory`, 제외 목록의 [후보로 복원](복원 뒤 확정·수정·기각 가능), 서명, 409 안내 |
| 시험 | TST-REV-001, TST-REV-002(동시 저장 409), TST-REV-003(RESTORE: EXCLUDED에만 허용, PASSED에 시도 → `CANDIDATE_NOT_EXCLUDED`, 복원 뒤 확정 가능), 서명 후 수정 422, 불변식 6 |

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
    class REV hl
```

사람이 최종 판단하는 자리. 필터가 걸러 낸 후보도 판독의가 되살릴 수 있어야 '필터가 진짜 병변을 제외하는 위험'(HAZ-13)이 사람의 감독 아래 놓인다.

## 와이어프레임 (UI/UX)

```
후보 패널
┌ AI 후보 2개 ─────────────────────────────── 검토: 진행 중 (개정 1) ┐
│ ① L_MCA 추정 4.2mm 높음 [✔ 확정] [✎ 수정] [✕ 기각▾]               │
│ ② ACOM  추정 2.6mm 낮음 [✔ 확정] [✎ 수정] [✕ 기각▾ 혈관 고리]      │
│ ▾ 해부학 필터로 제외됨 (2)                                          │
│   a 두개강 밖 · 경계 밖 6.2mm                     [후보로 복원]     │
│   b 정맥 위 의심 · 동맥과 연결 없음   ↺ 복원됨 → [✔][✎][✕]          │
│ ＋ 놓친 병변 추가                                                   │
│ [저장]                                      [검토 완료 서명]        │
├ 이력: 개정 2 · reader1 · 확정1 기각1 복원1 · 개정 1 · reader1 · 확정1 ┤
```

## 개발자 흐름 (DX)

```powershell
$KEY = [guid]::NewGuid()
curl.exe -s -b "$env:TEMP\r.txt" -X POST localhost:8090/api/v1/jobs/42/review/revisions -H "Idempotency-Key: $KEY" -d '@rev.json' | jq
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
        text filter_status "PASSED|EXCLUDED"
        textarr filter_reasons "AF_*"
        jsonb filter_evidence "거리·마스크 값"
        text filter_version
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
| `internal/review/service_test.go · test/concurrency/review_test.go` | TST-REV-001~003 | 시험 |
| `web/src/features/viewer/{ReviewControls.tsx,AddLesionTool.tsx,RevisionHistory.tsx,useOpenTime.ts}` | 검토 화면 | 프론트 |
| `web/src/features/viewer/ExcludedList.tsx` | [후보로 복원] 버튼 | 프론트 |
| `web/src/lib/eventInvalidation.ts` | `review.changed` → 검토·후보·목록 무효화 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 개정 저장 (상세설계 12.2 + v3.0)

```json
POST /api/v1/jobs/42/review/revisions   (READER, Idempotency-Key)
{"expected_rev": 1,
 "decisions": [{"candidate_id":101,"action":"CONFIRM"},
               {"candidate_id":103,"action":"REJECT","reason":"VESSEL_LOOP"},
               {"candidate_id":201,"action":"RESTORE"},
               {"candidate_id":201,"action":"CONFIRM"}],
 "added_lesions": [{"center_lps":[14.0,28.2,20.5],"diameter_mm":2.5,"note":"R-PCom 놓침"}],
 "open_ms": 84000}
```

- 트랜잭션: `review` 잠금 → `expected_rev` 확인(409) → 검증(위반 전부 422) → `review_revision` INSERT → `current_rev` 갱신 → 감사 → `review.changed` → 멱등 완료.
- `RESTORE`: 대상이 `EXCLUDED` 후보일 때만 (`CANDIDATE_NOT_EXCLUDED`). 같은 개정 안에서 복원 뒤 확정·수정·기각을 이어 쓸 수 있다. **`candidate.filter_status`는 바꾸지 않는다** — 필터 결과는 기록 그대로 두고, 복원은 검토 개정에만 남는다 (필터 성능과 사람 판단을 섞지 않기 위해).
- 그 밖 검증: 후보 소속(`CANDIDATE_NOT_IN_JOB`), 좌표가 `volume` 범위 안(`LESION_OUT_OF_VOLUME`), 기각 사유 목록, `note` 200자.
- `note`는 식별 정보가 들어갈 수 있어 로그·이벤트·감사에는 길이만.
- 서명 후 저장 → `REVIEW_ALREADY_SIGNED`.

### 화면

- 제외 목록 펼침 → [후보로 복원] → 그 줄에 '↺ 복원됨'과 확정·수정·기각 버튼.
- 마커 색: AI 후보(주황) / 확정(파랑) / 기각(회색 점선) / 판독의 추가(보라) / 복원됨(주황 + '↺' 글자). 초록 금지, 색만으로 구분하지 않는다.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w08/W08-02-review.md`
- `- 요구사항: REQ-REV-001, REQ-AUD-001, REQ-DET-002 / HAZ-10, HAZ-13 / TST-REV-001~003` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `internal/results/candidates.go` (W07-01)
  - `web/src/features/viewer/CandidatePanel.tsx` (W07-02)
  - `web/src/features/viewer/ExcludedList.tsx` (W07-02)
  - `web/src/features/viewer/CandidateMarkers.tsx` (W07-02)
  - `web/src/features/viewer/lpsToWorld.ts` (W07-02)
  - `internal/platform/idempotency/middleware.go` (W03-02)
  - `db/migrations/0009_volume.up.sql` (W06-02)
- 후속 작업(W09-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 판독문 작성 (범위 밖)
- 검토 결과 SR 재전송 (V1)
- 복원 결과로 필터 자동 조정 (모델 변경 절차로만)

## 수용 기준

- [ ] TST-REV-001 확정·수정·기각·추가 → 개정 2개, 이전 개정 그대로
- [ ] TST-REV-002 두 세션 동시 저장 → 하나 201, 하나 409
- [ ] TST-REV-003 EXCLUDED 후보 RESTORE → 저장, PASSED 후보 RESTORE → 422 `CANDIDATE_NOT_EXCLUDED`, 복원 뒤 CONFIRM 허용, `filter_status` 불변
- [ ] 서명 후 저장 → 422, `review_revision` 수정 → DB 오류, 불변식 6
- [ ] 감사·로그·이벤트에 `note` 원문 없음
- [ ] 화면: 제외 목록에서 복원 → 이력에 '복원1', 다른 브라우저에 실시간 반영

## 확인 명령

```powershell
task gen lint test test-web check-headers
task test-concurrency ROUNDS=200
```

## 주의할 점

- 복원했다고 `candidate.filter_status`를 PASSED로 바꾸고 싶어진다 — 바꾸지 않는다.
- 마커 끌기는 검토 모드에서만.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(review): 개정·동시 저장·복원·서명 시험 추가
feat(db): 0012 review·review_revision 추가 전용
feat(review): 검토 개정·제외 후보 복원·서명
    └ 본문 끝: Refs: REQ-REV-001, REQ-DET-002, HAZ-10, HAZ-13, TST-REV-001~003
feat(web): 검토 도구·제외 후보 복원·개정 이력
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
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W08-02] 판독 검토 슬라이스 (확정·수정·기각·놓친 병변 추가·제외 후보 복원·개정·서명)"의 PR 본문 초안을 보여줘.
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
