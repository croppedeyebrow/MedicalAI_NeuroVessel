<!--
파일: docs/ai-tasks/w04/W04-01-job-queue.md
목적: [W04-01] 작업 큐 슬라이스 ★ (상태 기계·임대·하트비트·재시도·운영 화면·동시성) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w04/README.md — 4주차 개요
  - docs/ai-tasks/w03/W03-02-routing-rules.md — 선행 작업
  - docs/ai-tasks/w04/W04-02-status-sr.md — 후속 작업
  - 요구사항: REQ-ING-001 / HAZ-11, HAZ-12 / TST-Q-001~003
-->

# [W04-01] 작업 큐 슬라이스 ★ (상태 기계·임대·하트비트·재시도·운영 화면·동시성)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w04-01-job-queue` (최신 `master`에서 생성) |
| 주차 | 4주차 — 작업 큐·결과 상태 ★ |
| 계획 시간 | 9h |
| 선행 작업 (master 병합 필요) | [W03-02](../w03/W03-02-routing-rules.md) `feat/w03-02-routing-rules` |
| 요구사항 / 위험 / 시험 | REQ-ING-001 / HAZ-11, HAZ-12 / TST-Q-001~003 |

## 목표

worker가 여러 개 돌아도 작업 하나는 정확히 한 번만 처리되고, worker가 죽으면 임대가 만료되어 다른 worker가 이어받으며, 결과는 PACS에 한 번만 간다. **worker 4개·작업 1,000개 중복 처리 0건, 강제 종료 후 결과 1회 전송**을 증명한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0005_job_queue`: `job` 임대·재시도 컬럼(`attempts`, `max_attempts`, `run_after`, `lease_owner`, `lease_until`, `version`), `job_event`(추가 전용), 함수 `nv_job_transition_allowed(from,to)`, 상태 변경 트리거(허용 표 위반 시 오류 + `job_event` 자동 기록) |
| 백엔드 | Python `runner.py` 완성(임대 10분·하트비트 60초 연장·단계 루프·오류 분류·지수 백오프) · Go `jobs.Service`(전이·재시도·취소), `jobs.Reaper`(gateway 안 30초 주기), 운영 API |
| 캐싱 | 없음 — 작업 상태는 판정이므로 캐시하지 않는다 |
| 통신 | `LISTEN nv_jobs` + 5초 폴링, `job.changed`에 `stage` 포함, `GET /api/v1/ops/jobs`, `POST /api/v1/ops/jobs/{id}/retry`·`cancel` |
| 프론트 | `features/ops/JobsPage`(상태 필터·단계·시도 수·이력 서랍·재시도·취소), 판독 목록 단계 진행 막대 |
| 시험 | TST-Q-001(worker 강제 종료 → 임대 만료 → 재처리, 결과 1회), TST-Q-002(worker 4개 × 1,000건, `ROUNDS`), TST-Q-003(Go 허용 표 = DB 함수), chaos(gateway 종료) |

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
    class ROUTE,DEID,SEG,DET,MEAS,OUT,SEND hl
```

흐름 가운데 모든 분석 단계가 이 큐 위에서 돈다. 중복 처리는 같은 검사에 결과 두 벌, 처리 누락은 결과 지연(HAZ-11)이 된다.

## 와이어프레임 (UI/UX)

```
/ops/jobs   (운영자)
┌ 작업 ─ 상태 [전체▾] ───────────────────────────────────────── worker 2대 ┐
├─────┬────────────┬────────────┬──────┬──────────────┬───────────────────┤
│ 작업 │ 상태        │ 단계        │ 시도  │ 오류          │                   │
│ 42  │ RUNNING    │ SEGMENT ▓▓░ │ 1/3  │              │ [이력]             │
│ 41  │ RETRY_WAIT │ SEND       │ 2/5  │ E_IO_TRANSIENT│ 34초 뒤 [이력]      │
│ 40  │ FAILED_FINAL│ LOAD      │ 1/3  │ E_GEOMETRY   │ [이력] [재시도✕]    │
│ 39  │ QUEUED     │ —          │ 0/3  │              │ [취소]             │
└─────┴────────────┴────────────┴──────┴──────────────┴───────────────────┘
[이력] 서랍: 시각 · from → to · 단계 · worker · 오류 코드 (태그 값 없음)
```

