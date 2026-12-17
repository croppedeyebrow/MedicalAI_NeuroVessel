<!--
파일: docs/ai-tasks/w05/W05-01-deid.md
목적: [W05-01] 비식별 슬라이스 (프로필·가명 UID·phi 스키마·격리 폴더 정리·가짜 식별 정보 시험) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w05/README.md — 5주차 개요
  - docs/ai-tasks/w04/W04-02-status-sr.md — 선행 작업
  - docs/ai-tasks/w05/W05-02-uid-relink.md — 후속 작업
  - 요구사항: REQ-DEID-001 / HAZ-08 / TST-DEID-001~003
-->

# [W05-01] 비식별 슬라이스 (프로필·가명 UID·phi 스키마·격리 폴더 정리·가짜 식별 정보 시험)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w05-01-deid` (최신 `master`에서 생성) |
| 주차 | 5주차 — 비식별·원본 연결 ★ |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W04-02](../w04/W04-02-status-sr.md) `feat/w04-02-status-sr` |
| 요구사항 / 위험 / 시험 | REQ-DEID-001 / HAZ-08 / TST-DEID-001~003 |

## 목표

수신 즉시 분석용 사본을 비식별하고, 원본 UID와 가명 UID의 연결은 `phi` 스키마에만 암호화해 둔다. **가짜 식별 정보가 든 DICOM 20종을 흘려도 결과 파일·DB·로그·이벤트 어디에도 식별 문자열이 0건**임을 증명한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0007_deid`: `CREATE SCHEMA phi`, `phi.uid_map`(pgcrypto 암호화), 역할 `nv_phi`(phi 전용)·`nv_app`(phi 접근 없음), `study.date_shift_days`, 함수 `nv_relink(pseudo_uid)`(SECURITY DEFINER, nv_phi만 실행) |
| 백엔드 | Python `deid/profile.py`(상세설계 15.2 표), `deid/uidmap.py`(nv_phi 연결로만), 단계 `stages/deid.py`(격리→작업 폴더 비식별 사본, 격리 원본 삭제), `BurnedInAnnotation=YES` → `E_DICOM_PHI` · Go: gateway 정리 작업(`RESULT_SENT` 후 ainode 원본 시리즈 삭제, 24시간 넘은 격리 폴더 삭제) |
| 캐싱 | 없음 — 식별 정보는 어떤 캐시에도 넣지 않는다 (시험으로 확인) |
| 통신 | ainode `DELETE /series/{id}` (정리), 이후 모든 단계는 가명 UID만 |
| 프론트 | 작업 상세의 비식별 요약 칸 (숫자만) |
| 시험 | TST-DEID-001(결과 파일), TST-DEID-002(DB 전체 덤프·로그·outbox·SSE 녹취), TST-DEID-003(사설 태그·시퀀스 안 이름·설명 문구 속 이름·날짜 형식들), `nv_app` 역할로 phi 읽기 → 권한 오류, 불변식 3 |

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
    class DEID hl
```

수신 직후 첫 단계. 여기서 새면 이후 어디서든 샌다 (HAZ-08).

## 와이어프레임 (UI/UX)

```
/viewer/:jobId 오른쪽 '작업 정보' 칸
┌ 작업 #42 ───────────────────────────┐
│ 비식별: 완료                         │
│  · 제거·비운 태그 27개               │
│  · 사설 태그 삭제 14개               │
│  · 날짜 이동: 적용 (값은 표시 안 함) │
│  · 화면 글자 표시: 없음              │
└─────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
worker/.venv/Scripts/python -m tools.fakephi --out C:/nv-data/dicom/fakephi   # 20종
worker/.venv/Scripts/python -m tools.upload C:/nv-data/dicom/fakephi --to pacs
task test-py -- -k deid
task psql -- -c "set role nv_app; select * from phi.uid_map limit 1"     # permission denied
```

## ERD

```mermaid
erDiagram
    study ||--|{ series : "시리즈"
    study ||--o{ uid_map : "가명 연결 (phi)"
    study {
        bigint id PK
        text pseudo_uid UK "W05-01 전까지는 원본 UID"
        text modalities
        int date_shift_days
        timestamptz received_at
    }
    uid_map {
        text pseudo_uid PK "schema phi"
        bytea original_uid_enc
        text original_sha256
        text level "STUDY|SERIES|INSTANCE|FOR"
        timestamptz expires_at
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

이번 작업에서 **새로 만드는 테이블**: `phi.uid_map` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0007_deid.up.sql / .down.sql` | phi 스키마·역할·암호화·`nv_relink` | DB |
| `worker/nvworker/deid/{__init__.py,profile.py,uidmap.py,report.py}` | 태그 처리 표, 가명 UID, 처리 요약 | 백엔드 |
| `worker/nvworker/stages/deid.py` | DEID 단계 | 백엔드 |
| `worker/nvworker/sql/deid.sql` | uid_map INSERT (nv_phi 연결) | DB |
| `worker/nvworker/config.py` | `NV_PHI_DB_URL`, `NV_PHI_KEY` (암호화 키, `.env`만) | 백엔드 |
| `internal/gateway/cleanup.go` | ainode 원본·격리 폴더 정리 | 백엔드·통신 |
| `tools/fakephi/{__init__.py,make.py,fake_values.py}` | 가짜 식별 DICOM 20종 | 시험 |
| `worker/tests/{test_deid_profile.py,test_deid_leak_stack.py}` | TST-DEID-001~003 | 시험 |
| `web/src/features/viewer/JobInfoPanel.tsx` | 비식별 요약 | 프론트 |
| `docs/NeuroVessel/deid-profile.md` | 태그 처리 표 (상세설계 15.2를 구현 기준으로) | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 프로필 (상세설계 15.2, PS3.15 부록 E 기본 + 날짜 이동·설명 정리 옵션)

