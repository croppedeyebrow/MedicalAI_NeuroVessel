<!--
파일: docs/ai-tasks/w05/W05-02-uid-relink.md
목적: [W05-02] 원본 UID 재연결 슬라이스 ★ (4중 검증·전송 차단·동시 처리) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w05/README.md — 5주차 개요
  - docs/ai-tasks/w05/W05-01-deid.md — 선행 작업
  - docs/ai-tasks/w06/W06-01-seg-train.md — 후속 작업
  - 요구사항: REQ-DEID-002 / HAZ-04 / TST-DEID-004~005
-->

# [W05-02] 원본 UID 재연결 슬라이스 ★ (4중 검증·전송 차단·동시 처리)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w05-02-uid-relink` (최신 `master`에서 생성) |
| 주차 | 5주차 — 비식별·원본 연결 ★ |
| 계획 시간 | 7h |
| 선행 작업 (master 병합 필요) | [W05-01](../w05/W05-01-deid.md) `feat/w05-01-deid` |
| 요구사항 / 위험 / 시험 | REQ-DEID-002 / HAZ-04 / TST-DEID-004~005 |

## 목표

가명 UID로 분석한 결과를 **원본 Study에 정확히 붙이고, 조금이라도 의심되면 아무것도 보내지 않는다.** 이 프로젝트에서 가장 치명적인 위험(다른 환자 결과 연결, HAZ-04)을 막는 작업. 두 환자 동시 처리와 100건 무작위 순서에서 연결 오류 0건을 증명한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 없음 — `phi.uid_map`과 `nv_relink()`는 W05-01에서 만들었다 |
| 백엔드 | Python `dicomout/relink.py`(원본 UID 복원·원본 헤더 읽기·4중 검증), EXPORT 단계가 SEG·SR 생성 시 relink 결과만 사용, 실패 → `E_RELINK`(재시도 없음, 아무것도 안 보냄) |
| 캐싱 | 없음 — 결과 연결은 판정이다 |
| 통신 | ainode에서 원본 첫 인스턴스 태그 조회(메모리에서만), `job.changed`에 `error_code=E_RELINK` |
| 프론트 | `features/viewer/RelinkChecks`(4항목 통과/실패만), 운영 화면 `E_RELINK` 경고 띠 |
| 시험 | TST-DEID-004(두 환자 동시), TST-DEID-005(worker 2개 × 100건 무작위), 일부러 틀린 `uid_map` → 전송 0건, 불변식 4 |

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
    class OUT,SEND hl
```

결과가 PACS로 나가기 직전의 마지막 관문. 여기를 통과하지 못하면 PACS에 아무것도 가지 않는다.

## 와이어프레임 (UI/UX)

```
작업 정보 칸
┌ 결과 연결 검증 ───────────────┐
│ ✔ 원본 Study UID 일치          │
│ ✔ 참조 시리즈 존재             │
│ ✔ 프레임 수 = 원본 슬라이스 수  │
│ ✔ 환자 ID 해시 일치            │
└───────────────────────────────┘
운영 화면 상단 (E_RELINK 발생 시)
┌ ■ 결과 연결 검증 실패 1건 — 작업 #57. PACS로 아무것도 보내지 않았습니다. 판독의에게 알리세요. ┐
```

## 개발자 흐름 (DX)

```powershell
task test-py -- -k relink
task test-concurrency ROUNDS=100      # worker 2개 × 100건
# 일부러 깨뜨리기 (시험 전용 DB)
task psql -- -c "update phi.uid_map set original_sha256='x' where level='STUDY' and pseudo_uid=(select pseudo_uid from study order by id desc limit 1)"
```

## ERD

이번 작업은 DB 테이블을 만들거나 바꾸지 않는다. 전체 ERD는 [01-아키텍처 5장](../01-아키텍처.md).

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `worker/nvworker/dicomout/relink.py` | 원본 UID 복원·원본 헤더·4중 검증 (원본 정보를 다루는 두 곳 중 하나) | 백엔드 |
| `worker/nvworker/stages/export.py` | SEG·SR 생성에 relink 결과 사용 | 백엔드 |
| `worker/nvworker/dicomout/{seg.py,status_sr.py,common_sr.py}` | `referenced_uids`·환자 모듈 인자로 받기 | 백엔드 |
| `worker/nvworker/orthanc.py` | 원본 헤더 조회 (`/instances/{id}/tags?short`) | 통신 |
| `worker/tests/{test_relink.py,concurrency/test_relink_concurrency.py}` | TST-DEID-004~005 | 시험 |
| `web/src/features/viewer/RelinkChecks.tsx · web/src/features/ops/RelinkAlert.tsx` | 검증 표시, 운영 경고 | 프론트 |
| `internal/results/job_detail.go` | 검증 4항목(불린) 제공 | 백엔드 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### relink.py

```python
def relink(job: JobRef, phi_conn, orthanc: OrthancClient) -> RelinkResult:
    '''가명 Study·Series·FoR·SOP UID를 원본으로 복원하고 원본 첫 인스턴스 헤더에서 환자 모듈을 메모리로 읽는다.
    호출: stages/export.py (EXPORT 단계, 트랜잭션 밖).
    좌표: 해당 없음.  오류: NvError('E_RELINK', retryable=False).'''
