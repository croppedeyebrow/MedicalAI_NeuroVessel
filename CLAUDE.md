<!--
파일: CLAUDE.md
목적: AI 코딩 도구가 세션마다 먼저 읽는 저장소 작업 안내.
기능: 프로젝트 요약, 작업 방식, 절대 규칙, 명령, 폴더 구조
연관:
  - docs/ai-tasks/00-공통규칙.md — 규칙 전문 (이 파일은 요약)
  - docs/ai-tasks/README.md — 작업 지시문서 목록
  - docs/ai-tasks/01-아키텍처.md — 계층·파이프라인·캐싱·통신·ERD·파일 구조
  - docs/ai-tasks/00-초기설정-명령.md — 초기 구조 명령
  - docs/NeuroVessel/01-NeuroVessel-기획서.md — 기획서 v3.0 (기준)
  - docs/NeuroVessel/부록/01-NeuroVessel-상세설계-v2.2.md — 상세 설계 (REQ·HAZ·TST 번호)
-->

# CLAUDE.md — NeuroVessel 저장소 작업 안내 (AI 코딩 도구용)

저장소: `https://github.com/croppedeyebrow/MedicalAI_NeuroVessel` (가칭) · Go 모듈: 저장소 주소와 같게

이 파일은 AI 코딩 도구가 매 세션 처음 읽는 안내서다. 사람도 같은 규칙을 따른다.

## 프로젝트

뇌 TOF-MRA 영상을 PACS에서 받아 혈관을 분할하고 뇌동맥류 의심 부위를 표시해 DICOM(SEG·SR)으로 PACS에 돌려주는 **판독 보조(CADe) 연구용 소프트웨어**. 인허가 대상이 아니며 진단 성능을 주장하지 않는다.
핵심 증명: PACS 왕복, 다른 환자 결과 연결 0건, 식별 정보 유출 0건, 좌표 왕복 오차 0.5 voxel 이내, 작업 중복 처리 0건, **해부학 필터 전·후** 크기 구간별 성능 보고(걸러진 진짜 병변 별도), 공통 MLOps 모듈 게이트·롤백, 서명 안 된 모델 로드 거부.

- 기획: `docs/NeuroVessel/01-NeuroVessel-기획서.md` **v3.0** (상세 설계 `docs/NeuroVessel/부록/01-NeuroVessel-상세설계-v2.2.md`, 다르면 v3.0)
- 작업 지시문서: `docs/ai-tasks/` (한 세션 = 지시문서 하나)
- 공통 규칙 전문: `docs/ai-tasks/00-공통규칙.md`
- 아키텍처: `docs/ai-tasks/01-아키텍처.md`
- 초기 설정 명령: `docs/ai-tasks/00-초기설정-명령.md`

## 작업 방식

1. 사용자가 지시문서 경로를 주면 그 문서 **전체**와 `00-공통규칙.md`, `01-아키텍처.md`를 먼저 읽는다.
2. 문서에 적힌 브랜치를 `master`에서 만든다. 다른 브랜치에서 시작하지 않는다.
3. 수용 기준의 시험을 먼저 작성하고 실패를 확인한 뒤 구현한다.
4. "만들지 않을 것"은 건드리지 않는다. 문서에 없는 설계 결정이 필요하면 **멈추고 질문**한다.
5. 커밋은 Conventional Commits + 한국어 요약 (`feat(dicomout): …`), 위험 통제 파일은 `Refs: REQ-…, HAZ-…, TST-…` 꼬리말.
6. 끝나면 `task lint test test-py test-web`과 문서의 "확인 명령" 결과를 보여주고 PR 본문 초안을 쓴다.
7. master에 직접 커밋하거나 push하지 않는다. 병합은 사람이 한다.
   - **유일한 예외:** `00-초기설정-명령.md` 1-4의 부트스트랩 첫 커밋. 1-5에서 master 보호를 켠 뒤로는 예외 없음.

## 절대 규칙

