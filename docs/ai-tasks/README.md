<!--
파일: docs/ai-tasks/README.md
목적: 10주 MVP 개발을 AI와 수직 슬라이스로 진행하기 위한 NeuroVessel 지시문서 전체 목록과 사용법.
기능: 읽는 순서, 작업 문서 구성, 사용법, 브랜치·커밋 규칙 요약, 제외 범위, 주차별 작업·브랜치 목록, 핵심 점검 시점
연관:
  - CLAUDE.md — AI 세션 안내
  - docs/ai-tasks/00-초기설정-명령.md — 초기 구조 명령
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙
  - docs/ai-tasks/01-아키텍처.md — 아키텍처
  - docs/ai-tasks/진척.md — 작업 상태 현황판·주간 메모·마일스톤
  - docs/ai-tasks/w01/README.md — 1주차
  - docs/ai-tasks/w02/README.md — 2주차
  - docs/ai-tasks/w03/README.md — 3주차
  - docs/ai-tasks/w04/README.md — 4주차
  - docs/ai-tasks/w05/README.md — 5주차
  - docs/ai-tasks/w06/README.md — 6주차
  - docs/ai-tasks/w07/README.md — 7주차
  - docs/ai-tasks/w08/README.md — 8주차
  - docs/ai-tasks/w09/README.md — 9주차
  - docs/ai-tasks/w10/README.md — 10주차
  - docs/NeuroVessel/01-NeuroVessel-기획서.md — 기획서 v3.0
  - docs/NeuroVessel/부록/01-NeuroVessel-상세설계-v2.2.md — 상세 설계 (v2.2)
-->

# NeuroVessel — AI 코딩 지시문서 모음 (수직 슬라이스)

| 항목 | 내용 |
|---|---|
| 일정 | 10주, 주 16h, 약 150h — 대표작 ⑤, BioSoftSensor 다음 (2027 가을~겨울, 의료 AI 공고가 오면 앞당김). 착수일이 정해지면 주차 README·진척에 날짜 기입 |
| 기준 기획 | `docs/NeuroVessel/01-NeuroVessel-기획서.md` **v3.0** (상세 설계는 `docs/NeuroVessel/부록/01-NeuroVessel-상세설계-v2.2.md` — 다르면 v3.0을 따른다) |
| 개발 환경 | 공통 개발 규칙 (PharmaMES 1주차 ADR). 이 문서들은 확정 전 후보(Windows 네이티브 + Docker Desktop, CI ubuntu) 기준 — 다르면 00-공통규칙 1장만 바꾼다 |
| 저장소 | `https://github.com/croppedeyebrow/MedicalAI_NeuroVessel` (가칭) |
| 로컬 프로젝트 | `C:\Dev\sideproject\Engineering\NeuroVessel` (윈도우 네이티브 · PowerShell 7 · Docker Desktop · Taskfile) |
| 문서 원본 | `C:\Users\leejaesung\Desktop\Engineering\Dev_Project\P02_NeuroVessel 문서 모음` |
| CI | GitHub Actions ubuntu-latest (go·python·web·headers·stack) |
| 작업 수 | 22개 (= 브랜치 22개, 각 작업이 DB~화면 전부) |
| 계획 시간 | 150h / 가용 160h (여유 10h) |
| 결과물 | `v0.1.0` — 데모 가능한 연구용 MVP |

## 처음 읽는 순서

1. [00-초기설정-명령](00-초기설정-명령.md) — 빈 컴퓨터에서 저장소 구조 만들기 (W01-01에서 실행)
2. [00-공통규칙](00-공통규칙.md) — 스택·Git·**커밋**·코드·안전·시험·주석 규칙
3. [01-아키텍처](01-아키텍처.md) — 계층·분석 파이프라인·캐싱·통신·상태 기계·전체 ERD·파일 구조·판독 흐름
4. 이번 주 `wNN/README.md` → 작업 문서

## 작업 문서 구성

모든 작업 문서는 같은 순서다 (WaferMES 지시문서 형식에서 시작, 보관본은 roadmap `보관/반도체/`): 메타(브랜치·선행·REQ/HAZ/TST) → 목표 → **계층별 구성(DB·백엔드·캐싱·통신·프론트·시험)** → **판독 흐름에서의 위치** → **와이어프레임** → **개발자 흐름(DX)** → **ERD** → **파일 구조** → 상세 명세 → 헤더 주석 연관 정보 → 제외 범위 → 수용 기준 → 확인 명령 → 주의 → **커밋 계획** → AI 지시문 → 완료 체크.

