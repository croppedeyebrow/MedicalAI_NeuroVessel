<!--
파일: docs/ai-tasks/w01/W01-02-system-status.md
목적: [W01-02] 시스템 상태 슬라이스 (DB·트랜잭션·HTTP·SSE·캐시 골격·Orthanc·worker 상태 표시줄) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w01/README.md — 1주차 개요
  - docs/ai-tasks/w01/W01-01-repo-bootstrap.md — 선행 작업
  - docs/ai-tasks/w01/W01-03-login.md — 후속 작업
  - 요구사항: REQ-AUD-001(골격) / HAZ-11 / TST-SYS-001~003
-->

# [W01-02] 시스템 상태 슬라이스 (DB·트랜잭션·HTTP·SSE·캐시 골격·Orthanc·worker 상태 표시줄)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w01-02-system-status` (최신 `master`에서 생성) |
| 주차 | 1주차 — 기반 슬라이스: 부트스트랩·시스템 상태·로그인 |
| 계획 시간 | 6h |
| 선행 작업 (master 병합 필요) | [W01-01](../w01/W01-01-repo-bootstrap.md) `chore/w01-01-repo-bootstrap` |
| 요구사항 / 위험 / 시험 | REQ-AUD-001(골격) / HAZ-11 / TST-SYS-001~003 |

## 목표

화면 위 상태 표시줄에 **DB · PACS · AI 노드 · worker · 실시간 연결** 상태가 SSE로 갱신되게 해서, DB→Go 버스→캐시→SSE→화면과 Python worker→DB 버스→화면 경로를 한 번에 뚫는다. worker가 멈추면 운영자가 바로 알 수 있어야 한다 (HAZ-11 결과 지연의 조기 발견).

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0001_platform`: `event_outbox`, `audit_entry`(추가 전용 트리거), `worker_heartbeat`, 함수 `nv_publish(type, aggregate_id, payload)` |
| 백엔드 | Go: `platform/{db,apperr,httpx,clock,bus,sse,cache,testkit}`, `config`, `serve`·`migrate` 명령, `pacs.Client.Health`, `GET /api/v1/system/status` · Python: `db.py`, `clock.py`, `log.py`, `events.py`, `queries.py`, `heartbeat.py`, `python -m nvworker run`(지금은 하트비트만) |
| 캐싱 | `cache` 패키지(제네릭·TTL·singleflight·적중/미스 통계), `pacs:health:{node}` 5초 |
| 통신 | SSE `system.heartbeat`(15초), `worker.changed`(worker 생존 전환 시, Python이 `nv_publish`로 발행) |
| 프론트 | `lib/api.ts`(fetch·problem+json), `lib/sse.ts`(EventSource·재연결), `lib/queryKeys.ts`, `lib/eventInvalidation.ts`, `components/StatusBar`, `app/Layout` |
| 시험 | 롤백 시 NOTIFY 없음, 캐시 singleflight, 상태 API(Orthanc 정지 시 장애 표시), Python 하트비트→이벤트(실제 DB), StatusBar Vitest |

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
```

흐름 전체의 기반. 상태 표시줄은 모든 화면 위에 고정되어 PACS·AI 노드·worker 중 하나라도 멈추면 판독의·운영자가 즉시 본다.

## 와이어프레임 (UI/UX)

```
모든 화면 상단 (고정)
┌──────────────────────────────────────────────────────────────────────────────┐
│ ● DB 정상 · ● PACS 정상 12ms · ● AI 노드 정상 9ms · ● worker 1대 (3초 전)      │
│ ● 실시간 연결됨 · 서버 14:03:21                                               │
└──────────────────────────────────────────────────────────────────────────────┘
장애 예) ● worker 없음 (마지막 41초 전)   ← 빨강, 클릭하면 운영 안내
```

## 개발자 흐름 (DX)

```powershell
task stack-up
go run ./cmd/neurovessel migrate up
go run ./cmd/neurovessel serve                     # :8090
worker/.venv/Scripts/python -m nvworker run        # 다른 창
curl.exe -s localhost:8090/api/v1/system/status | jq
curl.exe -N localhost:8090/api/v1/events           # system.heartbeat 15초마다 (W01-03 이후 로그인 필요)
# worker 창에서 Ctrl+C → 20초 안에 worker.changed {alive:false}
task psql -- -c "select event_type, payload from event_outbox order by id desc limit 3"
```

## ERD

