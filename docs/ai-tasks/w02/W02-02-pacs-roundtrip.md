<!--
파일: docs/ai-tasks/w02/W02-02-pacs-roundtrip.md
목적: [W02-02] PACS 왕복 슬라이스 (Lua 전달·변경 감시·수신·참조 마스크 SEG 반환·실시간 판독 목록) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w02/README.md — 2주차 개요
  - docs/ai-tasks/w02/W02-01-geometry-phantom.md — 선행 작업
  - docs/ai-tasks/w03/W03-01-viewer.md — 후속 작업
  - 요구사항: REQ-ING-001, REQ-SEG-001 / HAZ-04(부분), HAZ-12 / TST-ING-001~002, TST-OUT-001
-->

# [W02-02] PACS 왕복 슬라이스 (Lua 전달·변경 감시·수신·참조 마스크 SEG 반환·실시간 판독 목록)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w02-02-pacs-roundtrip` (최신 `master`에서 생성) |
| 주차 | 2주차 — 좌표·팬텀·PACS 왕복 |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W02-01](../w02/W02-01-geometry-phantom.md) `feat/w02-01-geometry-phantom` |
| 요구사항 / 위험 / 시험 | REQ-ING-001, REQ-SEG-001 / HAZ-04(부분), HAZ-12 / TST-ING-001~002, TST-OUT-001 |

## 목표

모델 없이 **PACS → AI 노드 → gateway → worker → PACS** 왕복을 먼저 완성한다. 공개 데이터·팬텀의 정답 마스크를 결과인 척 DICOM SEG로 만들어 돌려보내고, 판독 목록에 새 검사와 결과 도착이 새로고침 없이 나타난다. 모델이 생기면 마스크 출처만 바꾸면 되도록 인터페이스를 고정하는 것이 핵심.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0003_ingest`: `gateway_cursor`, `study`, `series`, `job`(기본 컬럼), `result_object` |
| 백엔드 | Go: `gateway` 명령(`Watcher`·`Ingest`), `results.Service.Worklist`, `GET /api/v1/worklist` · Python: `runner.py`(단순 SKIP LOCKED, 임대 없음 — W04-01에서 확장), 단계 `refmask`(참조 마스크 로드), `dicomout/seg.py`, `send.py` |
| 캐싱 | 없음 — 목록은 매번 DB (DICOMweb 캐시는 W03-01) |
| 통신 | pacs Lua `OnStableStudy` → NVAI C-STORE, ainode `/changes` 폴링, `/series/{id}/archive`, 결과 업로드 → `/modalities/PACS/store`, 이벤트 `study.received`·`job.changed`, `NOTIFY nv_jobs` |
| 프론트 | `features/worklist/WorklistPage`(검사·도착 시각·작업 상태·결과 도착), `components/JobStateBadge` |
| 시험 | TST-ING-001(10개 시리즈 누락·중복 0), TST-ING-002(gateway 재시작), TST-OUT-001(SEG 재읽기·프레임 수), stack e2e 왕복 |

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
    class PACS,OUT,SEND,READ hl
```

흐름의 양 끝(PACS 저장 → … → PACS 반환 → 판독 목록)을 먼저 잇는다. 가운데 분석 단계는 '참조 마스크'로 대신한다.

## 와이어프레임 (UI/UX)

```
/worklist  (판독 목록)
┌ 판독 목록 ───────────────────────────── 필터: 상태 [전체▾]  오늘만 [✓] ┐
├──────────┬────────┬──────────┬───────────────┬───────────┬─────────────┤
│ 검사      │ 영상    │ 도착      │ AI 상태        │ 결과       │ 검토         │
│ #12 ✦    │ MR TOF │ 방금      │ ◐ 분석 중      │ —         │ —           │ ← SSE로 새 행
│ #11      │ MR TOF │ 2분 전    │ ● 결과 도착     │ SEG 1     │ —           │
└──────────┴────────┴──────────┴───────────────┴───────────┴─────────────┘
(검사 번호는 내부 ID. 환자 이름은 저장하지 않으므로 표시하지 않는다)
```

## 개발자 흐름 (DX)

```powershell
task stack-up; go run ./cmd/neurovessel migrate up
task dev                                   # serve + gateway + worker + web
worker/.venv/Scripts/python -m tools.upload C:/nv-data/dicom/P3 --to pacs
# 10초 안에 판독 목록에 #n 등장 → '결과 도착'
curl.exe -s -u nv:nv localhost:8042/studies | jq length     # pacs: 원본 + SEG
task psql -- -c "select id,state,outcome from job order by id desc limit 5"
```

## ERD