추가된 것: 메타의 요구사항·위험·위협·시험 번호(추적표용), 판독 흐름 그림(공정 흐름 대신), 커밋 계획 절(커밋 전략을 작업마다 구체화).

## v3.0에서 바뀐 것 (2026-12-13)

로드맵 실행계획의 결정대로 ✚ 표시 네 작업을 고쳤고, 그 결과가 닿는 작업도 함께 맞췄다. 근거: roadmap `문제해결기획/05-NeuroVessel-문제해결.md`, `기획문서/05-NeuroVessel-기획서.md` v3.0.

| 작업 | 바뀐 것 |
|---|---|
| **W07-01** ✚ | 후보 뒤 **해부학 필터**(두개강 밖·정맥 위·혈관 밖), 제외 사유·근거 기록(DB 제약으로 100%), P5 해부학 팬텀, 10h |
| W07-02 | 제외 후보도 SR에 ‘제외됨’으로, 화면은 접힌 제외 목록 |
| **W08-01** ✚ | **필터 전·후** 크기 구간별 민감도·검사당 오탐, 걸러진 진짜 병변(사유별), 짝지은 부트스트랩 |
| W08-02 | 제외 후보 **복원**(RESTORE) 결정 |
| **W09-01** ✚ | 자체 게이트 대신 **PackVision 공통 MLOps 모듈 연결**(원장·게이트·롤백), 필터 후 기준, 필터 설정도 게이트 대상, 8h |
| W09-02 | 기각률·복원률·점수 분포 드리프트를 공통 모듈로 |
| W10-01 | 공통 3D 뷰어 twin-viewer 위에, 공통 원칙 9장(30fps·2D 대체·색만으로 구분 금지) |
| **W10-02** ✚ | **사이버보안 위협 분석**(THR-01~05), **모델 파일 서명**, 감사 해시 체인, SBOM·취약점 검사, 8h |
| 시간 | 주별 14·15·14·15·15·15·17·15·13·17h = 150h (MVP 43 · V1 45 · V2 32 · 심화 30) |

## 쓰는 방법

1. 작업 문서 맨 아래 **"AI에게 줄 지시문"**을 복사해 AI 세션을 시작한다. 한 세션에 작업 하나.
2. AI가 끝내면 사람이 리뷰(00-공통규칙 7장) — 특히 **화면까지 들어왔는지**, **좌표·식별 정보·결과 연결 규칙** → Squash merge → [진척.md](진척.md) 상태를 `병합`으로 갱신.
3. 주말에 주차 README의 "주말 점검" 확인.

## 브랜치·커밋 규칙 (요약 — 전문은 00-공통규칙 2장)

- 브랜치 `{feat|test|chore}/wNN-NN-설명`, 최신 **master**에서 생성, 선행 작업 병합 후 시작
- 커밋 Conventional Commits + 한국어 요약 `feat(dicomout): …`, scope는 패키지 이름, 시험 커밋 먼저
- 위험 통제 파일을 바꾸는 커밋은 본문 끝 `Refs: REQ-…, HAZ-…, TST-…`
- PR 제목 `[WNN-NN] 제목`, Squash merge 후 브랜치 삭제

## MVP에서 뺀 것 (V1 이후)

CTA 분석(라우팅에서 `RT_CTA_DISABLED`, 이후 재산정), 정맥 분할 모델, C++ 가속, 단계별 이어하기, Secondary Capture 보조 영상, 검토 결과 SR 재전송, 외부 기관 검증(IRB), 사설 태그 허용 목록, 사용자 관리 화면, Redis, 리눅스 서버 배포.

## 전체 목록

### [1주차 · 기반 슬라이스: 부트스트랩·시스템 상태·로그인](w01/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W01-01](w01/W01-01-repo-bootstrap.md) | 저장소 부트스트랩·개발 스택·헤더 주석 검사 | `chore/w01-01-repo-bootstrap` | 3h | Vite+React+TS 생성, `web/src/{lib,components,features,app}` 폴더 |
| [W01-02](w01/W01-02-system-status.md) | 시스템 상태 슬라이스 (DB·트랜잭션·HTTP·SSE·캐시 골격·Orthanc·worker 상태 표시줄) | `feat/w01-02-system-status` | 6h | `lib/api.ts`, `lib/sse.ts`, `components/StatusBar` (DB·PACS·AI 노드·worker·실시간) |
| [W01-03](w01/W01-03-login.md) | 로그인 슬라이스 (사용자·세션·역할·로그인 화면·보조 고지 띠) | `feat/w01-03-login` | 5h | `features/auth/LoginPage`, `useMe`, `AuthGuard`, 고정 고지 띠 |

