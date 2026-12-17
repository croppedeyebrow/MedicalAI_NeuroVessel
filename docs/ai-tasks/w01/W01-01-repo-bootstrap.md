<!--
파일: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
목적: [W01-01] 저장소 부트스트랩·개발 스택·헤더 주석 검사 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w01/README.md — 1주차 개요
  - docs/ai-tasks/w01/W01-02-system-status.md — 후속 작업
  - 요구사항: 없음 (기반 코드)
-->

# [W01-01] 저장소 부트스트랩·개발 스택·헤더 주석 검사

| 항목 | 내용 |
|---|---|
| 브랜치 | `chore/w01-01-repo-bootstrap` (최신 `master`에서 생성) |
| 주차 | 1주차 — 기반 슬라이스: 부트스트랩·시스템 상태·로그인 |
| 계획 시간 | 3h |
| 선행 작업 (master 병합 필요) | 없음 |
| 요구사항 / 위험 / 시험 | 없음 (기반 코드) |

## 목표

`00-초기설정-명령.md`를 실행해 Go·Python·프론트·DB·Orthanc 2대·CI가 모두 도는 빈 저장소를 만들고, 헤더 주석 검사기와 식별 정보 출력 검사기를 CI에 붙인다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `deploy/compose.dev.yml`의 `db`(55433), `sqlc.yaml` (마이그레이션은 W01-02) |
| 백엔드 | `cmd/neurovessel/main.go` 하위 명령 분기(help만 동작), `worker/nvworker/__main__.py` (`--help`만), `worker/pyproject.toml` |
| 캐싱 | 없음 — 기반 작업 |
| 통신 | Orthanc `pacs`·`ainode` 컨테이너, 서로를 `DicomModalities`로 등록(C-ECHO 양방향), DICOMweb 플러그인 켬, Vite 프록시 `/api`·`/dicomweb → :8090` |
| 프론트 | Vite+React+TS 생성, `web/src/{lib,components,features,app}` 폴더, 빈 App |
| 시험 | Go 빈 시험, Vitest 샘플 1개, `scripts/test_check_headers.py`, `scripts/test_check_phi_logging.py`, `worker/tests/test_stack_echo.py`(stack 마커: C-ECHO 양방향) |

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

기반 작업 — 흐름 위의 단계는 아직 없다. `PACS 저장`과 `AI 노드`가 서로 DICOM으로 통신할 수 있는 상태만 만든다.

## 와이어프레임 (UI/UX)

```
(화면 없음 — 빈 Vite 앱)
┌──────────────────────────────┐
│ NeuroVessel                  │
│ (W01-02에서 상태 표시줄 추가) │
└──────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
# 처음 한 번
cat docs/ai-tasks/00-초기설정-명령.md      # 0~10단계 실행
task stack-up
task lint test test-py test-web check-headers
go run ./cmd/neurovessel help
worker/.venv/Scripts/python -m nvworker --help
start http://localhost:8042                 # Orthanc Explorer (pacs), 계정 nv/nv
```

## ERD

