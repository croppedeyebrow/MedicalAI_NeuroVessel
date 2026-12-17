<!--
파일: docs/ai-tasks/w01/W01-03-login.md
목적: [W01-03] 로그인 슬라이스 (사용자·세션·역할·로그인 화면·보조 고지 띠) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w01/README.md — 1주차 개요
  - docs/ai-tasks/w01/W01-02-system-status.md — 선행 작업
  - docs/ai-tasks/w02/W02-01-geometry-phantom.md — 후속 작업
  - 요구사항: REQ-SEC-001, REQ-VIEW-001 / HAZ-10 / TST-SEC-001~002
-->

# [W01-03] 로그인 슬라이스 (사용자·세션·역할·로그인 화면·보조 고지 띠)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w01-03-login` (최신 `master`에서 생성) |
| 주차 | 1주차 — 기반 슬라이스: 부트스트랩·시스템 상태·로그인 |
| 계획 시간 | 5h |
| 선행 작업 (master 병합 필요) | [W01-02](../w01/W01-02-system-status.md) `feat/w01-02-system-status` |
| 요구사항 / 위험 / 시험 | REQ-SEC-001, REQ-VIEW-001 / HAZ-10 / TST-SEC-001~002 |

## 목표

판독의·연구자·운영자·감사자가 로그인해 역할에 맞는 메뉴만 보고, **모든 화면 상단에 "AI 결과는 판독 보조 정보이며 최종 판단은 의사가 합니다"가 항상** 보이게 한다 (REQ-VIEW-001, 자동화 편향 HAZ-10 완화).

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0002_auth`: `app_user`, `user_session` |
| 백엔드 | `platform/auth`(argon2id, 세션 토큰 해시 저장, 12시간 만료), `POST /api/v1/auth/login`·`logout`, `GET /api/v1/me`, 역할 미들웨어, `neurovessel seed users`(역할별 계정 4개, 비밀번호 한 번만 출력) |
| 캐싱 | `session:{token_hash}` 60초, 로그아웃 시 즉시 무효화 |
| 통신 | SSE·상태 API 로그인 필수(401), 세션 쿠키 `HttpOnly; SameSite=Strict` |
| 프론트 | `features/auth/LoginPage`, `useMe`, `AuthGuard`(401 → /login), 역할별 메뉴, `components/AssistBanner`(고정 고지 띠 + SW 버전) |
| 시험 | 권한 전수 표 시험(라우트 × 역할), 세션 만료, 로그아웃 후 캐시 무효화, AssistBanner가 모든 라우트에 렌더(Vitest) |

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

판독 화면에 들어가기 위한 문. 고지 띠는 이후 모든 화면의 공통 요소다.

## 와이어프레임 (UI/UX)

```
/login
┌ NeuroVessel ───────────────────────────┐
│ 아이디   [            ]                │
│ 비밀번호 [            ]                │
│                [로그인]                │
│ 연구용 소프트웨어 · 진단에 사용하지 않음 │
└────────────────────────────────────────┘