```mermaid
erDiagram
    study ||--|{ series : "시리즈"
    series ||--o{ job : "분석 작업"
    job ||--o{ result_object : "결과 DICOM"
    gateway_cursor {
        text source PK "ainode"
        bigint last_seq
        timestamptz updated_at
    }
    study {
        bigint id PK
        text pseudo_uid UK "W05-01 전까지는 원본 UID"
        text modalities
        int date_shift_days
        timestamptz received_at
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

이번 작업에서 **새로 만드는 테이블**: `gateway_cursor`, `study`, `series`, `job`(기본), `result_object` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `deploy/orthanc/pacs-forward.lua` | `OnStableStudy`: Modality MR·CT 시리즈만 NVAI로 전달 | 통신 |
| `deploy/orthanc/pacs.json` | Lua 스크립트 등록 | 통신 |
| `db/migrations/0003_ingest.up.sql / .down.sql` | 수신·작업·결과 테이블 | DB |
| `db/queries/{ingest.sql,results.sql}` | 커서, 검사·시리즈·작업 생성, 판독 목록 | DB |
| `cmd/neurovessel/gateway.go` | gateway 하위 명령 | 백엔드 |
| `internal/gateway/{watcher.go,ingest.go,archive.go}` | 변경 감시, 수신 트랜잭션, 내려받기(트랜잭션 밖) | 백엔드·통신 |
| `internal/pacs/{changes.go,series.go}` | `/changes`, 시리즈 태그·archive | 통신 |
| `internal/results/{service.go,handlers.go}` | 판독 목록 API | 백엔드 |
| `worker/nvworker/{runner.py,send.py,orthanc.py}` | 작업 가져오기·단계 실행, Orthanc 업로드·C-STORE | 백엔드·통신 |
| `worker/nvworker/stages/{__init__.py,refmask.py,export.py}` | 참조 마스크 단계 (W06-02에서 제거), 결과 DICOM 생성 단계 | 백엔드 |
| `worker/nvworker/dicomout/{__init__.py,seg.py}` | highdicom SEG 생성 | 백엔드 |
| `worker/nvworker/sql/{jobs.sql,results.sql}` | 작업 가져오기·결과 기록 | DB |
| `worker/tests/{test_seg.py,test_roundtrip_stack.py}` | TST-OUT-001, e2e | 시험 |
| `internal/gateway/ingest_test.go · watcher_stack_test.go` | TST-ING-001~002 | 시험 |
| `web/src/features/worklist/{WorklistPage.tsx,api.ts}` | 판독 목록 | 프론트 |
| `web/src/components/JobStateBadge.tsx` | 상태 배지 | 프론트 |
| `web/src/lib/{queryKeys.ts,eventInvalidation.ts}` | `['worklist']` ← `study.received`·`job.changed` | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### pacs Lua (실제 PACS 자동 라우팅 모사, 1차 거친 필터)

```lua
-- 파일: deploy/orthanc/pacs-forward.lua  (헤더 전체는 6장 형식)
function OnStableStudy(studyId, tags, metadata)
  for _, s in pairs(ParseJson(RestApiGet('/studies/' .. studyId .. '/series'))) do
    local m = s['MainDicomTags']['Modality']
    if m == 'MR' or m == 'CT' then
      RestApiPost('/modalities/NVAI/store', s['ID'])
    end
  end
