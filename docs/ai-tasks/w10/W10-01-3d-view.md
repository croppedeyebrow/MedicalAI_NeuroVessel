<!--
파일: docs/ai-tasks/w10/W10-01-3d-view.md
목적: [W10-01] 3D 혈관 보기 슬라이스 (마스크→메시·공통 3D 뷰어 twin-viewer·2D 위치 동기화) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w10/README.md — 10주차 개요
  - docs/ai-tasks/w09/W09-02-monitoring.md — 선행 작업
  - docs/ai-tasks/w10/W10-02-regulatory-trace.md — 후속 작업
  - 요구사항: 없음 (보조 시각화) / HAZ-05 / TST-VIEW-003~005
-->

# [W10-01] 3D 혈관 보기 슬라이스 (마스크→메시·공통 3D 뷰어 twin-viewer·2D 위치 동기화)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w10-01-3d-view` (최신 `master`에서 생성) |
| 주차 | 10주차 — 3D 보기·규제·사이버보안·릴리스 ✚ |
| 계획 시간 | 6h |
| 선행 작업 (master 병합 필요) | [W09-02](../w09/W09-02-monitoring.md) `feat/w09-02-monitoring` |
| 요구사항 / 위험 / 시험 | 없음 (보조 시각화) / HAZ-05 / TST-VIEW-003~005 |

## 목표