로그인 후 모든 화면
┌──────────────────────────────────────────────────────────────────────────┐
│ ⚠ AI 결과는 판독 보조 정보입니다. 최종 판단은 의사가 합니다.               │
│   결과가 없다고 동맥류가 없는 것은 아닙니다.   SW 0.0.0-dev · 모델 —       │ ← 닫기 버튼 없음
├──────────────────────────────────────────────────────────────────────────┤
│ [판독 목록] [운영*] [연구*] [감사*]           reader1 (판독의) [로그아웃]  │ * 역할별
│ (상태 표시줄)                                                             │
```

## 개발자 흐름 (DX)

```powershell
go run ./cmd/neurovessel migrate up
go run ./cmd/neurovessel seed users        # reader1·research1·ops1·audit1 비밀번호 출력 (커밋 금지)
curl.exe -s -c "$env:TEMP\r.txt" -X POST localhost:8090/api/v1/auth/login -d '{"login":"reader1","password":"…"}'
curl.exe -s -b "$env:TEMP\r.txt" localhost:8090/api/v1/me | jq
```

## ERD

```mermaid
erDiagram
    app_user ||--o{ user_session : "로그인"
    app_user {
        bigint id PK
        text login UK
        text display_name
        text role "READER|RESEARCHER|OPERATOR|AUDITOR"
        text pw_hash
        boolean active
    }
    user_session {
        text token_hash PK
        bigint user_id FK
        timestamptz expires_at
    }
```

이번 작업에서 **새로 만드는 테이블**: `app_user`, `user_session` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0002_auth.up.sql / .down.sql` | 사용자·세션 | DB |
| `db/queries/auth.sql` | 사용자 조회, 세션 생성·조회·삭제 | DB |
| `internal/platform/auth/{password.go,session.go,middleware.go,roles.go}` | argon2id, 세션, 인증·역할 미들웨어 | 백엔드 |
| `internal/app/auth_handlers.go` | login·logout·me | 백엔드 |
| `internal/app/permission_test.go` | 라우트 × 역할 전수 표 | 시험 |
| `cmd/neurovessel/seed.go` | `seed users` | 백엔드 |
| `web/src/features/auth/{LoginPage.tsx,useMe.ts,AuthGuard.tsx}` | 로그인 | 프론트 |
| `web/src/components/AssistBanner.tsx (+ .test.tsx)` | 고정 고지 띠 | 프론트 |
| `web/src/app/{routes.tsx,Layout.tsx}` | 역할별 메뉴, 띠 배치 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 역할과 권한 (이후 작업이 행을 추가한다)

| 라우트 | READER | RESEARCHER | OPERATOR | AUDITOR |
|---|---|---|---|---|
| `GET /api/v1/system/status`, `/events`, `/me` | ✓ | ✓ | ✓ | ✓ |
| 판독 목록·뷰어·검토 (W02-02~) | ✓ | 읽기 | — | 읽기 |
| 운영(`/ops/*`) (W03-02~) | — | — | ✓ | 읽기 |
| 연구(`/research/*`) (W08-01~) | — | ✓ | 읽기 | 읽기 |

권한 표는 `internal/platform/auth/roles.go` 한 곳에 상수로 두고, `permission_test.go`가 등록된 모든 라우트를 순회해 표와 비교한다 (새 라우트를 추가하고 표를 안 고치면 시험 실패).

### 세션

- 토큰 32바이트 랜덤, DB에는 SHA-256 해시만. 쿠키 `nv_session`. `NV_COOKIE_SECURE=false`(개발) 기본.
- 로그인 실패 메시지는 하나로 ("아이디 또는 비밀번호가 맞지 않습니다").
- 감사: `auth.login`, `auth.logout` (비밀번호·토큰 저장 금지).

### 고지 띠 (REQ-VIEW-001)

- 문구는 00-공통규칙 3-7과 같은 출처(`web/src/lib/notices.ts`)에서 가져온다. 이후 SR 문구와 같은 문장을 쓴다 (W04-02).
- 버전: `/system/status`의 `version.sw`, 모델 버전은 W06-02부터 채움(지금은 `—`).
- 닫기·숨기기 기능을 만들지 않는다.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w01/W01-03-login.md`
- `- 요구사항: REQ-SEC-001, REQ-VIEW-001 / HAZ-10 / TST-SEC-001~002` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/migrations/0001_platform.up.sql` (W01-02)
  - `internal/platform/db/tx.go` (W01-02)
  - `internal/platform/cache/cache.go` (W01-02)
  - `internal/app/router.go` (W01-02)
  - `web/src/lib/api.ts` (W01-02)
  - `web/src/app/Layout.tsx` (W01-02)
- 후속 작업(W02-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 비밀번호 변경·사용자 관리 화면 (V1)
- SSO·외부 인증 (범위 밖)
- 판독 목록 (W02-02)

## 수용 기준

- [ ] TST-SEC-001 권한 전수 표: 모든 라우트 × 역할 조합이 표대로 200/403/401
- [ ] TST-SEC-002 세션 만료·로그아웃 후 같은 쿠키 → 401, 캐시에 남아 있어도 거절
- [ ] 로그인하지 않은 SSE 연결 → 401
- [ ] AssistBanner가 로그인 후 모든 라우트에 보이고 닫을 수 없음 (Vitest)
- [ ] 감사 기록에 비밀번호·토큰 없음

## 확인 명령

```powershell
task gen lint test test-web check-headers
task dev   # 네 역할로 로그인해 메뉴 확인
```

## 주의할 점

- seed가 출력한 비밀번호를 문서·커밋에 남기지 않는다.
- 역할 이름은 00-공통규칙 3-9 표와 같아야 한다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(platform): 권한 전수 표·세션 만료 시험 추가
feat(db): 0002_auth 사용자·세션
feat(platform): argon2id 인증과 역할 미들웨어
feat(app): 로그인·로그아웃·me API와 seed users
feat(web): 로그인 화면·AuthGuard·고정 고지 띠
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w01/W01-03-login.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w01-03-login
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W01-03] 로그인 슬라이스 (사용자·세션·역할·로그인 화면·보조 고지 띠)"의 PR 본문 초안을 보여줘.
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