end
```

결과(SEG·SR, Modality `SEG`·`SR`)는 전달하지 않는다 → 무한 왕복 방지.

### gateway

1. `Watcher`: 2초마다 ainode `GET /changes?since={last_seq}&limit=100`. `StableSeries`만 처리. 처리 후 같은 트랜잭션에서 `gateway_cursor.last_seq` 갱신 → 재시작해도 빠짐·중복 없음.
2. `Ingest` 트랜잭션 1: `study`·`series` UPSERT(같은 SeriesInstanceUID면 기존 행), `job` INSERT `RECEIVED`, `study.received`·`job.changed` 발행.
3. **트랜잭션 밖**: `/series/{id}/archive` → `C:/nv-run/quarantine/{job_id}/`에 풀기, 파일 해시.
4. 트랜잭션 2: `series.files_sha256`, `job` → `QUEUED`, `job.changed`, `pg_notify('nv_jobs', job_id)`.
5. 내려받기 실패: 3회 재시도(1·2·4초) 후 `FAILED_FINAL`(`E_IO_TRANSIENT`) — 큐 재시도 체계는 W04-01.
- 라우팅 판정은 아직 없다 (W03-02). 지금은 MR·CT면 전부 `QUEUED`.

### worker (W04-01 전까지의 단순판)

- `SELECT … FROM job WHERE state='QUEUED' ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 1` → `RUNNING` (임대·하트비트 없음).
- 단계: `refmask`(원본 SeriesInstanceUID 해시로 `C:/nv-data/refmask/…` 찾기, 없으면 `FAILED_FINAL E_QC_VESSEL`) → `export`(SEG) → `send`.
- `send`(트랜잭션 밖): ainode `POST /instances` → `POST /modalities/PACS/store {"Resources":[id],"Synchronous":true}` → 200 확인 → 트랜잭션: `result_object.sent_at`, `RESULT_SENT`, `outcome=NO_CANDIDATES`(지금은 검출이 없으므로), `job.changed`.

### SEG (상세설계 14.1)

- `highdicom.seg.Segmentation`, `segmentation_type=BINARY`, 원본 인스턴스를 IPP 순으로 정렬해 `source_images`로.
- 마스크는 **원본 볼륨 격자에 최근접 재표본한 뒤** 프레임 배열로 (geometry.py). 빈 프레임은 생략(`omit_empty_frames=True`).
- 세그먼트 1: 이름 `Vessel`, 알고리즘 종류 `AUTOMATIC`, 알고리즘 이름 `NeuroVessel`·버전 `SW+모델`(지금은 `refmask`). 코드값(범주·종류)은 DICOM CID 7150/7151에서 고르고 근거를 주석으로.
- `SeriesNumber=9001`, `Manufacturer="DataGrizzly"`, `ManufacturerModelName="NeuroVessel"`, `SoftwareVersions` 채움.
- **W05-02 전까지는 원본 UID를 그대로 쓴다** (비식별·재연결 경로가 아직 없음). `seg.py`의 함수는 `source_images`와 `referenced_uids`를 인자로 받게 만들어 W05-02에서 바꿔 끼운다.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w02/W02-02-pacs-roundtrip.md`
- `- 요구사항: REQ-ING-001, REQ-SEG-001 / HAZ-04(부분), HAZ-12 / TST-ING-001~002, TST-OUT-001` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/geometry.py` (W02-01)
  - `tools/upload/upload.py` (W02-01)
  - `tools/nifti2dcm/convert.py` (W02-01)
  - `internal/platform/bus/publish.go` (W01-02)
  - `worker/nvworker/events.py` (W01-02)
  - `internal/pacs/client.go` (W01-02)
  - `web/src/lib/sse.ts` (W01-02)
- 후속 작업(W03-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 라우팅 규칙 (W03-02)
- 임대·재시도·운영 화면 (W04-01)
- 비식별·UID 가명화 (W05-01·W05-02)
- 실제 모델 (W06-02)
- DICOMweb 뷰어 (W03-01)

## 수용 기준

- [ ] TST-ING-001 팬텀 10개 시리즈 업로드 → 작업 10개, 누락·중복 0
- [ ] TST-ING-002 업로드 도중 gateway 강제 종료·재시작 → 누락·중복 0
- [ ] TST-OUT-001 SEG를 pydicom·highdicom으로 다시 읽어 오류 0, 프레임이 원본 슬라이스 위치와 일치
- [ ] pacs에서 원본 Study에 SEG 시리즈가 붙어 있음 (같은 StudyInstanceUID)
- [ ] SEG·SR가 다시 ainode로 전달되지 않음 (Lua 필터)
- [ ] 화면: 업로드 후 10초 안에 판독 목록에 새 행, 결과 도착까지 새로고침 없이 갱신
- [ ] 다운로드 중 DB 트랜잭션이 열려 있지 않음 (코드 리뷰 + 시험: 다운로드를 느리게 해도 다른 작업 생성이 막히지 않음)

## 확인 명령

```powershell
task stack-up
task gen lint test test-py test-web check-headers
task test-stack
task dev   # 업로드 → 판독 목록 실시간 확인, 3D Slicer로 SEG 겹쳐 보기(선택)
```

## 주의할 점

- `/changes`는 `Done` 플래그와 `Last`를 같이 본다. `Done=false`면 바로 다음 페이지를 요청한다.
- Orthanc `archive`는 zip 안 파일 이름이 보장되지 않는다. 파일을 SOPInstanceUID가 아닌 **짧은 해시 이름**으로 저장 (윈도우 경로 길이).
- SEG 원본 정렬이 틀리면 뷰어에서 마스크가 위아래로 뒤집힌다. P4 팬텀으로 꼭 확인한다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(gateway): 수신 누락·중복·재시작 시험 추가
feat(deploy): pacs 자동 전달 Lua
feat(db): 0003_ingest 수신·작업·결과 테이블
feat(gateway): 변경 감시·수신·시리즈 내려받기
test(dicomout): 참조 마스크 SEG 재읽기 시험 추가
feat(dicomout): highdicom SEG 생성
feat(worker): 단순 작업 실행기와 결과 전송
feat(results): 판독 목록 API
feat(web): 실시간 판독 목록
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w02/W02-02-pacs-roundtrip.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w02-02-pacs-roundtrip
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W02-02] PACS 왕복 슬라이스 (Lua 전달·변경 감시·수신·참조 마스크 SEG 반환·실시간 판독 목록)"의 PR 본문 초안을 보여줘.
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