```

**4중 검증** (하나라도 실패 → `E_RELINK`):

| 검사 | 비교 |
|---|---|
| ① Study UID | 결과의 StudyInstanceUID == `nv_relink(job의 가명 Study UID)` == ainode 원본 시리즈의 StudyInstanceUID |
| ② 참조 시리즈 | 결과가 참조하는 SeriesInstanceUID가 ainode에 존재 |
| ③ 프레임 수 | SEG 프레임이 참조하는 원본 인스턴스 수 = 원본 슬라이스 수 (빈 프레임 생략 시 참조 SOP 집합 ⊆ 원본 집합) |
| ④ 환자 ID 해시 | sha256(결과 PatientID) == sha256(원본 PatientID) — 비교는 해시로, 값은 로그 금지 |

- 검증 결과는 `job_event.detail.relink = {study:true, series:true, frames:true, patient:true}` (불린만).
- 환자 모듈 값은 결과 DICOM을 쓰는 순간까지만 메모리에 두고, 파일은 `work/{job_id}/out/`에만 쓴 뒤 전송 성공 시 삭제.
- `relink.py`와 `deid/` 밖에서 `nv_relink`를 부르면 시험이 실패하도록 `rg` 기반 검사를 `scripts/check_phi_logging.py`에 추가.

### 동시성 시험

- TST-DEID-004: 가짜 환자 A·B를 동시에 업로드 → 결과마다 StudyUID·PatientID가 각자 원본과 일치.
- TST-DEID-005: 서로 다른 가짜 환자 100건을 무작위 순서로, worker 2개 → 연결 오류 0, 불변식 4 통과.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w05/W05-02-uid-relink.md`
- `- 요구사항: REQ-DEID-002 / HAZ-04 / TST-DEID-004~005` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/deid/uidmap.py` (W05-01)
  - `db/migrations/0007_deid.up.sql` (W05-01)
  - `worker/nvworker/dicomout/seg.py` (W02-02)
  - `worker/nvworker/dicomout/status_sr.py` (W04-02)
  - `worker/nvworker/runner.py` (W02-02)
- 후속 작업(W06-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- E_RELINK 자동 복구 (사람이 판단)
- 결과 수정 재전송 (V1)

## 수용 기준

- [ ] TST-DEID-004 두 환자 동시 처리 → 결과 연결 정확
- [ ] TST-DEID-005 worker 2개 × 100건 무작위 → 연결 오류 0
- [ ] `uid_map`을 일부러 틀리게 → `E_RELINK`, pacs에 해당 작업 결과 0건 (SEG·SR·상태 SR 모두)
- [ ] pacs에서 결과가 원본 Study 아래에 붙어 보임 (W05-01 동안의 분리 해소)
- [ ] 로그·이벤트에 원본 UID·환자 ID 0건 (TST-DEID-002 다시 실행)
- [ ] 불변식 4 등록

## 확인 명령

```powershell
task lint test test-py test-web check-headers
task test-stack
task test-concurrency ROUNDS=100
```

## 주의할 점

- 검증 실패 메시지에 어느 값이 어떻게 달랐는지 적고 싶어진다 — 적지 않는다. 항목 이름만.
- 결정적 SOPInstanceUID(W04-01)는 가명이 아니라 원본 기준으로 다시 계산되는지 확인한다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(dicomout): 두 환자 동시·무작위 100건 연결 시험 추가
feat(dicomout): 원본 UID 재연결 4중 검증 추가
    └ 본문 끝: Refs: REQ-DEID-002, HAZ-04, TST-DEID-004~005
feat(worker): EXPORT 단계에 재연결 결과 적용
feat(web): 결과 연결 검증 표시와 운영 경고
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w05/W05-02-uid-relink.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w05-02-uid-relink
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W05-02] 원본 UID 재연결 슬라이스 ★ (4중 검증·전송 차단·동시 처리)"의 PR 본문 초안을 보여줘.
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