혈관 마스크를 메시로 바꿔 **공통 3D 뷰어 패키지(twin-viewer)** 위에 표시하고, 후보 위치(통과·제외)를 구로 보여 주며, 3D에서 누르면 2D 뷰어가 그 위치로 간다. 공통 원칙 9장(상태는 백엔드, 색만으로 구분 금지, 30fps, WebGL 불가 시 2D)을 지킨다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0015_mesh`: `result_object.kind`에 `MESH` (`sop_instance_uid` NULL 허용) |
| 백엔드 | Python `stages/mesh.py`(마칭 큐브, LPS mm, 단순화), Go `GET /api/v1/jobs/{id}/mesh`(READER, 스트림) |
| 캐싱 | 브라우저 `['mesh', jobId]` 무한 (결과 불변) |
| 통신 | 메시 API (PACS로 보내지 않음) |
| 프론트 | twin-viewer 의존(있으면) 또는 `web/packages/twin-viewer` 최소판(없으면 — 패키지 경계로 분리), `features/three/{VesselView,useMesh,lpsToThree}`, 데이터→3D 대응표, fps 표시, WebGL 불가 감지 → 2D 안내 |
| 시험 | TST-VIEW-003(P4 메시 왼쪽), TST-VIEW-004(`lpsToThree`), TST-VIEW-005(WebGL 없음 → 2D 대체 렌더 Vitest), 메시 범위 |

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

판독 화면의 보조 시각화. 3D는 판단 근거가 아니라 위치 파악 도구다 (화면 문구로 명시).

## 와이어프레임 (UI/UX)

```
/viewer/:jobId  [2D] [3D]
┌ 3D 혈관 (보조 시각화 · 판독은 2D 원본으로) · 결과 시각 14:02 ───── 42 fps ┐
│            S                                                           │
│      R  ╲╱╲___◯①___╱    L       ◯① AI 후보   ◌a 제외 (글자 '제외')     │
│           ╲  ◯②   ◌a             클릭 → 2D 뷰어 해당 위치               │
│            I                    [초기 시점] [후보 숨기기] [제외 보기 ☐] │
└────────────────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
cd web; npm install three; npm install -D @types/three; cd ..
# 공통 twin-viewer 패키지가 있으면 그 설치 방법을 따른다 (패키지 README)
task dev
curl.exe -s -b "$env:TEMP\r.txt" -o mesh.bin localhost:8090/api/v1/jobs/42/mesh
```

## ERD

```mermaid
erDiagram
    job ||--o{ result_object : "결과 DICOM"
    result_object {
        bigint id PK
        bigint job_id FK
        text kind "SEG|SR|MESH"
        text sop_instance_uid
        text file_sha256
        timestamptz sent_at
        text send_status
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
```

이번 작업에서 **새로 만드는 테이블**: (없음 — `result_object.kind` 확장) (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0015_mesh.up.sql / .down.sql` | MESH 종류 | DB |
| `worker/nvworker/stages/mesh.py` | 마스크 → 메시 | 백엔드 |
| `worker/nvworker/pipeline.py` | EXPORT 뒤 MESH 단계(실패해도 작업 성공 — 경고만) | 백엔드 |
| `worker/tests/test_mesh.py` | TST-VIEW-003, 범위 | 시험 |
| `internal/results/mesh.go` | 메시 API | 백엔드 |
| `web/src/features/three/{VesselView.tsx,useMesh.ts,lpsToThree.ts,mapping.ts}` | 3D 화면, 데이터→3D 대응표 | 프론트 |
| `web/src/features/three/{lpsToThree.test.ts,VesselView.test.tsx}` | TST-VIEW-004~005 | 시험 |
| `web/src/features/viewer/ViewerPage.tsx` | [3D] 탭, 클릭 이동 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### twin-viewer 쓰는 방법

- 공통 원칙 9.3: twin-viewer는 ExoControlSim 또는 LineSim V2에서 먼저 만들어진다. NeuroVessel 착수 시점에 **있으면 의존성으로 쓰고**, 장면·카메라·조명·라벨·fps 표시는 패키지 것을 쓴다. NeuroVessel은 '메시 레이어'와 '후보 구 레이어'만 더한다.
- **없으면** `web/packages/twin-viewer/`에 최소판(장면·카메라·OrbitControls·라벨·fps)을 만들되, NeuroVessel 전용 코드(메시·후보)는 `features/three/`에 둬서 나중에 패키지만 떼어 갈 수 있게 한다. 어느 쪽을 택했는지 PR에 적는다.

### 메시·좌표

- 마칭 큐브(`step_size=2`) → `geometry.index_to_lps` → `mesh.bin`(float32 꼭짓점·uint32 면) + `mesh.json {vertex_count, face_count, bbox_lps, model, filter_version}`. 면 > 300k면 간격 2배.
- `lpsToThree`: L→+x, S→+y, P→−z 고정. 축 라벨은 함수로 계산.

### 데이터 → 3D 대응표 (`mapping.ts`, 공통 원칙 9.2-2)

| 데이터 | 3D 표현 | 라벨 |
|---|---|---|
| 혈관 메시 | 반투명 회색 면 | — |
| PASSED 후보 | 주황 구 (지름 = 추정 지름, 최소 2mm) | 번호 |
| EXCLUDED 후보 | '제외 보기' 켰을 때만 회색 와이어 구 | 'a·b…' + '제외' |
| 확정·기각 (W08-02) | 확정 파랑·기각 회색 점선 | '✔'·'✕' 글자 |

- 3D에서 상태를 바꾸지 않는다 (검토는 2D 패널에서만, 공통 원칙 9.2-1).
- 성능: 노트북 내장 그래픽 30fps 목표, fps 표시. 측정값을 PR에.
- WebGL 불가 → '3D를 표시할 수 없습니다 — 2D 화면을 사용하세요' + 2D 탭으로 이동 버튼 (9.2-7).

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w10/W10-01-3d-view.md`
- `- 요구사항: 없음 (보조 시각화) / HAZ-05 / TST-VIEW-003~005` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `worker/nvworker/geometry.py` (W02-01)
  - `worker/nvworker/stages/segment.py` (W06-02)
  - `web/src/features/viewer/ViewerPage.tsx` (W03-01)
  - `web/src/features/viewer/CandidatePanel.tsx` (W07-02)
  - `internal/results/candidates.go` (W07-01)
- 후속 작업(W10-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 3D에서 측정·검토
- 메시 DICOM 전송 (V1)
- C++ 가속 (V1)
- twin-viewer 전체 기능(glTF·URDF·재생 시간 축) — 다른 프로젝트 몫

## 수용 기준

- [ ] TST-VIEW-003 P4 메시 구 영역 꼭짓점 평균 x > 0
- [ ] TST-VIEW-004 `lpsToThree` 6방향 라벨
- [ ] TST-VIEW-005 WebGL 없음 → 2D 안내 렌더
- [ ] 메시 꼭짓점 전부 볼륨 LPS 범위 안, 메시 실패해도 `RESULT_SENT`
- [ ] 화면: 3D 후보 클릭 → 2D 이동, 제외 후보는 켤 때만·'제외' 글자, '보조 시각화' 문구·결과 시각·fps 표시
- [ ] twin-viewer 사용 방식(의존 / 최소판)을 PR에 기록

## 확인 명령

```powershell
task gen lint test test-py test-web check-headers
```

## 주의할 점

- three 판과 `@types/three` 판을 맞춘다 (twin-viewer가 있으면 그 판을 따른다).
- 메시 파일은 수십 MB — 스트림으로 한 번만 받는다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(pipeline): 메시 좌우·범위 시험 추가
feat(db): 0015 MESH 결과 종류
feat(pipeline): 혈관 메시 생성
    └ 본문 끝: Refs: HAZ-05, TST-VIEW-003
feat(results): 메시 API
feat(web): twin-viewer 위 3D 혈관·후보 레이어와 2D 연동
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w10/W10-01-3d-view.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w10-01-3d-view
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W10-01] 3D 혈관 보기 슬라이스 (마스크→메시·공통 3D 뷰어 twin-viewer·2D 위치 동기화)"의 PR 본문 초안을 보여줘.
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
