<!--
파일: docs/ai-tasks/w10/W10-02-regulatory-trace.md
목적: [W10-02] 규제 문서·추적표·사이버보안 위협 분석·SBOM·모델 파일 서명 슬라이스 ✚v3.0 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 판독 흐름 위치, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, 커밋 계획, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 2장 커밋, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·파이프라인 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w10/README.md — 10주차 개요
  - docs/ai-tasks/w10/W10-01-3d-view.md — 선행 작업
  - docs/ai-tasks/w10/W10-03-release-v0.1.0.md — 후속 작업
  - 요구사항: REQ-SEC-001~004 외 전체 / HAZ-13·전체 / THR-01~05 / TST-SEC-003~007
-->

# [W10-02] 규제 문서·추적표·사이버보안 위협 분석·SBOM·모델 파일 서명 슬라이스 ✚v3.0

| 항목 | 내용 |
|---|---|
| 브랜치 | `chore/w10-02-regulatory-trace` (최신 `master`에서 생성) |
| 주차 | 10주차 — 3D 보기·규제·사이버보안·릴리스 ✚ |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W10-01](../w10/W10-01-3d-view.md) `feat/w10-01-3d-view` |
| 요구사항 / 위험 / 시험 | REQ-SEC-001~004 외 전체 / HAZ-13·전체 / THR-01~05 / TST-SEC-003~007 |

## 목표

