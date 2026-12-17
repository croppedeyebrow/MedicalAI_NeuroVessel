<!--
파일: docs/ai-tasks/w04/W04-02-status-sr.md
목적: [W04-02] 결과 상태 슬라이스 (4종 결과·상태 SR·분석 실패 SR·판독 목록 배지) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w04/README.md — 4주차 개요
  - docs/ai-tasks/w04/W04-01-job-queue.md — 선행 작업
  - docs/ai-tasks/w05/W05-01-deid.md — 후속 작업
  - 요구사항: REQ-OUT-001, REQ-OUT-002 / HAZ-07 / TST-OUT-002~003
-->

# [W04-02] 결과 상태 슬라이스 (4종 결과·상태 SR·분석 실패 SR·판독 목록 배지)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w04-02-status-sr` (최신 `master`에서 생성) |
| 주차 | 4주차 — 작업 큐·결과 상태 ★ |
| 계획 시간 | 6h |
| 선행 작업 (master 병합 필요) | [W04-01](../w04/W04-01-job-queue.md) `feat/w04-01-job-queue` |
| 요구사항 / 위험 / 시험 | REQ-OUT-001, REQ-OUT-002 / HAZ-07 / TST-OUT-002~003 |

## 목표

판독의가 PACS에서 결과를 볼 때 **"후보 없음"과 "분석 실패"와 "분석 대상 아님"을 절대 혼동하지 않게** 한다. 실패해도 PACS에 "분석 실패 — AI 없이 판독하세요" SR이 반드시 도착하고, 모든 SR에 SW·모델 버전과 보조 목적 문구가 들어간다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0006_status_notice`: `job.notice_pending`(상태 SR을 보내야 하는 종료 작업 표시) |
| 백엔드 | Python `dicomout/status_sr.py`(TID 1500 + 결과 상태 항목), runner가 `notice_pending` 작업 처리 · Go: gateway가 `SKIPPED`에 `notice_pending=NV_SEND_NOT_ELIGIBLE_SR` 설정, `E_RELINK`는 항상 false |
| 캐싱 | 없음 — 결과 상태는 판정 결과라 캐시하지 않는다 |
| 통신 | 상태 SR C-STORE, `job.changed`에 `outcome` |
| 프론트 | `components/OutcomeBadge`, `lib/notices.ts`(고지 문구 단일 출처), 판독 목록 정렬(FAILED 최상단) |
| 시험 | TST-OUT-003(4종 SR 내용), TST-OUT-002(손상 DICOM → 실패 SR이 pacs 도착), 불변식 1·2, OutcomeBadge 문구·색 Vitest |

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
    class NE,FAIL,OUT,SEND,READ hl
```

실패와 대상 아님도 '결과'로 PACS에 돌아가야 한다. 아무것도 안 오면 판독의는 AI가 '이상 없음'이라고 본 것으로 오해할 수 있다 (HAZ-07).

## 와이어프레임 (UI/UX)

```
판독 목록 결과 칸 (문구 고정, 색: 빨강·주황·회색만)
┌──────────────────────────────────────────────────────────────┐
│ ■ 분석 실패 — AI 없이 판독하세요            (빨강, 목록 최상단) │
│ ▲ AI 후보 2개                              (주황)             │
│ ○ AI가 후보를 찾지 못함 — 동맥류가 없다는 뜻이 아닙니다 (회색)  │
│ ○ 분석 대상 아님 (RT_CTA_DISABLED)         (회색)             │
└──────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
# 손상 DICOM 만들기: 팬텀 한 장을 잘라 업로드
worker/.venv/Scripts/python -m tools.nifti2dcm C:/nv-data/phantom/P3.nii.gz --out C:/nv-data/dicom/P3bad --drop-slices 40,41
worker/.venv/Scripts/python -m tools.upload C:/nv-data/dicom/P3bad --to pacs    # → E_GEOMETRY → 실패 SR
curl.exe -s -u nv:nv "localhost:8042/tools/find" -d '{"Level":"Series","Query":{"Modality":"SR"}}' | jq length
```

## ERD

```mermaid
erDiagram
    job ||--o{ result_object : "결과 DICOM"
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
    result_object {
        bigint id PK
        bigint job_id FK
        text kind "SEG|SR|MESH"
        text sop_instance_uid
        text file_sha256
        timestamptz sent_at
        text send_status
    }
```