### [2주차 · 좌표·팬텀·PACS 왕복](w02/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W02-01](w02/W02-01-geometry-phantom.md) | 좌표 규약·팬텀·DICOM 변환·업로드 슬라이스 | `feat/w02-01-geometry-phantom` | 7h | 없음 — Orthanc Explorer(:8042)로 업로드 확인 (판독 목록은 W02-02) |
| [W02-02](w02/W02-02-pacs-roundtrip.md) | PACS 왕복 슬라이스 (Lua 전달·변경 감시·수신·참조 마스크 SEG 반환·실시간 판독 목록) | `feat/w02-02-pacs-roundtrip` | 8h | `features/worklist/WorklistPage` (도착·상태가 실시간으로 바뀜) |

### [3주차 · 판독 화면·라우팅](w03/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W03-01](w03/W03-01-viewer.md) | 판독 화면 슬라이스 (DICOMweb 프록시·메타 캐시·3면 뷰어·혈관 마스크 겹쳐 보기) | `feat/w03-01-viewer` | 8h | `features/viewer/ViewerPage`: 축상·관상·시상 + MIP, 마스크 토글, R/L 표시 |
| [W03-02](w03/W03-02-routing-rules.md) | 라우팅 규칙 슬라이스 (규칙 테이블·순수 평가기·거부 사유·운영 화면) | `feat/w03-02-routing-rules` | 6h | `features/ops/RoutingRulesPage`(규칙 버전·편집), 판독 목록에 `대상 아님` 사유 |

### [4주차 · 작업 큐·결과 상태 ★](w04/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W04-01](w04/W04-01-job-queue.md) | 작업 큐 슬라이스 ★ (상태 기계·임대·하트비트·재시도·운영 화면·동시성) | `feat/w04-01-job-queue` | 9h | `features/ops/JobsPage`(상태·단계·이력·재시도·취소), 판독 목록 단계 진행 |
| [W04-02](w04/W04-02-status-sr.md) | 결과 상태 슬라이스 (4종 결과·상태 SR·분석 실패 SR·판독 목록 배지) | `feat/w04-02-status-sr` | 6h | `components/OutcomeBadge`(4종 문구 고정, 초록 금지), 실패 행 최상단 정렬 |

### [5주차 · 비식별·원본 연결 ★](w05/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W05-01](w05/W05-01-deid.md) | 비식별 슬라이스 (프로필·가명 UID·phi 스키마·격리 폴더 정리·가짜 식별 정보 시험) | `feat/w05-01-deid` | 8h | 작업 상세에 비식별 요약(제거 태그 수·사설 태그 수·날짜 이동 여부) |
| [W05-02](w05/W05-02-uid-relink.md) | 원본 UID 재연결 슬라이스 ★ (4중 검증·전송 차단·동시 처리) | `feat/w05-02-uid-relink` | 7h | 작업 상세 '결과 연결 검증' 4항목(통과/실패), 운영 화면 E_RELINK 빨간 경고 |

### [6주차 · 분할 모델 학습·추론](w06/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W06-01](w06/W06-01-seg-train.md) | 분할 모델 학습 슬라이스 (매니페스트·환자 단위 분할·누수 검사·학습·ONNX 등록) | `feat/w06-01-seg-train` | 8h | `features/ops/ModelsPage` (모델 목록·해시·학습 데이터 요약, 읽기 전용) |
| [W06-02](w06/W06-02-seg-inference.md) | 분할 추론 슬라이스 (전처리·ONNX CPU 추론·품질 검사·SEG·재현성·진행률) | `feat/w06-02-seg-inference` | 7h | 판독 목록 단계별 진행률, 작업 정보에 단계 시간·모델 판, 고지 띠에 모델 판 |

### [7주차 · 동맥류 후보·해부학 필터·크기·SR ✚](w07/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W07-01](w07/W07-01-candidates.md) | 동맥류 후보 + 해부학 필터 슬라이스 (후보 생성·패치 분류·NMS·두개강 밖·정맥 위 제외·제외 사유) ✚v3.0 | `feat/w07-01-candidates` | 10h | 판독 목록 'AI 후보 n개 · 제외 m', 작업 정보 후보 표 [통과 | 해부학 필터로 제외됨] 탭 |
| [W07-02](w07/W07-02-measure-sr.md) | 크기·위치·후보 SR 슬라이스 (지름 측정·위치 라벨·TID 1500·제외됨 기록·화면 마커) | `feat/w07-02-measure-sr` | 7h | 뷰어 후보 마커, 후보 패널 + '해부학 필터로 제외됨 (m) ▸' 펼쳐 보기, 클릭 시 위치 이동 |