```mermaid
erDiagram
    event_outbox {
        bigint id PK
        text event_type
        text aggregate_id
        jsonb payload "식별 정보 없음"
        timestamptz created_at
    }
    audit_entry {
        bigint id PK
        timestamptz at
        text actor
        text request_id
        text action
        text entity_type
        text entity_id
        jsonb before
        jsonb after
    }
    worker_heartbeat {
        text worker_id PK
        text version
        timestamptz seen_at
        bigint current_job_id
    }
```

이번 작업에서 **새로 만드는 테이블**: `event_outbox`, `audit_entry`, `worker_heartbeat` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0001_platform.up.sql / .down.sql` | outbox·감사·하트비트·`nv_publish()` | DB |
| `db/queries/platform.sql` | 하트비트 조회, outbox 읽기 | DB |
| `db/migrations.go` | embed 마이그레이션 | DB |
| `cmd/neurovessel/{serve.go,migrate.go}` | serve·migrate 하위 명령 (`--db` 옵션: 시험 템플릿용) | 백엔드 |
| `internal/config/config.go` | `NV_*` 환경변수, 기본값 | 백엔드 |
| `internal/platform/db/{db.go,tx.go}` | pgxpool, `InTx`(lock_timeout 3s) | 백엔드 |
| `internal/platform/apperr/apperr.go · internal/platform/httpx/{problem.go,middleware.go} · internal/platform/clock/clock.go` | problem+json, 미들웨어(요청 ID·로그), Clock | 백엔드 |
| `internal/platform/bus/{event.go,publish.go,listener.go}` | `Publish`(nv_publish 호출), 전용 커넥션 LISTEN | 통신 |
| `internal/platform/sse/hub.go` | SSE 허브·heartbeat | 통신 |
| `internal/platform/cache/{cache.go,onevent.go}` | 메모리 캐시·이벤트 무효화 등록 | 캐싱 |
| `internal/platform/testkit/db.go` | testcontainers 템플릿 DB | 시험 |
| `internal/pacs/client.go` | Orthanc REST 클라이언트 (`Health`, 기본 인증, 타임아웃 3s) | 통신 |
| `internal/app/{app.go,router.go,system_handlers.go}` | 앱 조립, 라우터, 상태 API | 백엔드 |
| `worker/nvworker/{db.py,clock.py,log.py,events.py,queries.py,heartbeat.py,config.py}` | DB 연결·tx, Clock, JSON 로그(허용 키), 이벤트 발행, SQL 로더, 하트비트 | 백엔드 |
| `worker/nvworker/sql/platform.sql` | 하트비트 UPSERT, `nv_publish` 호출 | DB |
| `worker/tests/conftest.py` | `db` 픽스처 (템플릿 DB = `go run ./cmd/neurovessel migrate up --db`) | 시험 |
| `worker/tests/test_heartbeat.py · test_log.py` | 하트비트·생존 전환 이벤트, 로그 허용 키 | 시험 |
| `web/src/lib/{api.ts,sse.ts,queryKeys.ts,eventInvalidation.ts}` | 통신·캐시 규약 | 프론트 |
| `web/src/components/StatusBar.tsx (+ .test.tsx)` | 상태 표시줄 | 프론트 |
| `web/src/app/Layout.tsx` | 공통 레이아웃 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### `nv_publish` (Go·Python이 같은 함수를 부른다)

```sql
CREATE FUNCTION nv_publish(p_type text, p_aggregate text, p_payload jsonb) RETURNS bigint AS $$
DECLARE v_id bigint;
BEGIN
  INSERT INTO event_outbox(event_type, aggregate_id, payload, created_at)
  VALUES (p_type, p_aggregate, p_payload, clock_timestamp()) RETURNING id INTO v_id;
  PERFORM pg_notify('nv_events', json_build_object('type', p_type, 'id', p_aggregate, 'outbox_id', v_id)::text);
  RETURN v_id;
END $$ LANGUAGE plpgsql;
```

(`created_at`은 기록용이라 `clock_timestamp()` 허용. 업무 판단 시각은 파라미터로 넘긴다.)

### 상태 API

`GET /api/v1/system/status` (W01-03부터 로그인 필요):

```json
{"server_time":"…","version":{"sw":"0.0.0-dev","git":"abc1234"},
 "db":{"ok":true},
 "pacs":{"ok":true,"latency_ms":12},"ainode":{"ok":true,"latency_ms":9},
 "workers":[{"worker_id":"DESKTOP-1:4120","alive":true,"seen_sec":3}],
 "cache":{"pacs:health":{"hits":10,"misses":2}}}