이번 작업에서 **새로 만드는 테이블**: (없음 — `job.notice_pending` 컬럼 추가) (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0006_status_notice.up.sql / .down.sql` | `notice_pending` | DB |
| `worker/nvworker/dicomout/{status_sr.py,common_sr.py}` | 상태 SR, SR 공통(버전·고지 문구·알고리즘 식별) | 백엔드 |
| `worker/nvworker/notices.py` | 고지·상태 문구 단일 출처 (화면 `notices.ts`와 같은 문장) | 백엔드 |
| `worker/nvworker/runner.py` | `notice_pending` 작업 처리 경로 | 백엔드 |
| `worker/nvworker/sql/jobs.sql` | `PickNotice` | DB |
| `internal/gateway/ingest.go` | SKIPPED 시 notice 설정 | 백엔드 |
| `worker/tests/test_status_sr.py` | TST-OUT-003 | 시험 |
| `web/src/components/OutcomeBadge.tsx (+ .test.tsx) · web/src/lib/notices.ts` | 결과 배지, 문구 | 프론트 |
| `tools/nifti2dcm/convert.py` | `--drop-slices` (손상 시리즈 생성) | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 상태 SR

- `highdicom.sr.Comprehensive3DSR` + TID 1500 `MeasurementReport`(측정 그룹 없음) + 결과 상태를 담는 정성 평가 항목.
- 결과 상태 코드: 사설 코드 체계 `99NV` — `NV-OUTCOME` = `CANDIDATES|NO_CANDIDATES|FAILED|NOT_ELIGIBLE`. 사설 코드는 `docs/NeuroVessel/dicom-conformance.md`에 표로 남긴다.
- 모든 SR(상태·후보) 공통(`common_sr.py`): 알고리즘 식별(TID 4019: `NeuroVessel`, 버전 = SW 버전 + 모델 버전), 고지 문구 텍스트 항목, `SeriesNumber=9002`.
- FAILED 문구에는 오류 코드만 (예: `E_GEOMETRY`). 예외 메시지·태그 값 금지.
- `NOT_ELIGIBLE`에는 라우팅 사유 코드 목록.
- **`E_RELINK`는 상태 SR도 보내지 않는다** (어느 Study에 붙일지가 불확실하므로) — 운영자 알림만.

### notice 처리

- `FAILED_FINAL`로 전이하는 트랜잭션에서 `notice_pending = (error_code <> 'E_RELINK')`.
- runner는 일반 작업보다 notice를 먼저 가져간다 (판독의가 기다리는 정보).
- notice SR 전송 성공 → `notice_pending=false`, `RESULT_SENT`. 실패는 SEND와 같은 재시도 규칙.
- W05-02 전에는 원본 UID로 붙인다 (`seg.py`와 같은 인자 구조).

### 불변식 등록

1. 종료 상태(`RESULT_SENT` `SEND_FAILED` `CANCELLED`)면 `outcome` NOT NULL, 아니면 NULL (`CANCELLED`는 NULL 허용 — 표에 명시)
2. `RESULT_SENT`면 `result_object` ≥ 1, 모두 `sent_at` 있음

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w04/W04-02-status-sr.md`
- `- 요구사항: REQ-OUT-001, REQ-OUT-002 / HAZ-07 / TST-OUT-002~003` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/runner.py` (W02-02)
  - `worker/nvworker/dicomout/seg.py` (W02-02)
  - `worker/nvworker/send.py` (W02-02)
  - `internal/gateway/ingest.go` (W02-02)
  - `web/src/components/AssistBanner.tsx` (W01-03)
  - `web/src/features/worklist/WorklistPage.tsx` (W02-02)
- 후속 작업(W05-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 후보 SR (W07-02)
- Secondary Capture 보조 영상 (V1)
- 운영자 알림 메일 (범위 밖 — 화면 표시만)

## 수용 기준

- [ ] TST-OUT-003 네 가지 상태 SR을 pydicom으로 다시 읽어 상태 코드·문구·버전·알고리즘 식별 확인
- [ ] TST-OUT-002 손상 시리즈 → `FAILED_FINAL E_GEOMETRY` → pacs에 같은 Study의 실패 SR 도착 (stack)
- [ ] `E_RELINK` 작업은 PACS로 아무것도 보내지 않음
- [ ] OutcomeBadge: 네 문구가 `notices.ts`와 같고 초록색 없음, FAILED 최상단 정렬 (Vitest)
- [ ] Python `notices.py`와 TS `notices.ts`의 문장이 같음 (시험이 두 파일을 읽어 비교)
- [ ] 불변식 1·2 등록, 통합 시험마다 확인

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
task test-stack
```

## 주의할 점

- highdicom SR API는 판마다 인자가 조금 다르다. 고정한 판의 문서 예제(TID 1500)에서 시작한다.
- 사설 코드 체계 이름은 `99`로 시작해야 한다 (DICOM 규칙).

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(dicomout): 4종 상태 SR 시험 추가
feat(db): 0006 notice_pending
feat(dicomout): SR 공통부와 상태 SR
    └ 본문 끝: Refs: REQ-OUT-001, HAZ-07, TST-OUT-003
feat(worker): 실패·대상 아님 알림 전송 경로
feat(web): 결과 상태 배지와 고지 문구 단일 출처
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w04/W04-02-status-sr.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w04-02-status-sr
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W04-02] 결과 상태 슬라이스 (4종 결과·상태 SR·분석 실패 SR·판독 목록 배지)"의 PR 본문 초안을 보여줘.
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