이번 작업은 DB 테이블을 만들거나 바꾸지 않는다. 전체 ERD는 [01-아키텍처 5장](../01-아키텍처.md).

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `go.mod / go.sum` | Go 모듈 (ORM 의존성 없음) | 백엔드 |
| `cmd/neurovessel/main.go` | 하위 명령 분기: serve·gateway·migrate·seed·models·help | 백엔드 |
| `Taskfile.yml` | 개발 명령 모음 (CLAUDE.md 명령 표 전부, 아직 없는 대상은 '(W.. 이후)' 설명) | DX |
| `sqlc.yaml` | SQL → Go 생성 설정 (Docker 이미지로 실행) | DB |
| `deploy/compose.dev.yml` | `db`·`pacs`·`ainode` 세 서비스, 이름 있는 볼륨, healthcheck | DB·통신 |
| `deploy/orthanc/pacs.json` | AET `PACS`, 모달리티 `NVAI`, DICOMweb, 개발 계정 | 통신 |
| `deploy/orthanc/ainode.json` | AET `NVAI`, 모달리티 `PACS`, DICOMweb 끔, 개발 계정 | 통신 |
| `deploy/orthanc/README.md` | 설정 설명, `_meta` 키 처리 방식 | DX |
| `.env.example` | 환경변수 예시 (00-초기설정-명령 8장) | DX |
| `.golangci.yml / .editorconfig` | 린트·편집기 규칙 | DX |
| `.github/workflows/ci.yml` | go·python·web·headers·stack 5개 job (ubuntu-latest) | DX |
| `.github/pull_request_template.md` | PR 형식 (문서 폴더 `github/`에서 복사) | DX |
| `scripts/check_headers.py` | 헤더 주석 검사기 (공통 개발 규칙의 검사기 + NeuroVessel 규칙 추가) | DX |
| `scripts/test_check_headers.py` | 검사기 시험 | 시험 |
| `scripts/check_phi_logging.py` | 로그 호출에 식별 태그 이름이 들어가면 실패 | DX |
| `scripts/test_check_phi_logging.py` | 검사기 시험 | 시험 |
| `worker/pyproject.toml / worker/requirements.txt` | 패키지 `nvworker`, ruff·pytest 설정, 고정 의존성 | 백엔드 |
| `worker/nvworker/__init__.py / __main__.py` | `python -m nvworker --help` | 백엔드 |
| `worker/tests/test_stack_echo.py` | pacs↔ainode C-ECHO (stack 마커) | 시험 |
| `web/vite.config.ts / web/src/App.tsx / web/src/App.test.tsx` | 프록시·Vitest, 빈 앱, 샘플 시험 | 프론트 |
| `README.md · CLAUDE.md · docs/**` | 소개, AI 안내, 지시문서·기획서 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 실행 순서

`00-초기설정-명령.md`를 순서대로 실행한다. **1단계 레포 연결(클론·첫 push·master 보호)은 이 브랜치를 만들기 전에 master에서 끝낸다.** 2단계는 점검 결과를 먼저 보여주고 `없음`·`버전 낮음`만 설치한다. 점검 재실행 결과를 PR 본문에 붙인다.

### Taskfile.yml

공통 개발 규칙(PharmaMES 저장소)의 `Taskfile.yml`을 출발점으로, 아래를 바꾼다. (그 저장소에 없으면 보관된 WaferMES 문서의 Taskfile 명세를 쓴다.)

| 태스크 | 명령 |
|---|---|
| `stack-up` / `stack-down` | `docker compose -f deploy/compose.dev.yml up -d --wait` / `down` |
| `db-up` / `db-down` | 같은 compose에서 `db`만 |
| `psql` | `docker compose -f deploy/compose.dev.yml exec db psql -U nv -d nv {{.CLI_ARGS}}` |
| `gen` | Docker 안 sqlc (공통 개발 규칙과 같음) |
| `lint` | `golangci-lint run ./...` → `worker/.venv/Scripts/python -m ruff check worker ml tools scripts` (CI에서는 `python -m ruff`) → `check-headers` → `python scripts/check_phi_logging.py` |
| `test` | `go test -count=1 -p 1 ./...` |
| `test-race` | `go test -race -count=1 -p 1 ./...` |
| `test-py` | `python -m pytest worker tools scripts -m "not stack and not concurrency" -q` (worker venv) |
| `test-stack` | `go test -count=1 -tags stack ./...` + `pytest -m stack` (stack-up 상태 필요) |
| `test-web` | `npm run typecheck`, `npm test` (web) |
| `test-concurrency`, `test-chaos`, `dev`, `build`, `seed-phantoms`, `trace` | 이름만 두고 설명에 `(Wxx-xx 이후)` |

윈도우와 리눅스에서 venv 실행 파일 경로가 다르다 (`Scripts/python.exe` vs `bin/python`). Taskfile 변수 `PY: '{{if eq OS "windows"}}worker/.venv/Scripts/python{{else}}worker/.venv/bin/python{{end}}'`로 한 곳에서 고른다.

### deploy/compose.dev.yml (서비스 이름 `db`·`pacs`·`ainode` 고정)