### [8주차 · 성능 평가(필터 전·후)·판독 검토 ✚](w08/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W08-01](w08/W08-01-eval-report.md) | 성능 평가 슬라이스 (필터 전·후 크기 구간별 민감도·건당 오탐·걸러진 진짜 병변·보고서·연구 화면) ✚v3.0 | `feat/w08-01-eval-report` | 7h | `features/research/EvalsPage`: 크기 구간별 **필터 전 | 필터 후 | 차이** 표, 걸러진 진짜 병변·사유별 표, FROC SVG |
| [W08-02](w08/W08-02-review.md) | 판독 검토 슬라이스 (확정·수정·기각·놓친 병변 추가·제외 후보 복원·개정·서명) | `feat/w08-02-review` | 8h | 후보 패널 [확정][수정][기각], 제외 목록 [후보로 복원], 놓친 병변 추가, 개정 이력, 서명 |

### [9주차 · 공통 MLOps 모듈 연결·모니터링 ✚](w09/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W09-01](w09/W09-01-model-gate.md) | 공통 MLOps 모듈 연결 슬라이스 (모델 원장 등록·변경 게이트·롤백 — PackVision 모듈 재사용) ✚v3.0 | `feat/w09-01-model-gate` | 8h | `ops/ModelsPage`: 원장 ID·게이트 결과(공통 모듈)·[활성화]·[이전 모델로 되돌리기], 모듈 화면 링크 |
| [W09-02](w09/W09-02-monitoring.md) | 검토 기반 모니터링 슬라이스 (기각률·복원률·점수 분포 드리프트 — 공통 모듈 연결) | `feat/w09-02-monitoring` | 5h | `features/research/MonitorPage`(주간 표·SVG 추세·공통 모듈 경보), 상태 표시줄 경보 배지 |

### [10주차 · 3D 보기·규제·사이버보안·릴리스 ✚](w10/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W10-01](w10/W10-01-3d-view.md) | 3D 혈관 보기 슬라이스 (마스크→메시·공통 3D 뷰어 twin-viewer·2D 위치 동기화) | `feat/w10-01-3d-view` | 6h | `features/three/VesselView`(twin-viewer 위 혈관 메시·후보 구·제외 후보, 클릭 시 2D 이동, WebGL 불가 시 2D 대체) |
| [W10-02](w10/W10-02-regulatory-trace.md) | 규제 문서·추적표·사이버보안 위협 분석·SBOM·모델 파일 서명 슬라이스 ✚v3.0 | `chore/w10-02-regulatory-trace` | 8h | `features/about/AboutPage`(사용 목적·한계·버전·활성 모델 서명 키·SBOM·위협 분석 링크) |
| [W10-03](w10/W10-03-release-v0.1.0.md) | 릴리스 점검·데모·v0.1.0 | `chore/w10-03-release-v0.1.0` | 3h | 데모 안내 배너(데모 모드일 때), 화면 전체 점검 |

## 핵심 점검 시점

| 시점 | 확인 | 미달 시 |
|---|---|---|
| 1주차 끝 | 로그인 + 상태 표시줄 실시간 | W02-01 팬텀을 P3·P4만 먼저 |
| 2주차 끝 | PACS 왕복 (참조 마스크 SEG) | W03-01 MIP 토글을 V1로 |
| **4주차 끝** | **worker 4개 × 1,000건 중복 0, 실패 SR 도착** | W04-02 SKIPPED 알림 SR을 V1로 |
| **5주차 끝** | **누수 0건, 연결 오류 0건** | 미루지 않는다 — 6주차를 줄인다 (W06-01 학습 epoch 축소) |
| 7주차 끝 | 후보 마커·SR, **해부학 필터 시험 통과** | W08-01 하위군 분석을 크기 구간만으로 (필터 전·후 비교는 빼지 않는다) |
| 9주차 끝 | 공통 모듈 게이트·롤백 | 모듈 미준비 → 사람이 대안 B 결정, W09-02 모니터링을 지표 표만으로 |
| **10주차 끝** | **v0.1.0 태그, 데모 녹화, 위협 분석·서명** | W10-01 3D 보기를 V1로 (사이버보안은 빼지 않는다) |