## 개발자 흐름 (DX)

```powershell
task dev
worker/.venv/Scripts/python -m nvworker run --worker-count 2      # 프로세스 2개
task test-concurrency ROUNDS=1000                                   # worker 4개 × 1,000
task test-chaos                                                     # worker·gateway 강제 종료
task psql -- -c "select to_state, count(*) from job_event group by 1"
```

## ERD

```mermaid
erDiagram
    series ||--o{ job : "분석 작업"
    job ||--o{ job_event : "상태 이력"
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
    job_event {
        bigint id PK
        bigint job_id FK
        text from_state
        text to_state
        text stage
        jsonb detail
        timestamptz at
    }
    series {
        bigint id PK
        bigint study_id FK
        text pseudo_uid UK
        text orthanc_id
        text modality
        int num_instances
        text files_sha256
    }
```

이번 작업에서 **새로 만드는 테이블**: `job_event` (+ `job` 컬럼 추가) (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0005_job_queue.up.sql / .down.sql` | 임대 컬럼, job_event, 전이 함수·트리거 | DB |
| `db/queries/jobs.sql` | 운영 조회, 재시도·취소, 임대 회수 | DB |
| `internal/jobs/{transition.go,service.go,reaper.go,handlers.go}` | 허용 표, 전이, 회수, 운영 API | 백엔드 |
| `internal/jobs/transition_test.go` | TST-Q-003 Go 표 = DB 함수 | 시험 |
| `cmd/neurovessel/gateway.go` | Reaper 기동 | 백엔드 |
| `worker/nvworker/{runner.py,lease.py,errors.py}` | 임대·하트비트·단계 루프, 오류 분류 | 백엔드 |
| `worker/nvworker/sql/jobs.sql` | `PickJob`, `ExtendLease`, `Transition` | DB |
| `worker/tests/concurrency/test_queue_concurrency.py` | TST-Q-002 | 시험 |
| `test/chaos/kill_test.go` | TST-Q-001, gateway 종료 (빌드 태그 chaos) | 시험 |
| `web/src/features/ops/{JobsPage.tsx,JobHistoryDrawer.tsx}` | 운영 화면 | 프론트 |
| `web/src/features/worklist/StageProgress.tsx` | 단계 진행 막대 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 임대 쿼리 (worker `sql/jobs.sql`)

```sql
-- 용도: 실행 가능한 작업 하나를 잠그고 임대한다 (여러 worker 동시 안전). 시각은 Clock 값을 파라미터로.
-- name: PickJob
UPDATE job SET state = 'RUNNING', lease_owner = %(worker)s,
       lease_until = %(now)s + interval '10 minutes', attempts = attempts + 1, version = version + 1
WHERE id = (SELECT id FROM job
            WHERE state IN ('QUEUED','RETRY_WAIT') AND run_after <= %(now)s
            ORDER BY priority, run_after FOR UPDATE SKIP LOCKED LIMIT 1)
RETURNING id, series_id, stage, attempts, max_attempts;
```

- `ExtendLease`: `WHERE id=… AND lease_owner=…` — 다른 worker가 이미 가져갔으면 0행 → **즉시 단계 중단**(결과를 쓰지 않는다).
- 모든 전이 쿼리는 `AND lease_owner = %(worker)s` 조건을 건다. 임대를 잃은 worker의 늦은 쓰기를 막는 핵심.
- 단계 재시작: `job.stage`가 마지막으로 **완료한** 단계. 재처리는 다음 단계부터가 아니라 **DEID부터 다시** (작업 폴더를 지우고). 단순하고 안전하다 — 단계별 이어하기는 V1.

### 전송 중복 방지

- SEND 직전 트랜잭션에서 `result_object.send_status='SENDING'` + 임대 확인. 임대를 잃으면 보내지 않는다.
- 결과 SOPInstanceUID는 `job_id`·단계·모델에서 **결정적으로** 만든다(`2.25.` + 해시) → 재처리로 다시 보내도 PACS에는 같은 인스턴스가 덮어써질 뿐 두 벌이 생기지 않는다. 시험에서 pacs 인스턴스 수로 확인.

### 오류 분류 (`errors.py`)

단계 함수는 `NvError(code, retryable)`만 던진다 (코드는 00-공통규칙 3-4 표 안에서만). 분류되지 않은 예외는 목록 밖 코드를 새로 만들지 않고 재시도 가능 `E_IO_TRANSIENT`로 한 번 다시 시도하며, 두 번째도 같은 예외 형식이면 `FAILED_FINAL`(`E_IO_TRANSIENT`) + 운영자 알림으로 끝낸다. 예외 메시지는 저장하지 않고 예외 **형식 이름**만 `job_event.detail.exc_type`에 남긴다 (메시지에 태그 값이 섞일 수 있으므로).

### 백오프

`run_after = now + 30초 × 2^(attempts-1)`, SEND는 `max_attempts=5`(→ `SEND_FAILED`), 나머지 3.

### 운영 API

- `POST /ops/jobs/{id}/retry` (OPERATOR, 멱등): `FAILED_FINAL`·`SEND_FAILED`이고 오류 코드가 `E_IO_TRANSIENT`·`E_TIMEOUT`·`E_SEND`일 때만 → `QUEUED`, attempts 0. 아니면 `JOB_NOT_RETRYABLE`.
- `POST /ops/jobs/{id}/cancel`: `QUEUED`·`RETRY_WAIT`만.
- 둘 다 감사 기록.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w04/W04-01-job-queue.md`
- `- 요구사항: REQ-ING-001 / HAZ-11, HAZ-12 / TST-Q-001~003` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/runner.py` (W02-02)
  - `worker/nvworker/sql/jobs.sql` (W02-02)
  - `db/migrations/0003_ingest.up.sql` (W02-02)
  - `internal/gateway/ingest.go` (W02-02)
  - `worker/nvworker/send.py` (W02-02)
- 후속 작업(W04-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 단계별 이어하기 (V1)
- 우선순위 조정 화면 (V1)
- worker 자동 증설 (범위 밖)

## 수용 기준

- [ ] TST-Q-001 SEGMENT 단계 중 worker 강제 종료 → 임대 만료 후 다른 worker가 처리 → pacs에 결과 인스턴스 1벌
- [ ] TST-Q-002 worker 4개 × 작업 1,000개(가짜 단계) → 각 작업 정확히 1회 완료, `ROUNDS=1000` 통과
- [ ] TST-Q-003 Go `Allowed` 표와 DB `nv_job_transition_allowed`가 모든 상태 쌍에서 같음
- [ ] 허용되지 않은 전이 UPDATE → DB 오류 (트리거)
- [ ] 임대를 잃은 worker의 전이 쿼리 → 0행, 결과 미기록
- [ ] `job_event.detail`에 태그 값·예외 메시지 없음
- [ ] 화면: 운영 화면에서 단계가 실시간으로 바뀌고, 재시도 버튼이 규칙대로 활성/비활성

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
task test-concurrency ROUNDS=1000
task test-chaos
```

## 주의할 점

- 임대 만료 판단에 DB `now()`를 쓰지 않는다 (00-공통규칙 3-8). 시험에서 Clock을 앞으로 돌려 만료를 만든다.
- Python 동시성 시험은 스레드가 아니라 프로세스로 (`multiprocessing`) — 실제 운영과 같게.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(jobs): 전이 허용 표·임대 상실·동시 처리 시험 추가
feat(db): 0005_job_queue 임대 컬럼·job_event·전이 트리거
feat(worker): 임대·하트비트·오류 분류 실행기
    └ 본문 끝: Refs: REQ-ING-001, HAZ-11, TST-Q-001~002
feat(jobs): 전이 서비스·임대 회수·운영 API
test(jobs): 강제 종료 chaos 시험 추가
feat(web): 운영 작업 화면과 단계 진행 막대
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w04/W04-01-job-queue.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w04-01-job-queue
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W04-01] 작업 큐 슬라이스 ★ (상태 기계·임대·하트비트·재시도·운영 화면·동시성)"의 PR 본문 초안을 보여줘.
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