```yaml
# 파일: deploy/compose.dev.yml  (헤더 주석 전체는 6장 형식으로)
name: neurovessel-dev
services:
  db:
    image: postgres:16
    environment: { POSTGRES_USER: nv, POSTGRES_PASSWORD: nv, POSTGRES_DB: nv,
                   POSTGRES_INITDB_ARGS: "--locale=C --encoding=UTF8" }
    ports: ["55433:5432"]
    volumes: ["nv-pg:/var/lib/postgresql/data"]
    healthcheck: { test: ["CMD-SHELL", "pg_isready -U nv -d nv"], interval: 2s, retries: 30 }
  pacs:
    image: orthancteam/orthanc:<고정 태그>     # 설치 시점 최신 판을 확인해 고정, PR에 적는다
    volumes: ["./orthanc/pacs.json:/etc/orthanc/orthanc.json:ro", "nv-pacs:/var/lib/orthanc/db"]
    ports: ["8042:8042", "4242:4242"]
  ainode:
    image: orthancteam/orthanc:<같은 태그>
    volumes: ["./orthanc/ainode.json:/etc/orthanc/orthanc.json:ro", "nv-ainode:/var/lib/orthanc/db"]
    ports: ["8043:8042", "4243:4242"]
volumes: { nv-pg: {}, nv-pacs: {}, nv-ainode: {} }
```

- Orthanc 저장소는 **이름 있는 볼륨**에 둔다 (윈도우 폴더 바인드는 느리고 파일 잠금 문제가 난다).
- `orthancteam/orthanc` 이미지의 설정 방식(파일 마운트 경로 또는 `ORTHANC__…` 환경변수)은 고정한 태그의 문서를 보고 맞춘다. 두 방식 중 고른 것을 `deploy/orthanc/README.md`에 적는다.
- healthcheck: `pacs`·`ainode`는 `/system` 응답 (이미지에 curl이 없으면 이미지 문서의 헬스 방식).

### Orthanc 설정 핵심

| 키 | pacs | ainode |
|---|---|---|
| `Name` | `NV-PACS` | `NV-AINODE` |
| `DicomAet` | `PACS` | `NVAI` |
| `DicomModalities` | `{"NVAI": ["NVAI", "ainode", 4242]}` | `{"PACS": ["PACS", "pacs", 4242]}` |
| `DicomWeb.Enable` | true (화면이 씀) | false |
| `AuthenticationEnabled` / `RegisteredUsers` | true / `{"nv": "nv"}` (개발용, `.env.example`에 같은 값) | 같음 |
| `RemoteAccessAllowed` | true | true |
| `StableAge` | 5 (초) | 5 |

### scripts/check_headers.py

공통 개발 규칙(PharmaMES 저장소)의 `scripts/check_headers.py`를 복사해 시작하고 다음을 바꾼다.

- 대상 확장자에 `.lua`, `.toml`, `requirements*.txt` 추가. 제외에 `worker/.venv/`, `ml/.venv/`, `.ruff_cache/` 추가.
- 코드·설정 파일은 `연관:` 안에 `- 지시문서:`와 **`- 요구사항:`** 줄 모두 필수. `요구사항:` 값은 `없음 (…)` 또는 `REQ-`/`HAZ-`/`TST-` 번호를 포함해야 한다.
- JSON `_meta` 검사 대상: `deploy/orthanc/*.json`, `ml/configs/*.json`.

### scripts/check_phi_logging.py

- Python: AST로 `logging.*`, `log.*`, `logger.*`, `log_event(...)`, `print(...)` 호출의 인자·키워드에 `PatientName` `PatientID` `PatientBirthDate` `OtherPatientIDs` `AccessionNumber` `InstitutionName` `ReferringPhysicianName` 이름(속성 접근 `ds.PatientName`, 문자열 `"PatientName"`, `ds[0x00100010]` 포함)이 나오면 실패.
- Go: `slog.` 호출 줄에 같은 이름이 나오면 실패 (정규식).
- 대상에서 `worker/nvworker/deid/`의 **비로그 코드**는 제외하지 않는다 — 비식별 코드도 로그에 값을 쓰면 안 된다.

### CI (ubuntu-latest)