규제 문서 세트와 **요구사항–위험–위협–시험–결과 추적표**를 완성하고, v3.0의 사이버보안 위협 분석을 실제 기능·시험으로 닫는다: **모델 파일 서명(서명 없거나 바뀐 모델은 로드 거부)**, 감사 기록 위변조 탐지, SBOM·취약점 검사를 CI에 저장. 시험이 없는 요구사항, 완화가 없는 위험·위협이 있으면 CI가 실패한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0016_model_signature`: `model_version.signature`·`signature_key_id`, 서명 없는 ACTIVE 금지 트리거, `audit_entry.prev_hash`·`row_hash`(해시 체인) |
| 백엔드 | Go `neurovessel models sign`(Ed25519, 개인 키는 파일 경로 `NV_SIGNING_KEY_FILE` — 저장소·로그 금지), `neurovessel audit verify`(해시 체인 검사), Python worker `models.py` 서명 검증 후 ONNX 로드(`E_MODEL_SIGNATURE`) · `scripts/{trace_check,sbom,vuln_scan}.py` · `GET /api/v1/about` |
| 캐싱 | 없음 |
| 통신 | 없음 (정보 API 하나) |
| 프론트 | `features/about/AboutPage`(사용 목적·제외·한계·SW·모델 판·서명 키 ID·데이터 출처·SBOM·위협 분석 문서 링크) |
| 시험 | TST-SEC-003(인증 없는 DICOMweb 거부 — W03-01 재확인), TST-SEC-004(서명 없는·바뀐 모델 → worker 로드 거부, ACTIVE 지정 DB 거부), TST-SEC-005(감사 행 직접 수정 → `audit verify` 탐지), TST-SEC-006(SBOM 3종·취약점 결과가 CI 산출물로 저장), TST-SEC-007(`trace_check` 빈칸 검사: THR 포함) |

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

흐름 전체를 문서와 보안 통제로 묶는다. 위협 분석 표의 다섯 항목이 각각 기능과 시험으로 닫혀야 한다.

## 와이어프레임 (UI/UX)

```
/about
┌ NeuroVessel 정보 ──────────────────────────────────────────────────────┐
│ 사용 목적: 성인 뇌 TOF-MRA에서 뇌동맥류 의심 부위 표시, 판독 보조       │
│ 제외: 소아, 코일·클립 영상, CTA(현재), 기준 미달 영상                   │
│ 한계: 3mm 미만 민감도 낮음 · 해부학 필터가 진짜 병변을 거를 수 있음      │
│ SW 0.1.0 (abc1234) · seg 1.0.0 · det 1.0.0 · 필터 a1b2c3d4e5f6         │
│ 모델 서명 키: nv-2027-01 (Ed25519)                                     │
│ 문서: 위협 분석 · SBOM · 성능 보고서 · 변경관리 계획                    │
└────────────────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
go run ./cmd/neurovessel models sign --name det --semver 1.0.0     # NV_SIGNING_KEY_FILE 필요
go run ./cmd/neurovessel audit verify                               # 해시 체인 검사
task trace                                                          # 추적표 + 빈칸 검사 (REQ·HAZ·THR·TST)
python scripts/sbom.py --out C:/nv-run/reports/sbom/
python scripts/vuln_scan.py --out C:/nv-run/reports/vuln/
```

## ERD

```mermaid
erDiagram
    model_version {
        bigint id PK
        text name "seg|det"
        text semver
        text onnx_sha256
        text train_manifest_sha256
        text code_git_sha
        jsonb train_config
        text ledger_id "공통 모듈 원장 ID"
        jsonb gate_report "원장 사본"
        text status "원장 사본"
        bytea signature
        text signature_key_id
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
```

이번 작업에서 **새로 만드는 테이블**: (없음 — 서명·해시 체인 컬럼) (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0016_model_signature.up.sql / .down.sql` | 모델 서명 컬럼·ACTIVE 제약, 감사 해시 체인 | DB |
| `internal/models/sign.go · cmd/neurovessel/models.go` | Ed25519 서명 명령 | 백엔드 |
| `internal/platform/audit/{chain.go,verify.go} · cmd/neurovessel/audit.go` | 감사 해시 체인 기록·검사 | 백엔드 |
| `worker/nvworker/models.py · worker/nvworker/signing.py` | 서명 검증 후 로드 | 백엔드 |
| `worker/requirements.txt` | `cryptography` 추가 (Ed25519 검증) | 백엔드 |
| `worker/tests/test_model_signature.py · internal/platform/audit/verify_test.go` | TST-SEC-004~005 | 시험 |
| `scripts/{trace_check.py,test_trace_check.py,sbom.py,vuln_scan.py}` | 추적표(THR 포함)·SBOM·취약점 검사 | 백엔드·시험 |
| `docs/regulatory/trace/{requirements.csv,hazards.csv,threats.csv,tests.csv}` | 추적 원본 표 | DX |
| `docs/regulatory/trace-matrix.md` | 자동 생성 (커밋) | DX |
| `docs/regulatory/threat-model.md` | 사이버보안 위협 분석 (자산·진입점·위협·완화·시험·잔여 위험) | DX |
| `docs/regulatory/{intended-use.md,classification-memo.md,risk-analysis.md,sw-lifecycle.md,cybersecurity.md,usability.md,ai-basic-act-review.md,data-governance.md}` | 규제 문서 세트 | DX |
| `internal/app/about_handlers.go · web/src/features/about/AboutPage.tsx` | 정보 API·화면 | 백엔드·프론트 |
| `Taskfile.yml · .github/workflows/ci.yml` | `trace`·`sbom`·`vuln` 태스크, CI 산출물 저장 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 위협 분석 (기획서 v3.0 12장 → `threat-model.md`)

| ID | 자산 | 위협 | 완화 (구현 위치) | 시험 |
|---|---|---|---|---|
| THR-01 | DICOM 영상·결과 | 인증 없는 조회·유출 | DICOMweb은 인증된 프록시로만, 역할 기반 (W03-01) | TST-SEC-003 |
| THR-02 | 모델 파일 | 바꿔치기된 모델 로드 | 원장 해시 + **Ed25519 서명** 확인 후 로드 (이 작업) | TST-SEC-004 |
| THR-03 | 결과 연결 | 다른 환자 Study에 결과 | 원본 UID 재연결 4중 검사 (W05-02) | TST-DEID-004~005 |
| THR-04 | 작업 큐·검토 기록 | 기록 조작 | 추가 전용 트리거(W01-02·W04-01·W08-02) + **감사 해시 체인** (이 작업, PharmaMES 감사 추적 패턴) | TST-SEC-005 |
| THR-05 | 의존성 | 취약한 라이브러리 | SBOM 생성, 취약점 검사, CI 산출물 저장 (이 작업) | TST-SEC-006 |

문서에는 진입점(DIMSE 4242/4243, Orthanc REST, serve 8090, DB 55433, 모델 폴더), 신뢰 경계(병원 PACS ↔ AI 노드 ↔ 분석), 잔여 위험(개발용 Orthanc 계정, 로컬 키 파일 보관)을 함께 적는다. 공식 사이버보안 가이드라인 판·날짜는 `refs.md`에 기록하고 적합성을 주장하지 않는다.

### 모델 파일 서명 (THR-02)

- 서명 대상 = `sha256(ONNX 파일) || 이름 || 판 || ledger_id`. 알고리즘 Ed25519 (Go `crypto/ed25519`, Python `cryptography`).
- `models sign`이 서명해 `model_version.signature`·`signature_key_id`에 저장하고, 공통 모듈 원장에도 서명 값을 등록 (계약 문서에 필드 추가 — 없으면 로컬만, PR에 기록).
- worker 로드 순서: 파일 해시 = 원장 사본 해시 → 서명 검증(신뢰 공개 키 목록 `NV_TRUSTED_KEYS`) → ONNX 로드. 실패 → `E_MODEL_SIGNATURE`(재시도 없음, 분석 실패 SR + 운영자 알림).
- 해부학 필터 설정 파일과(W07-01에서 외부 마스크 모델을 골랐다면) 그 모델 파일도 같은 방식으로 서명.
- 개인 키는 저장소 밖 파일. 시험은 시험 안에서 만든 임시 키 쌍.

### 감사 해시 체인 (THR-04)

- `row_hash = sha256(prev_hash || 정규화된 행 내용)`, INSERT 트리거가 계산. `audit verify`가 처음부터 다시 계산해 끊긴 위치를 보고.
- TST-SEC-005: 슈퍼유저로 트리거를 끄고 행 하나를 고친 뒤 `audit verify` → 실패와 행 ID.

### SBOM·취약점 (THR-05)

- SBOM: Go(`cyclonedx-gomod`), Python worker·ml(`cyclonedx-py`), web(`@cyclonedx/cyclonedx-npm`) → CycloneDX JSON. 도구는 CI에서만 설치.
- 취약점: `govulncheck`, `pip-audit`, `npm audit --omit=dev`. 결과는 CI 산출물로 저장, 높음 이상은 PR 본문에 대응(업데이트·영향 없음 사유)을 적는다.

### 추적표 (REQ–HAZ–THR–TST)

- `threats.csv` 추가. `trace_check.py` 실패 조건: TST 없는 REQ, 완화 REQ 없는 HAZ, **완화·시험 없는 THR**, 시험 이름에 없는 TST, CSV에 없는 번호.
- v3.0 추가 번호(REQ-DET-002, REQ-SEC-002~004, HAZ-13, THR-01~05, TST-AF-*, TST-SEC-003~007 등)는 00-공통규칙 8장 표를 출처로 CSV에 옮긴다.

### 규제 문서 (적합성 주장 없음)

v2.2 목록 + `threat-model.md`. `risk-analysis.md`에 **HAZ-13 해부학 필터가 진짜 병변을 제외하는 위험**(완화: 제외 목록·복원·필터 전후 보고·게이트 기준)을 넣는다. 각 문서 첫 줄에 "연구·학습용 문서이며 인허가 제출 문서가 아니다." 문장을 둔다.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w10/W10-02-regulatory-trace.md`
- `- 요구사항: REQ-SEC-001~004 외 전체 / HAZ-13·전체 / THR-01~05 / TST-SEC-003~007` (파일마다 해당하는 번호만 남긴다)
- 같은 슬라이스의 다른 계층 파일 (마이그레이션 ↔ sqlc 쿼리 ↔ Go 서비스 ↔ worker `sql/*.sql` ↔ worker 단계 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: `nv_publish('job.changed')` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `scripts/check_headers.py` (W01-01)
  - `worker/nvworker/models.py` (W06-02)
  - `internal/platform/audit/audit.go` (W03-02)
  - `internal/models/register.go` (W06-01)
  - `internal/pacs/proxy.go` (W03-01)
  - `docs/regulatory/performance-eval-plan.md` (W08-01)
  - `docs/regulatory/change-control-plan.md` (W09-01)
  - `web/src/components/AssistBanner.tsx` (W01-03)
- 후속 작업(W10-03)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 인허가 제출 형식 맞추기
- 침투 시험 (범위 밖)
- HSM·키 관리 서버 (범위 밖 — 로컬 키 파일)

## 수용 기준

- [ ] TST-SEC-003 인증 없는 DICOMweb 요청 401 (재확인)
- [ ] TST-SEC-004 서명 없는 모델·한 바이트 바꾼 모델 → worker 로드 거부(`E_MODEL_SIGNATURE`, 실패 SR), 서명 없는 모델 ACTIVE 지정 → DB 오류
- [ ] TST-SEC-005 감사 행 직접 수정 → `audit verify`가 행 ID와 함께 실패
- [ ] TST-SEC-006 CI에 SBOM 3종·취약점 결과 산출물 저장, 높음 이상 대응을 PR에 기록
- [ ] TST-SEC-007 `task trace` 빈칸 0 (THR 포함), 픽스처의 빈칸은 실패
- [ ] `threat-model.md`의 THR-01~05가 모두 구현 위치·시험과 연결, 규제 문서 세트 첫 줄 고지
- [ ] 화면: 정보 페이지에 서명 키 ID·위협 분석·SBOM 링크

## 확인 명령

```powershell
task lint test test-py test-web check-headers trace
go run ./cmd/neurovessel audit verify
```

## 주의할 점

- 개인 키 파일을 저장소·로그·화면에 절대 남기지 않는다. 시험은 임시 키.
- 취약점 검사 결과로 의존성을 크게 바꾸지 않는다 — 대응 기록이 목적.
- 법·가이드라인 날짜는 문서 작성 당일 다시 확인한다.

## 커밋 계획 (00-공통규칙 2장)

작게 나눠 이 순서로 커밋한다. `test(...)` 커밋에서 시험이 실패하는 것을 확인한 뒤 구현 커밋으로 넘어간다. `└ 본문 끝:`이 있는 커밋은 위험 통제 파일을 바꾸므로 커밋 본문 마지막 줄에 그 `Refs:`를 적는다. Squash merge 후 master 커밋 제목은 PR 제목이 된다.

```
test(security): 모델 서명·감사 해시 체인 시험 추가
feat(db): 0016 모델 서명과 감사 해시 체인
feat(models): Ed25519 모델 서명 명령
    └ 본문 끝: Refs: REQ-SEC-002, THR-02, TST-SEC-004
feat(worker): 서명 검증 후 모델 로드
    └ 본문 끝: Refs: REQ-SEC-002, THR-02, TST-SEC-004
feat(platform): 감사 해시 체인과 audit verify
    └ 본문 끝: Refs: REQ-SEC-003, THR-04, TST-SEC-005
test(ci): 추적표 빈칸 검사 시험 추가 (THR 포함)
feat(ci): 추적표·SBOM·취약점 검사
    └ 본문 끝: Refs: REQ-SEC-004, THR-05, TST-SEC-006
docs(regulatory): 위협 분석과 규제 문서 세트
feat(web): 정보 화면
```

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w10/W10-02-regulatory-trace.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c chore/w10-02-regulatory-trace
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해. 이걸 test(...) 커밋으로 남겨.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. worker나 서버만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 마. Go SQL은 db/queries/*.sql → sqlc, Python SQL은 worker/nvworker/sql/*.sql 에 직접 써.
5. 좌표는 worker/nvworker/geometry.py 로만 변환하고, 로그·이벤트·예외에 DICOM 태그 값을 넣지 말고, 트랜잭션 안에서 Orthanc·HTTP를 부르지 마.
6. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일·라이브러리를 추가해야 하면 먼저 물어봐.
7. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관, 요구사항 줄 포함)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
8. '커밋 계획' 순서로 Conventional Commits(한국어 요약)로 작게 커밋하고, 위험 통제 파일 커밋에는 Refs 꼬리말을 달아.
9. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W10-02] 규제 문서·추적표·사이버보안 위협 분석·SBOM·모델 파일 서명 슬라이스 ✚v3.0"의 PR 본문 초안을 보여줘.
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