```

- worker 생존: `seen_at`이 Clock 기준 20초 이내. 판단은 Go가 상태 API 호출 때 계산 (캐시 아님).
- `version.git`은 빌드 시 `-ldflags`로 주입, 개발 실행은 `dev`.

### Python worker 골격

- `db.py`: `connect(url)`, `tx(conn)` 컨텍스트 (READ COMMITTED, `SET LOCAL lock_timeout='3s'`).
- `queries.py`: `sql/*.sql`의 `-- name: X` 블록을 읽어 `Q.X` 로 제공. 이름 중복이면 시작 시 실패.
- `log.py`: `log_event(event: str, **ids)` — 허용 키 `job_id series_id stage worker_id error_code attempt elapsed_ms model` 외는 버리고 `dropped_keys` 개수만 남긴다.
- `heartbeat.py`: 5초마다 UPSERT, 직전 상태가 없거나 30초 넘게 비었다가 돌아오면 `worker.changed {alive:true}` 발행. 종료 신호(Ctrl+C) 시 `alive:false` 발행 후 종료.
- `worker_id` = `호스트명:PID`.

### 프론트 규약

- `api.ts`: problem+json을 `ApiError{status, code, reasons}`로. 401이면 `/login`으로 (W01-03에서 연결).
- `sse.ts`: `EventSource` 재연결(1·2·4·8초), 재연결 시 `queryClient.invalidateQueries()` 전체.
- `StatusBar`: `['system','status']`를 10초 staleTime + `system.heartbeat`·`worker.changed`로 갱신. 빨강·회색만 경고색, 정상은 회색 점(초록 금지 규칙은 결과 상태용이지만 색 체계를 통일).

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w01/W01-02-system-status.md`
- `- 요구사항: REQ-AUD-001(골격) / HAZ-11 / TST-SYS-001~003` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `deploy/compose.dev.yml` (W01-01)
  - `Taskfile.yml` (W01-01)
  - `cmd/neurovessel/main.go` (W01-01)
  - `worker/pyproject.toml` (W01-01)
  - `web/vite.config.ts` (W01-01)
- 후속 작업(W01-03)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 로그인·권한 (W01-03)
- 작업 큐 (W04-01)
- outbox 재발송 중계 (V1 — NOTIFY로 충분)

## 수용 기준

- [ ] TST-SYS-001 롤백된 트랜잭션의 `Publish`는 SSE로 나가지 않음 (Go·Python 각각)
- [ ] TST-SYS-002 Orthanc `ainode`를 멈추면 10초 안에 상태 표시줄에 `AI 노드 장애`, 다시 켜면 복구
- [ ] TST-SYS-003 worker 종료 후 25초 안에 `worker 없음`, 다시 켜면 `worker 1대`
- [ ] 캐시 singleflight: 같은 키 동시 100회 미스 → 로드 1회
- [ ] `audit_entry` UPDATE·DELETE 시도 → 오류 (트리거)
- [ ] 마이그레이션 up → down → up
- [ ] 로그 JSON에 허용 키 외 값이 없음 (`test_log.py`), `check_phi_logging` 통과

## 확인 명령

```powershell
task stack-up
task gen lint test test-py test-web check-headers
task dev   # (serve + worker + web) 상태 표시줄 확인
```

## 주의할 점

- NOTIFY는 같은 트랜잭션에서 보내야 커밋 시에만 전달된다. 커밋 뒤 따로 보내면 '커밋됐는데 알림 누락' 틈이 생긴다.
- Listener는 풀 커넥션이 아니라 전용 커넥션을 써야 한다 (LISTEN은 세션에 묶임).
- Python 시험의 템플릿 DB는 세션당 한 번만 만든다. 시험마다 `CREATE DATABASE … TEMPLATE`로 복제한다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(platform): 롤백 시 이벤트 미발행·캐시 singleflight 시험 추가
feat(db): 0001_platform 마이그레이션과 nv_publish 함수
feat(platform): db·bus·sse·cache·clock 골격
feat(pacs): Orthanc 상태 확인 클라이언트
feat(app): 시스템 상태 API
test(worker): 하트비트·생존 이벤트 시험 추가
feat(worker): DB·로그·이벤트·하트비트 골격
feat(web): 상태 표시줄과 SSE 연결
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w01/W01-02-system-status.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w01-02-system-status
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W01-02] 시스템 상태 슬라이스 (DB·트랜잭션·HTTP·SSE·캐시 골격·Orthanc·worker 상태 표시줄)"의 PR 본문 초안을 보여줘.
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