| job | 단계 |
|---|---|
| `go` | setup-go(`go-version-file`) → golangci-lint → `task test-race` |
| `python` | setup-python 3.11 → `pip install -r worker/requirements.txt` → ruff → setup-go(마이그레이션용) → postgres 서비스 컨테이너(`NV_TEST_DB_URL`) → `pytest -m "not stack and not concurrency"` |
| `web` | node `'22'` 고정 → `npm ci` → typecheck → test |
| `headers` | `check_headers.py`, `check_phi_logging.py`, `pytest scripts` |
| `stack` | `docker compose -f deploy/compose.dev.yml up -d --wait` → `pytest -m stack` → `go test -tags stack ./...` |

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md`
- `- 요구사항: 없음 (기반 코드)` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - (없음)
- 후속 작업(W01-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- DB 스키마·마이그레이션 (W01-02)
- HTTP 서버 (W01-02)
- pacs → ainode 자동 전달 Lua (W02-02)
- Cornerstone3D 설치 (W03-01)
- ORM·쿼리 빌더 설치

## 수용 기준

- [ ] 도구 점검 모든 줄 OK (PR에 출력), 이미 있던 언어는 재설치하지 않음, `py -3.11` 사용
- [ ] `task lint test test-py test-web check-headers` 녹색
- [ ] `docker compose -f deploy/compose.dev.yml ps`에서 `db`·`pacs`·`ainode` healthy
- [ ] C-ECHO 양방향 성공 (`pacs → NVAI`, `ainode → PACS`) — `test_stack_echo.py`
- [ ] `.env`를 지운 상태에서도 `task test test-py` 통과 (CI와 같은 조건)
- [ ] `npm run typecheck`가 `tsc -b`이고, 일부러 타입 오류를 넣으면 실패
- [ ] `go run ./cmd/neurovessel help`, `python -m nvworker --help` 출력
- [ ] 헤더 없는 임시 파일·없는 연관 경로·`요구사항:` 줄 없는 코드 파일 → 검사기 실패 (pytest)
- [ ] `log.info(ds.PatientName)` 샘플 → `check_phi_logging.py` 실패 (pytest)
- [ ] 레포 master에 첫 커밋, master 보호 켜짐, 이 작업은 PR로 병합, CI 5개 job 녹색
- [ ] `go.mod`·`requirements.txt`에 ORM·쿼리 빌더 없음, `.gitignore`가 `*.dcm`·`*.nii.gz`·`*.onnx`를 막음 (`git check-ignore`로 확인)

## 확인 명령

```powershell
task stack-up
task lint test test-py test-web check-headers
task test-stack
git check-ignore -v sample.dcm sample.nii.gz model.onnx
```

## 주의할 점

- `C:\Dev\sideproject\Engineering\NeuroVessel`에서 작업한다 (OneDrive·한글·공백 경로 금지).
- Orthanc 이미지 태그는 반드시 고정한다. `latest`는 CI와 로컬이 달라질 수 있다.
- Orthanc JSON에 `_meta` 키를 넣었을 때 시작이 실패하면, 헤더를 `deploy/orthanc/README.md`로 옮기고 검사기 제외 규칙과 00-공통규칙 6장을 같은 PR에서 고친다.
- 공개 저장소다. 첫 커밋 전 `git status`로 `.env`·영상·모델이 없는지 확인한다.
- Vite가 만든 기본 파일도 헤더 주석 대상이다. 쓰지 않는 파일은 지운다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
chore(deploy): 개발 스택 compose와 Orthanc 2대 설정 추가
chore(app): neurovessel 하위 명령 골격
chore(worker): nvworker 패키지·pyproject·고정 의존성
chore(web): Vite React TS 앱 생성과 프록시 설정
test(ci): 헤더·식별 정보 출력 검사기 시험 추가
chore(ci): 헤더·식별 정보 출력 검사기 구현
ci: GitHub Actions go·python·web·headers·stack job
docs: CLAUDE.md·지시문서·기획서 복사
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w01/W01-01-repo-bootstrap.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c chore/w01-01-repo-bootstrap
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W01-01] 저장소 부트스트랩·개발 스택·헤더 주석 검사"의 PR 본문 초안을 보여줘.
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