| 태그 | 처리 |
|---|---|
| PatientName, PatientID, OtherPatientIDs(+Sequence) | 빈 값 / 가명 `NV-{study_id}` |
| PatientBirthDate | 삭제 (PatientAge만 유지) |
| 날짜·시각 (Study/Series/Acquisition/Content) | 검사별 무작위 이동 ±(30~365일), 같은 검사 안 같은 값 |
| InstitutionName/Address, ReferringPhysicianName, OperatorsName, PerformingPhysicianName | 삭제 |
| AccessionNumber | HMAC-SHA256(키, 값) 앞 16자 |
| Study/Series/SOP/FrameOfReference UID, 참조 UID 전부 | 가명 `2.25.{…}` + `uid_map` |
| 사설 태그 | 전부 삭제 (허용 목록 없음 — MVP) |
| SeriesDescription, ProtocolName, StudyDescription | 허용 단어(`tof mra angio 3d head brain cta` 등) 외 토큰 제거 |
| 시퀀스 안 태그 | 재귀 적용 |
| BurnedInAnnotation=YES | `E_DICOM_PHI` (분석 거부 → 실패 SR) |

- 처리 후 `deid/report.py`가 **개수만** 집계 → `job_event.detail.deid`.
- 같은 원본 UID는 같은 가명 UID (검사 내 일관성). `uid_map.original_sha256`으로 찾는다.

### phi 스키마

- `original_uid_enc = pgp_sym_encrypt(원본, 키)`. 키는 `NV_PHI_KEY` 환경변수, 저장소·로그 금지.
- 보존 기한 `expires_at = 결과 전송 + 30일`, gateway 정리 작업이 만료 행 삭제.
- `nv_relink(pseudo_uid) RETURNS text` — SECURITY DEFINER, `nv_phi`만 EXECUTE. W05-02가 쓴다.

### 격리·작업 폴더

- 격리 원본(`quarantine/{job_id}`)은 DEID 성공 트랜잭션 커밋 **후** 삭제. 삭제 실패(윈도우 파일 잠금)는 정리 작업이 재시도.
- 이후 단계는 `work/{job_id}/deid/`만 읽는다. 격리 폴더 경로를 다른 단계가 열면 예외 (시험).

### 누수 시험 (TST-DEID-002)

1. fakephi 20종 업로드 → 전부 `RESULT_SENT`까지.
2. 수집: `work/` 결과 파일 전부(pydicom으로 모든 태그 값 문자열화), `pg_dump --schema=public`, 서버·worker 로그 파일, `event_outbox`, 같은 시간 SSE 녹취(`curl -N` 출력).
3. 가짜 값 목록(`fake_values.py`)의 각 문자열을 대소문자 무시로 검색 → **0건**.
4. `phi` 스키마는 덤프에서 제외되어야 하고, 포함하면 원본 UID만 암호문으로 있어야 한다.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w05/W05-01-deid.md`
- `- 요구사항: REQ-DEID-001 / HAZ-08 / TST-DEID-001~003` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/runner.py` (W02-02)
  - `worker/nvworker/stages/refmask.py` (W02-02)
  - `worker/nvworker/log.py` (W01-02)
  - `internal/gateway/ingest.go` (W02-02)
  - `tools/nifti2dcm/convert.py` (W02-01)
  - `web/src/features/viewer/ViewerPage.tsx` (W03-01)
- 후속 작업(W05-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 결과 DICOM의 원본 UID 재연결 (W05-02 — 이번 작업 동안 결과 전송은 잠시 가명 UID로 나가므로 **pacs에서 원본 Study와 분리되어 보인다**. W05-02에서 바로 고친다)
- 화면 글자 OCR (범위 밖)
- 사설 태그 허용 목록 (V1)

## 수용 기준

- [ ] TST-DEID-001 결과 파일 전 태그에 가짜 값 0건
- [ ] TST-DEID-002 DB 덤프·로그·outbox·SSE 녹취 가짜 값 0건 (stack)
- [ ] TST-DEID-003 사설 태그 0개, 시퀀스 안 이름 제거, 설명 문구 속 이름 제거, 날짜 일관 이동
- [ ] `BurnedInAnnotation=YES` → 실패 SR
- [ ] `nv_app` 역할로 `phi.uid_map` 읽기 → permission denied
- [ ] 결과 전송 후 ainode에 원본 시리즈 없음, 24시간 넘은 격리 폴더 없음
- [ ] 불변식 3 등록

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
task test-stack
```

## 주의할 점

- W05-01과 W05-02는 같은 주에 연달아 병합한다. W05-01만 병합된 상태로 데모하지 않는다 (결과가 원본 Study에 안 붙음).
- 가짜 식별 값에 한글 이름·`^` 구분자(DICOM PN 형식)·공백 변형을 넣는다.
- `NV_PHI_KEY`가 없으면 worker가 시작하지 않는다 (기본값 금지).

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(deid): 태그 처리 표·누수 0건 시험 추가
feat(db): 0007 phi 스키마·역할·암호화 연결 표
feat(deid): 비식별 프로필과 가명 UID
    └ 본문 끝: Refs: REQ-DEID-001, HAZ-08, TST-DEID-001~003
feat(worker): DEID 단계와 격리 원본 삭제
feat(gateway): ainode 원본·격리 폴더 정리
feat(tools): 가짜 식별 정보 DICOM 20종
feat(web): 비식별 요약 표시
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w05/W05-01-deid.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w05-01-deid
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W05-01] 비식별 슬라이스 (프로필·가명 UID·phi 스키마·격리 폴더 정리·가짜 식별 정보 시험)"의 PR 본문 초안을 보여줘.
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