- **좌표:** 내부 계산은 LPS mm. 인덱스↔물리 변환은 `worker/nvworker/geometry.py`로만. 좌표를 건드리면 팬텀 시험(TST-COORD)을 돌린다.
- **식별 정보:** 로그·이벤트·`job_event`·예외 메시지·화면에 DICOM 태그 값을 넣지 않는다. 원본 UID·환자 정보는 `worker/nvworker/deid/`와 `dicomout/relink.py`에서만 다룬다.
- **결과 연결:** 결과 DICOM은 `relink.py`의 4중 검증을 통과해야만 전송한다. 실패하면 아무것도 보내지 않는다(E_RELINK).
- **결과 상태 4종:** CANDIDATES / NO_CANDIDATES / FAILED / NOT_ELIGIBLE. "후보 없음"을 "정상"처럼 표시하지 않는다.
- **해부학 필터:** 제외 후보를 지우지 않는다. 사유·근거를 저장하고 SR·화면에 '제외됨'으로 남긴다. 임계값은 필터 전 기준으로 고정.
- **모델 변경은 공통 MLOps 모듈(PackVision)로:** 원장·게이트·배포 이력을 NeuroVessel 안에 다시 만들지 않는다. 모듈이 모자라면 멈추고 묻는다.
- **모델 파일:** 원장 해시 + Ed25519 서명 검증을 통과한 것만 로드 (W10-02부터). 개인 키는 저장소 밖.
- 트랜잭션은 Go **서비스 계층**(`db.InTx`)과 worker **runner**(`db.tx()`)에서만 연다. 트랜잭션 안에서 Orthanc·HTTP 호출 금지.
- 시간은 `clock.Clock`(Go)·`nvworker.clock.Clock`(Python)으로만 읽는다.
- 쓰기 API는 멱등키 + 감사 기록. 업무 위반은 422 + 사유 코드 **배열**, 버전 불일치 409.
- `audit_entry`(해시 체인), `job_event`, `review_revision`은 수정·삭제하지 않는다 (DB가 막음).
- 시험은 실제 PostgreSQL(Go testcontainers, pytest 픽스처), Orthanc 시험은 실제 컨테이너. 목(mock) DB 금지.
- **ORM·쿼리 빌더 금지** (Go·Python 모두). SQL은 `db/queries/*.sql`(sqlc), `worker/nvworker/sql/*.sql`.
- **작업 하나에 DB·백엔드·캐싱·통신·프론트·시험을 모두** 완성한다 (수직 슬라이스).
- 판정(라우팅·전이·UID 재연결·모델 활성·검토 저장)은 캐시를 읽지 않는다.
- 상태 변경은 `bus.Publish`/`events.publish`(같은 트랜잭션에서 outbox + pg_notify)로 알리고, 화면은 SSE로 쿼리를 무효화해 다시 읽는다.
- 영상(`*.dcm` `*.nii*`)·모델(`*.onnx` `*.pt`)·`.env`를 커밋하지 않는다. 시험 영상은 팬텀으로 생성한다.
- **개발 환경은 공통 개발 규칙(PharmaMES ADR)을 따른다 — 지금 문서는 후보(윈도우 개발·리눅스 CI) 기준:** bash 스크립트를 만들지 않는다. 경로는 `/`로 쓴다. `go test -race`는 CI에서. 저장소 줄바꿈은 LF.
- **모든 파일 맨 위에 헤더 주석**: `파일:` `목적:` `기능:` `연관:` (연관에 호출 관계, 시험 파일, 지시문서, `요구사항: REQ / HAZ / TST`). 형식은 `00-공통규칙.md` 6장. `task check-headers`가 CI에서 검사한다.

## 명령

| 명령 | 용도 |
|---|---|
| `task stack-up` / `task stack-down` | 개발 DB(55433)·Orthanc pacs(8042)·ainode(8043) (Docker) |
| `task db-up` / `task db-down` | DB만 |
| `task gen` | sqlc 코드 생성 |
| `task lint` | golangci-lint + ruff + 헤더·식별 정보 출력 검사 |
| `task check-headers` | 헤더 주석 검사만 |
| `task test` | Go 단위·통합 (로컬, race 없음) |
| `task test-race` | 경쟁 탐지 포함 (CI 리눅스) |
| `task test-py` | worker·ml·tools pytest (stack 제외) |
| `task test-stack` | Orthanc 왕복 시험 (Go `stack` 태그 + pytest `-m stack`) |
| `task test-web` | 프론트 타입 검사 + Vitest |
| `task test-concurrency` | 동시성 시험 (`ROUNDS=1000`) |
| `task test-chaos` | 강제 종료 시험 (W04-01 이후) |
| `task psql` | 개발 DB 접속 |
| `task dev` | serve + gateway + worker + Vite |
| `task seed-phantoms` | 팬텀 생성 후 pacs에 업로드 |
| `task trace` | 추적표 생성·검사 (W10-02) |
| `task build` | 화면 빌드 + `bin/neurovessel.exe` |
| `go run ./cmd/neurovessel migrate up` | 마이그레이션 |
| `go run ./cmd/neurovessel models list` | 모델 목록 |

## 구조

```
cmd/neurovessel/     진입점 (serve | gateway | migrate | seed | models | monitor)
internal/platform/   db, apperr, httpx, clock, auth, audit, idempotency, bus, cache, sse, testkit
internal/            app, pacs, gateway, routing, jobs, results, review, models, mlops, monitor, research, seed
db/migrations/       SQL 마이그레이션 (embed)
db/queries/          sqlc 입력
worker/nvworker/     분석 worker: runner, stages, deid, anatomy, detect, dicomout, geometry, signing, sql
ml/nvml/             매니페스트·분할·누수·학습·평가·게이트 평가 플러그인
tools/               phantom, nifti2dcm, upload, fakephi
deploy/              compose.dev.yml, orthanc/
web/src/             lib, components, features
test/                concurrency, chaos
scripts/             check_headers.py, check_phi_logging.py, trace_check.py
docs/                ai-tasks, NeuroVessel, regulatory
```
