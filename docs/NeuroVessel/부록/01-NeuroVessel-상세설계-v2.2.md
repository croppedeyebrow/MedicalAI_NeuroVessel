<!--
파일: docs/NeuroVessel/부록/01-NeuroVessel-상세설계-v2.2.md
목적: NeuroVessel 상세 설계 v2.2 (로드맵 `기획문서/부록/05-NeuroVessel-상세설계-v2.2.md` 사본). 기획서 v3.0과 다르면 v3.0을 따른다.
기능: 임상·규제 배경, DB DDL, API, 작업 상태 기계, 파이프라인, 결과 DICOM, 비식별 태그 표, 평가 지표, 위험 표, 시험 번호
연관:
  - docs/NeuroVessel/01-NeuroVessel-기획서.md — 기준 기획서 v3.0
  - docs/ai-tasks/00-공통규칙.md — 지시문서의 '상세설계 N장'이 이 문서의 장 번호
-->

> **부록 안내 (2026-12-13):** 이 문서는 NeuroVessel 상세 기획 v2.2(사용자 PC의 `P02_NeuroVessel 문서 모음` 원본)의 사본이다. 기준 기획서는 `기획문서/05-NeuroVessel-기획서.md`(v3.0)이고, 이 부록은 DB DDL·API·작업 상태 기계·결과 DICOM·비식별 태그 표 같은 상세 설계 참고용이다. v3.0에서 바뀐 것: W07-01 해부학 필터, W08-01 필터 전·후 보고, W09-01 공통 MLOps 모듈 연결(자체 게이트 대신), W10-02 사이버보안 위협 분석·모델 서명, 진행 순서 5번째, 개발 환경은 공통 개발 규칙. 사본의 'PharmaMES와 같다' 문구는 원본의 'WaferMES와 같다'를 바꾼 것이다.

<!--
파일: docs/NeuroVessel/01-NeuroVessel-기획서.md
목적: NeuroVessel의 기획 기준 문서. 요구사항(REQ)·위험(HAZ)·시험(TST) 번호의 출처.
기능: 임상·규제 배경, 시스템 구조, 데이터, DB, 파이프라인, 결과 DICOM, 비식별, 화면, 평가, 변경관리, 위험, 추적표, 일정 요약
연관:
  - docs/ai-tasks/README.md — 작업 지시문서 목록 (일정의 기준)
  - docs/ai-tasks/00-공통규칙.md — 개발·커밋 규칙
  - docs/ai-tasks/01-아키텍처.md — 최종 구조·ERD·파일 구조
  - CLAUDE.md — AI 세션 안내
-->

# NeuroVessel — 뇌혈관 CT·MRI AI 분석과 의료 현장 적용 (상세 기획 v2.2)

> **현업 문제와 해결안 (로드맵 v2.5):** `문제해결기획/05-NeuroVessel-문제해결.md` — 핵심 문제(AI 오탐·자동화 편향) 해결안 4개를 비교해 **해부학 기반 오탐 후처리** 하나를 v2.3 제안으로 정리. 이 원본(v2.2)은 바꾸지 않았다.
>
> **로드맵 v2.6~v2.7 변경 (이 원본에는 직접 반영 필요):** 진행 순서 2번째 → **5번째**(BioSoftSensor 다음, 의료 공고가 오면 앞당김). 모델 변경 게이트·모니터링에 **공통 MLOps 모듈**(PackVision에서 먼저 구축, 라벨 없는 대리 지표 감시) 연결. 규제 문서에 **의료기기 사이버보안** 항목 추가.

> 뇌혈관 CTA·MRA 영상에서 혈관을 분할하고 뇌동맥류 의심 부위를 찾아,
> 판독의가 최종 판단하도록 돕는 진단 보조 소프트웨어를 실제 병원 흐름과 국내 규제에 맞춰 설계한다.

| 항목 | 내용 |
|---|---|
| 분야 | 의료 AI + 의료기기 소프트웨어 |
| 우선순위 | P1 · 다섯 번째 대표작 (PharmaMES → LineSim V1 → PackVision → BioSoftSensor 다음, 공통 MLOps 모듈 재사용) |
| 목표 직무 | 의료 AI 개발자, 의료영상 플랫폼 개발자, 의료기기 SW 인허가·품질 |
| 언어 | Python(영상 처리·AI·결과 DICOM), Go(수신·라우팅·작업·검토 API), C++(측정된 병목만), TypeScript(판독 보조 화면) |
| 하드웨어 | 필요 없음 (CPU 추론. 학습만 필요하면 무료 GPU 노트북 사용) |
| 개발 방식 | AI와 함께 코딩, 작업 지시서(md) 단위 수직 슬라이스, 작업마다 브랜치 |
| 개발 환경 | **Windows 네이티브 + PowerShell 7 + Docker Desktop**(DB·Orthanc), Taskfile, CI ubuntu — PharmaMES와 같음 (§8.4) |
| 기본 브랜치 | **master** (작업 브랜치는 master에서 분기, master로 PR) — §8.5 |
| 기간 | 10주·22개 작업 (BioSoftSensor 이후 착수, 2027 가을 목표) — §22, `docs/ai-tasks/README.md` |

### 문서 변경 이력

| 판 | 날짜 | 내용 |
|---|---|---|
| v1 | 2026-12 | 개요·범위·단계 |
| v2 | 2026-12-05 | 데이터 계획 수정(ADAM → Lausanne 공개 데이터), DB·API·상태 기계·결과 DICOM·평가·위험·작업 지시서 상세화 |
| v2.1 | 2026-12-05 | Windows 네이티브 개발, 기본 브랜치 master (Docker 제거·Garnet은 잘못된 가정 — v2.2에서 바로잡음) |
| v2.2 | 2026-12-05 | WaferMES 실제 구성에 맞춤: Windows 네이티브 + Docker Desktop(DB·Orthanc), CI ubuntu, Redis 없음(메모리 캐시 + NOTIFY), 단일 Go 바이너리(serve·gateway), 커밋 전략, 작업 번호 `WNN-NN`(22개 지시문서), 시험 번호 추가 |
| v2.3 | 2026-12-13 | 로드맵 v3.0 반영: 다섯 번째 대표작(BioSoftSensor 다음), 공통 MLOps 모듈 재사용, 개발 환경 기준을 PharmaMES로 (PharmaMES가 WaferMES 저장소 구성을 이어받음) |

---

## 0. v1 대비 바뀐 점 (먼저 읽기)

1. **동맥류 주 데이터 교체: ADAM → OpenNeuro Lausanne TOF-MRA(ds003949).**
   ADAM은 기밀유지 서약을 해야 받을 수 있고, 챌린지 외 목적의 연구나 다른 모델 학습에 쓰지 못하게 제한한다. 포트폴리오로 공개할 수 없으니 주 데이터로 부적합하다.
   Lausanne 데이터는 CC0이고, 284명(환자 157명·동맥류 198개, 대조군 127명) 규모로 공개 TOF-MRA 동맥류 데이터 중 가장 크다.
2. **데이터 누수 위험 발견.** TopCoW 공개본에는 Lausanne 데이터의 대조군 MRA 20건이 들어 있다. 분할 학습(TopCoW)과 검출 평가(Lausanne)가 같은 사람을 공유할 수 있으므로, 영상 해시와 유사도 검사로 겹치는 사람을 찾아 한쪽에서 뺀다(§9.4).
3. **TopCoW 이용 조건 확정.** 출처를 밝히면 비상업 용도로 자유롭게 쓸 수 있고, 상업 용도는 데이터 소유자 허락이 필요하다. 포트폴리오는 비상업이므로 문제없고, README에 출처를 적는다.
4. **수신 구조를 Orthanc 두 대로 변경.** Go로 DICOM 통신(DIMSE)을 직접 구현하지 않고, "병원 PACS 역할" Orthanc와 "AI 게이트웨이 역할" Orthanc를 따로 두어 실제 병원처럼 C-STORE로 영상이 오가게 한다. Go는 게이트웨이 Orthanc의 변경 이벤트를 받아 라우팅·작업을 맡는다(§6).
5. **"후보 없음 / 분석 실패 / 분석 대상 아님"을 결과에서 구분.** 셋을 섞으면 판독의가 실패를 "이상 없음"으로 오해할 수 있다. 위험 분석의 핵심 항목이다(§15).

---

## 1. 한 줄 정의와 사용 목적 (초안)

**한 줄 정의:** PACS에서 받은 뇌 TOF-MRA·CTA 영상에서 혈관을 분할하고 뇌동맥류 의심 위치·크기를 표시해, 결과를 DICOM으로 PACS에 돌려주는 판독 보조(CADe) 소프트웨어.

**사용 목적 문구 초안 (docs/regulatory/intended-use.md)**

> 본 소프트웨어는 성인의 뇌 TOF-MRA 또는 CTA 영상을 분석하여 뇌동맥류로 의심되는 부위의 위치와 추정 크기를 표시함으로써, 영상의학과 전문의의 판독을 보조한다. 본 소프트웨어는 진단을 내리지 않으며, 결과가 없다는 것이 동맥류가 없다는 뜻이 아니다. 최종 판단은 의사가 원본 영상을 직접 검토하여 내린다.

| 항목 | 값 |
|---|---|
| 대상 영상 | 성인 뇌 TOF-MRA (V1~V2), 뇌 CTA (심화) |
| 대상 질환 | 비파열 뇌동맥류 (파열·출혈 판정 아님) |
| 사용자 | 영상의학과 전문의 (판독 화면), 운영자 (라우팅·모니터링) |
| 사용 환경 | 병원 내부망, PACS 연동 |
| 역할 | 보조 표시(CADe). 분류·진단(CADx), 치료 권고, 판독문 작성 없음 |
| 제외 대상 | 소아, 시술 후 코일·클립이 있는 영상(금속 인공물), 기준 미달 영상(§7.2) |

---

## 2. 왜 만드나

- 뇌동맥류는 터지면 지주막하출혈로 이어질 수 있어, 영상에서 작은 동맥류를 놓치지 않는 것이 중요하다. 작은 동맥류(5mm 미만)는 MRA에서 판독의 민감도가 낮게 보고된 연구도 있다.
- 국내에는 이미 허가받은 제품이 있다. 이 프로젝트는 그 제품들이 거치는 **병원 연동 흐름, 성능 평가 방식, 규제 문서 구조**를 직접 따라가 보는 것이 목적이다.

**국내 사례 (공개 보도)**

- 딥노이드 '딥뉴로': 뇌 MRA에서 뇌동맥류를 검출하는 진단 보조 소프트웨어. 2020년 허가, 2023년 혁신의료기술 지정. 허가 근거 연구에서 TOF MRA 기준 민감도 91.11%, 특이도 93.91%
- 퍼플에이아이: 혈관 CT 영상에서 뇌동맥류 의심 부위를 자동 검출하는 솔루션으로 3등급 의료기기 허가 (2025). 국내 첫 CT 기반 뇌동맥류 진단 AI

**이 프로젝트가 보여 주는 것 (면접에서 말할 세 문장)**

1. "공개 데이터로 모델을 만든 데서 끝나지 않고, PACS → AI → PACS 왕복과 결과 DICOM(SEG·SR)까지 병원 연동을 재현했다."
2. "성능을 환자 단위·병변 단위·크기 구간별로 나눠 신뢰구간과 함께 보고했고, 데이터 누수를 직접 찾아 막았다."
3. "요구사항–위험–시험–결과를 추적표로 연결하고, 모델 교체를 변경관리 계획서 절차로 검증·롤백했다."

---

## 3. 시작 전에 알아야 할 임상·영상 지식

### 3.1 뇌동맥류 기본

| 개념 | 요점 | 프로젝트에서 쓰는 곳 |
|---|---|---|
| 호발 위치 | 윌리스 고리(Circle of Willis) 주변: 전교통동맥(ACom), 후교통동맥(PCom) 분지부, 중대뇌동맥(MCA) 분지부, 내경동맥(ICA), 기저동맥(BA) 끝 | 후보 탐색 영역 제한, 위치 라벨 |
| 모양 | 혈관 벽이 주머니처럼 부푼 것(낭상)이 대부분. 분지부에 잘 생김 | 후보 생성 규칙(분지부·국소 팽대) |
| 크기 | 최대 지름으로 보고. 작을수록 놓치기 쉬움 | 크기 구간: 3mm 미만 / 3~7mm / 7mm 이상 |
| 혼동 요인 | 혈관 고리(loop), 누두(infundibulum), 혈관 겹침 | 오탐 분석 범주 |

### 3.2 TOF-MRA와 CTA

| 항목 | TOF-MRA | CTA |
|---|---|---|
| 원리 | 흐르는 혈액 신호를 밝게 (조영제 없음) | 정맥 조영제 주사 후 CT |
| 장점 | 방사선·조영제 없음, 추적 검사에 적합 | 빠름, 응급에 흔함, 공간 해상도 좋음 |
| 단점 | 느린 흐름·와류 부위 신호 소실 | 방사선, 조영제, 뼈(두개저)와 혈관 구분 어려움 |
| 화소값 | 장비마다 단위 없는 신호 → 정규화 필요 | HU(하운스필드) → 창(window) 고정 가능 |
| 프로젝트 순서 | 먼저 (데이터·라벨 많음) | 심화에서 추가 |

### 3.3 좌표계 (실수가 가장 많은 곳)

- DICOM 환자 좌표계는 **LPS**(+x 환자 왼쪽, +y 뒤쪽, +z 머리 쪽). NIfTI·ITK-SNAP·MONAI는 보통 **RAS** 기준으로 다룬다.
- 화소 인덱스 → 물리 좌표는 `ImagePositionPatient + ImageOrientationPatient × PixelSpacing`으로 계산한다. 슬라이스 간격은 `SliceThickness`가 아니라 **인접 슬라이스 위치 차이**로 구한다.
- 이 프로젝트의 원칙: **내부 계산은 모두 LPS 물리 좌표(mm)**, 화소 인덱스는 입출력 경계에서만 쓴다. 좌우가 뒤바뀌는 오류는 위험 분석의 HAZ-05로 관리한다.

---

## 4. 실제 의료 현장 흐름

### 4.1 전체 흐름

```mermaid
flowchart LR
    ORDER["진료의 검사 처방"] --> SCAN["촬영<br/>CTA 또는 TOF-MRA"]
    SCAN --> PACS["PACS 저장<br/>DICOM"]
    PACS -->|"DICOM 전송"| AI["AI 분석 서버"]
    AI -->|"결과 DICOM<br/>SEG·SR·보조 영상"| PACS
    PACS --> READ["영상의학과 판독<br/>AI 결과 참고"]
    READ --> REPORT["판독문 작성<br/>의사 최종 판단"]
    REPORT --> EMR["전자의무기록"]
```

| 단계 | 실제로 일어나는 일 | 이 프로젝트에서 구현 |
|---|---|---|
| 촬영 | CTA 또는 TOF-MRA | 공개 데이터 NIfTI를 DICOM으로 변환해 사용 (§9.3) |
| 저장 | PACS에 DICOM으로 저장 | pacs (병원 PACS 모사) |
| AI 분석 | PACS가 규칙에 맞는 영상을 AI 노드로 C-STORE, 결과를 다시 C-STORE | pacs → ainode → Go 게이트웨이 → Python worker → 결과 C-STORE |
| 판독 | 판독의가 원본과 AI 결과를 함께 보고 판단 | 웹 판독 보조 화면 (원본·혈관 마스크·후보 표시, 확정·수정·기각) |
| 보고 | 판독문은 의사가 작성 | AI는 후보와 근거만 제시, 판독문 자동 작성 없음 |

### 4.2 DICOM 수준 시퀀스

```mermaid
sequenceDiagram
    participant MOD as 촬영장비(모사: 업로드 스크립트)
    participant PACS as pacs (AET: PACS)
    participant AIN as ainode (AET: NVAI)
    participant GW as gateway (Go)
    participant DB as PostgreSQL
    participant WK as worker (Python)
    participant UI as 판독 화면

    MOD->>PACS: C-STORE (원본 시리즈)
    PACS->>PACS: Lua OnStableStudy: Modality MR/CT 이면 전달
    PACS->>AIN: C-STORE (원본 시리즈)
    AIN-->>GW: /changes StableSeries 이벤트 (폴링)
    GW->>GW: 라우팅 규칙 평가 (§7.2)
    alt 대상 아님
        GW->>DB: job=SKIPPED (사유 코드)
        GW->>PACS: "분석 대상 아님" SR C-STORE (설정 시)
    else 대상
        GW->>GW: 시리즈 내려받기 → 격리 폴더
        GW->>DB: job=QUEUED (stage=DEID)
        WK->>DB: SKIP LOCKED로 작업 가져오기
        WK->>WK: 비식별 → 전처리 → 분할 → 검출 → 측정
        WK->>WK: SEG·SR 생성 (원본 UID 재연결)
        WK->>AIN: 결과 업로드 (REST)
        AIN->>PACS: C-STORE (SEG·SR)
        WK->>DB: job=RESULT_SENT
    end
    UI->>PACS: DICOMweb로 원본·결과 조회 (Go 프록시 경유)
    UI->>GW: 후보 확정·수정·기각 (neurovessel serve)
```

**AI의 역할 = 판독 보조 (CADe)**

- 의심 부위를 표시해 놓치는 것을 줄이는 것이 목적이다.
- 진단과 치료 결정은 의사가 한다. 화면 상단 고정 문구, SR 안의 문구, 사용자 설명서에 모두 명시한다.

---

## 5. 국내 규제와 설계 입력

이 프로젝트는 인허가를 받지 않는다. 다만 **실제 제품이라면 거쳐야 할 규제 요구를 설계 입력으로 삼아** 문서와 기능을 만든다.

### 5.1 법·제도 → 할 일

| 법·제도 | 내용 | 이 프로젝트에서 하는 일 | 산출 문서 |
|---|---|---|---|
| 디지털의료제품법 | 2024년 1월 23일 제정, 2025년 1월 24일 시행. 인공지능 기술 등이 적용된 디지털의료기기를 별도로 분류·관리 | 제품이라면 어떤 등급·분류에 해당할지 검토 메모 | classification-memo.md |
| 디지털의료기기 분류·등급 규정 | 식약처 고시. 분류와 등급 지정 기준 | 사용 목적 문구와 위험도 근거 정리 | intended-use.md |
| 인공지능 디지털의료기기 허가·심사 가이드라인 | AI 적용 디지털의료기기의 허가·심사 기준 | 성능 평가 계획서·보고서 (데이터, 지표, 하위군) | performance-eval-plan.md / -report.md |
| 디지털의료기기 변경관리 계획서 허가·심사 가이드라인 | 2026년 6월 26일 제정. 허가 후 예상되는 변경을 미리 승인받으면 추가 허가 없이 반영 | 모델 재학습을 변경관리 계획서 형식으로 작성, 검증 게이트·롤백 구현 | change-control-plan.md |
| 디지털의료기기 표시기재 가이드라인 | 소프트웨어 버전정보 기재 요령 등 (2026년 6월 개정) | 화면·SR에 SW 버전, 모델 버전 표시 | dicom-conformance.md |
| 인공지능기본법 | 2026년 1월 22일 시행. 고영향 인공지능 규율 | 고영향 AI 해당 여부 검토(설명, 사람의 감독, 기록) | ai-basic-act-review.md |
| 개인정보보호법 (가명정보) | 의료 데이터의 가명처리·결합 | 비식별 공개 데이터만 사용, DICOM 비식별 기능 | deid-profile.md |
| 생명윤리법 (IRB) | 사람 대상 연구 심의 | 병원 데이터를 쓰지 않으므로 해당 없음. 실제 사용 시 IRB 필요 명시 | data-governance.md |
| 국제 표준 | IEC 62304, ISO 14971, IEC 62366-1, ISO 13485 | 문서 구조 참고, 적합성 주장 없음 | sw-lifecycle.md 등 |

**최근 동향:** 식약처가 2026년 10월에 디지털의료기기 허가·심사 설명회를 열었다는 내용은 착수 시 원문을 다시 확인한다. 가이드라인은 식약처 누리집 '법령/자료 → 공무원지침서/민원인안내서'에서 최신 판을 내려받아 `docs/regulatory/refs/`에 판 번호와 함께 기록한다.

### 5.2 규제 요구 → 요구사항 ID

모든 요구사항은 ID를 가지고, 코드 파일 머리 주석·시험·위험 항목이 이 ID를 참조한다(§19 추적표).

| ID | 요구사항 | 근거 |
|---|---|---|
| REQ-ING-001 | PACS가 보낸 시리즈를 손실 없이 수신하고, 수신 건마다 작업 기록을 남긴다 | 연동 |
| REQ-RTE-001 | 대상 기준(§7.2)에 맞지 않는 시리즈는 분석하지 않고 사유 코드를 남긴다 | 사용 목적, HAZ-06 |
| REQ-DEID-001 | 분석용 사본과 로그에는 직접 식별 정보가 없어야 한다 | 개인정보, HAZ-08 |
| REQ-DEID-002 | 결과 DICOM은 원본 Study·Series에 정확히 연결되어야 한다 | HAZ-04 |
| REQ-SEG-001 | 혈관 마스크를 원본과 같은 물리 좌표로 출력한다 | HAZ-05 |
| REQ-DET-001 | 동맥류 후보마다 위치(LPS mm), 추정 지름, 신뢰 점수, 위치 라벨을 출력한다 | 사용 목적 |
| REQ-OUT-001 | 결과 상태를 "후보 있음 / 후보 없음 / 분석 실패 / 대상 아님" 네 가지로 구분해 SR에 기록한다 | HAZ-07 |
| REQ-OUT-002 | SR에 SW 버전·모델 버전·"보조 목적" 문구를 넣는다 | 표시기재, 인공지능기본법 |
| REQ-VIEW-001 | 판독 화면 상단에 "AI 결과는 보조 정보이며 최종 판단은 의사가 한다"를 항상 표시한다 | HAZ-10 |
| REQ-REV-001 | 판독의의 확정·수정·기각을 개정 단위로 지우지 않고 저장한다 | 사람의 감독, 기록 |
| REQ-MDL-001 | 새 모델은 변경관리 계획서의 검증 게이트를 통과해야 활성화된다 | 변경관리, HAZ-09 |
| REQ-MDL-002 | 이전 모델로 10분 안에 되돌릴 수 있다 | 변경관리 |
| REQ-AUD-001 | 누가 언제 무엇을 했는지 감사 로그에 남는다 (식별 정보 제외) | 기록 |
| REQ-PERF-001 | 같은 입력·모델·전처리로 재실행하면 결과가 같다 | 재현성 |
| REQ-NFR-001 | CPU 4코어 기준 한 검사 분석 5분 이내 (목표) | 판독 지연, HAZ-11 |
| REQ-SEC-001 | 역할 기반 접근 통제, DICOMweb는 인증된 프록시로만 노출 | 사이버보안 |

---

## 6. 시스템 구조

### 6.1 구성도

```mermaid
flowchart LR
    subgraph Hospital["병원 영역 (모사, Docker)"]
        UP["tools.upload<br/>합성 촬영 장비"] -->|"REST 업로드"| PACS["pacs (Orthanc)<br/>AET PACS :4242 / :8042"]
    end
    subgraph AIZone["AI 영역"]
        AIN["ainode (Orthanc, Docker)<br/>AET NVAI :4243 / :8043"]
        GW["neurovessel gateway (Go)<br/>변경 감시·라우팅·수신·임대 회수"]
        Q[("PostgreSQL (Docker)<br/>작업 큐·메타·검토·감사·NOTIFY 버스")]
        WK["python -m nvworker run<br/>비식별·분석·결과 DICOM"]
        FS[("C:\nv-run<br/>quarantine / work / models")]
        API["neurovessel serve (Go)<br/>REST·SSE·DICOMweb 프록시·메모리 캐시"]
    end
    WEB["판독 보조 화면<br/>React + Cornerstone3D"]

    PACS -->|"C-STORE (Lua 전달)"| AIN
    AIN -->|"/changes"| GW
    GW --> FS
    GW --> Q
    Q -->|"NOTIFY nv_jobs"| WK
    WK --> FS
    WK -->|"결과 업로드"| AIN
    AIN -->|"C-STORE SEG·SR"| PACS
    WK -->|"nv_publish"| Q
    Q -->|"NOTIFY nv_events"| API
    WEB --> API
    API -->|"DICOMweb"| PACS
```

### 6.2 실행 구성 (PharmaMES와 같은 방식: Windows 네이티브 + Docker Desktop)

| 구성 | 실행 방식 | 포트 | 역할 |
|---|---|---|---|
| `db` | Docker (`deploy/compose.dev.yml`), postgres:16 | 55433 | 작업 큐, 메타, 검토, 감사, NOTIFY 버스 |
| `pacs` | Docker, Orthanc (태그 고정) | 4242 DIMSE, 8042 HTTP | 병원 PACS 모사, DICOMweb |
| `ainode` | Docker, Orthanc (같은 태그) | 4243 DIMSE, 8043 HTTP | AI 노드 (수신·송신 창구) |
| `neurovessel serve` | Windows 네이티브 Go | 8090 | REST·SSE·DICOMweb 프록시·메모리 캐시 |
| `neurovessel gateway` | Windows 네이티브 Go | — | 변경 감시, 라우팅, 수신, 임대 회수, 정리, 모니터링 집계 |
| `python -m nvworker run` | Windows 네이티브 Python 3.11 (`worker\.venv`) | — | 파이프라인 실행 (여러 개 가능) |
| web | Node + Vite | 5174 | 판독 보조 화면 |

- 포트는 PharmaMES(DB 55432, 서버 8080, Vite 5173)와 겹치지 않게 잡아 두 프로젝트를 동시에 띄울 수 있다.
- **Redis 없음.** 서버 캐시는 프로세스 메모리 + DB NOTIFY 무효화, 진행 상황은 같은 NOTIFY 버스로 전달한다 (PharmaMES와 같은 결정, 01-아키텍처 3장).
- 메모리 예산: Docker(PostgreSQL 300MB + Orthanc 2대 각 300MB) + worker 2~3GB(추론 시). Docker Desktop 메모리 6GB 이상 권장.

### 6.3 언어 분담 이유

| 구성 | 언어 | 이유 |
|---|---|---|
| `neurovessel serve`·`gateway` (Go 단일 바이너리) | Go | 장시간 동작, 동시성, 단일 바이너리 배포. 병원 연동 서비스는 죽지 않는 것이 우선 |
| worker, ml | Python | pydicom·SimpleITK·highdicom·MONAI·ONNX Runtime 생태계 |
| native | C++ (pybind11) | 프로파일링으로 확인된 병목만. 후보: 3D 골격화(중심선), 연결 요소 라벨링, 마스크→메시 |
| web | TypeScript | Cornerstone3D(의료영상 뷰어 라이브러리), Three.js(3D) |

C++는 "측정 후 도입" 원칙: `tools/profile/`에서 py-spy 결과로 단계별 시간을 기록하고, 한 단계가 전체의 30% 이상이면서 순수 Python/NumPy로 개선이 안 될 때만 옮긴다. 옮긴 뒤 같은 입력에서 결과가 비트 단위로 같은지 시험한다.

---

## 7. 핵심 시나리오 상세

### 7.1 시나리오 ① PACS에서 분석 요청

1. upload-tool이 합성 DICOM 시리즈를 pacs로 C-STORE한다.
2. pacs의 Lua 스크립트(`deploy/orthanc/pacs-forward.lua`)가 `OnStableStudy`에서 Modality가 MR 또는 CT이면 NVAI로 전달한다. (실제 PACS의 "자동 라우팅" 기능을 모사. 거친 1차 필터)
3. gateway가 ainode의 `/changes`를 2초 간격으로 폴링해 `StableSeries` 이벤트를 받는다. 마지막으로 처리한 변경 번호를 DB(`gateway_cursor`)에 저장해 재시작해도 빠짐·중복이 없다.
4. gateway가 시리즈 태그를 읽어 라우팅 규칙(§7.2)을 평가한다.
5. 대상이면 시리즈를 격리 폴더로 내려받고, 파일 개수·크기·해시를 기록한 뒤 `job`을 만든다. 대상이 아니면 `SKIPPED`와 사유 코드를 남긴다.

### 7.2 라우팅 규칙 (2차 필터, DB `routing_rule` 테이블)

| 규칙 | 조건 | 실패 사유 코드 |
|---|---|---|
| 영상 종류 | Modality ∈ {MR, CT} | RT_MODALITY |
| MR 기법 | MR이면 SeriesDescription 정규식 `(?i)tof|mra|angio` 또는 ScanningSequence에 GR 포함 | RT_NOT_TOF |
| CT 조영 | CT이면 ContrastBolusAgent 존재 또는 SeriesDescription `(?i)cta|angio` | RT_NOT_CTA |
| 부위 | BodyPartExamined ∈ {HEAD, BRAIN} 또는 비어 있으면 설명 문구로 판단 | RT_BODYPART |
| 해상도 | 슬라이스 간격 ≤ 1.0mm, 면내 화소 ≤ 0.8mm | RT_RESOLUTION |
| 범위 | 슬라이스 수 ≥ 60 | RT_COVERAGE |
| 나이 | PatientAge ≥ 18Y (없으면 통과, 경고) | RT_PEDIATRIC |
| 중복 | 같은 SeriesInstanceUID가 24시간 안에 성공 처리됨 | RT_DUPLICATE |

규칙은 코드가 아니라 DB 행으로 관리하고(우선순위, 활성 여부, 버전), 평가 결과 전체를 `routing_decision` JSON으로 작업에 남긴다. 규칙을 바꾸면 감사 로그에 기록된다.

### 7.3 시나리오 ② 분석과 결과 반환

| 단계(stage) | 하는 일 | 실패 시 |
|---|---|---|
| DEID | 격리 폴더 원본 → 비식별 사본(work/), UID 가명화, 원본 삭제 | 재시도 3회 후 FAILED_FINAL |
| LOAD | 시리즈 → 3D 볼륨(SimpleITK), 방향·간격 검증, 해시 | 손상 파일이면 즉시 FAILED_FINAL |
| PREPROCESS | LPS 정렬, 0.5mm 등방 재표본, 강도 정규화, 뇌 영역 crop | — |
| SEGMENT | 혈관 분할(이진) + 윌리스 고리 다중 클래스(V2) | 혈관 부피가 기준 밖이면 품질 경고 |
| DETECT | 후보 생성 → 패치 분류 → 점수 임계값 | — |
| MEASURE | 후보별 추정 지름, 위치 라벨 | — |
| EXPORT | SEG·SR 생성, 원본 UID 재연결, 검증(dciodvfy 대체: highdicom 검증 + pydicom 재읽기) | 재시도 |
| SEND | ainode에 업로드 → PACS로 C-STORE, 응답 확인 | 지수 백오프 재시도 5회 |

어느 단계든 최종 실패하면 **"분석 실패" SR**을 만들어 PACS로 보낸다. 판독의는 이 검사를 AI 없이 판독해야 한다는 것을 PACS에서 바로 알 수 있다. 실패 SR조차 못 보내면 운영자 알림(대시보드 빨간 표시 + 로그)으로 넘어간다.

### 7.4 시나리오 ③ 판독의 검토

- 판독 화면에서 검사를 열면 원본, 혈관 마스크(반투명), 후보 마커가 보인다.
- 후보마다 **확정 / 수정 / 기각** 중 하나를 고른다.
  - 수정: 중심 위치를 끌어 옮기거나 지름을 고친다.
  - 기각: 사유 코드 선택(혈관 고리, 누두, 겹침, 인공물, 기타 + 메모).
  - 판독의가 직접 찾은 병변은 **추가(놓친 병변)** 로 기록한다 → 놓침 모니터링 데이터.
- 저장할 때마다 `review_revision`에 새 행이 생긴다(덮어쓰기 없음).
- 판독의가 후보를 하나도 보지 않고 검사를 닫으면 "미검토"로 남는다(자동화 편향 지표).

### 7.5 시나리오 ④ 모델 변경

1. 새 모델을 학습하고 ONNX로 내보낸다. `model_version`에 `CANDIDATE` 상태로 등록(파일 해시, 학습 데이터 매니페스트 해시, 학습 설정).
2. `ml/gate/run_gate.py`가 고정 평가셋으로 성능을 재고 변경관리 계획서의 하한과 비교한다(§16.4).
3. 통과하면 운영자가 `ACTIVE`로 전환한다(감사 로그). 이전 모델은 `RETIRED`가 아니라 `STANDBY`로 둔다.
4. 롤백 시험: 활성 모델을 이전 판으로 되돌리고, 같은 입력의 결과가 이전 판 결과 해시와 같은지 확인한다.

---
## 8. 저장소 구조와 개발 원칙

### 8.1 개발 원칙 (PharmaMES와 동일하게 적용)

1. **모든 파일 머리에 목적·기능·연관 파일·요구사항 ID를 주석으로 쓴다.** 의료기기 SW에서는 "이 코드가 어떤 요구사항과 위험을 위해 존재하는지"가 추적표의 출발점이므로, PharmaMES 원칙에 요구사항·위험 ID 줄을 더한다.
2. **ORM 지양.** Go는 `pgx` + 직접 쓴 SQL, Python은 `psycopg` + 직접 쓴 SQL. 쿼리는 `db/queries/*.sql`에 이름을 붙여 모으고, 코드에서 이름으로 불러 쓴다.
3. **수직 슬라이스.** 한 작업 지시서 안에서 DB 마이그레이션 → 백엔드(Go/Python) → 캐시(서버 메모리 + NOTIFY 무효화) → 통신(REST/SSE/DICOM) → 화면까지 끝까지 연결해 실제로 동작하는 상태로 마친다.
4. **작업 지시서(md)마다 브랜치.** `docs/ai-tasks/w05/W05-02-uid-relink.md` ↔ 브랜치 `feat/w05-02-uid-relink`. 브랜치는 항상 **master**에서 따고 master로 PR한다(§8.5). 지시서에는 완료 조건과 시험 ID가 있고, PR 설명에 지시서 링크를 단다.
5. **AI와 함께 코딩하되 검증은 사람이.** AI에게 지시서 하나를 통째로 주고, 결과는 시험과 직접 읽기로 확인한다. 좌표 변환·UID 연결·비식별 코드는 반드시 한 줄씩 읽는다(위험 직결).
6. **식별 정보는 코드 경로에서 출력 금지.** 로그 함수는 태그 값을 받지 않고 내부 ID만 받는다. 린트 규칙으로 `PatientName`, `PatientID` 문자열이 로그 호출 인자로 들어가면 실패시킨다.

### 8.2 머리 주석 형식

PharmaMES와 같은 네 키(`파일:` `목적:` `기능:` `연관:`)를 쓰고, `연관:` 안에 **`- 요구사항: REQ-… / HAZ-… / TST-…`** 줄을 필수로 더한다. 형식별 예시와 검사 규칙은 `docs/ai-tasks/00-공통규칙.md` 6장, 검사기는 `scripts/check_headers.py`(PharmaMES 검사기를 가져와 규칙 추가). `scripts/trace_check.py`가 이 줄을 모아 추적표의 '구현' 열을 채운다 (§20).

### 8.3 저장소 트리

전체 구조와 작업별로 만드는 파일 목록은 `docs/ai-tasks/01-아키텍처.md` 6장이 기준이다. 요약:

```
cmd/neurovessel/     serve | gateway | migrate | seed | models | monitor
internal/            platform, app, pacs, gateway, routing, jobs, results, review, models, monitor, research, seed
db/                  migrations, queries (sqlc)
worker/nvworker/     runner, stages, deid, dicomout, detect, geometry, sql
ml/nvml/             manifest, split, leakage, train, eval, gate
tools/               phantom, nifti2dcm, upload, fakephi
deploy/              compose.dev.yml, orthanc/
web/src/             lib, components, features
test/ scripts/ docs/
```

### 8.4 개발 환경 (PharmaMES와 같다)

| 항목 | 값 |
|---|---|
| 로컬 | Windows 네이티브 + PowerShell 7.4 + Docker Desktop(Linux 컨테이너). WSL에서 개발하지 않는다 |
| 컨테이너 | PostgreSQL, Orthanc 2대, 시험 DB(testcontainers), sqlc |
| 명령 실행기 | Taskfile (`task`) — bash 스크립트 없음 |
| CI | GitHub Actions ubuntu-latest (go·python·web·headers·stack) |
| 경로 | 코드 `C:\Dev\sideproject\Engineering\NeuroVessel`, 데이터 `C:\nv-data`, 실행 `C:\nv-run` (모두 영문·OneDrive 밖) |
| 줄바꿈·경로 표기 | 저장소 LF, 문서·코드 경로 `/` |

설치·점검 명령은 `docs/ai-tasks/00-초기설정-명령.md`. Windows 특유의 문제(경로 길이, 열린 파일 삭제 실패, 한글 경로)는 그 문서 12장과 각 작업 문서의 '주의할 점'에 있다.

### 8.5 브랜치·커밋 전략 (PharmaMES와 같다, 전문은 00-공통규칙 2장)

| 규칙 | 내용 |
|---|---|
| 기본 브랜치 | `master` (보호: 직접 push 금지, PR + CI 녹색 후 병합) |
| 작업 브랜치 | `{feat|test|chore}/wNN-NN-설명` — 지시문서 하나 = 브랜치 하나 = PR 하나, 최신 master에서 |
| 커밋 | Conventional Commits, 요약은 한국어 `feat(dicomout): 원본 UID 재연결 4중 검증 추가`, scope = 패키지 이름, 시험 커밋 먼저 |
| 추적 꼬리말 (추가 규칙) | 위험 통제 파일(헤더에 `HAZ-`)을 바꾸는 커밋은 본문 끝 `Refs: REQ-…, HAZ-…, TST-…` |
| PR | 제목 `[WNN-NN] 제목`, Squash merge, 병합 뒤 브랜치 삭제 |
| 태그 | `v0.1.0`만. 모델 버전은 `model_version`에 코드 SHA·데이터 해시·ONNX 해시로 기록 |

```mermaid
gitGraph
    commit id: "chore: 저장소 시작"
    branch chore/w01-01-repo-bootstrap
    commit id: "chore(deploy)"
    commit id: "ci"
    checkout master
    merge chore/w01-01-repo-bootstrap id: "[W01-01] #1"
    branch feat/w01-02-system-status
    commit id: "test(platform)"
    commit id: "feat(platform)"
    checkout master
    merge feat/w01-02-system-status id: "[W01-02] #2"
```

각 작업 문서의 '커밋 계획' 절에 그 작업의 커밋 순서가 구체적으로 있다.

## 9. 데이터 구성

### 9.1 데이터 목록

| 데이터 | 내용 | 라벨 | 이용 조건 | 용도 |
|---|---|---|---|---|
| TopCoW (Zenodo 영구 기록) | 같은 환자의 CTA·MRA 쌍, 학습용 125쌍 | 윌리스 고리 13개 혈관 구성요소 화소 단위 라벨 | 출처 표기 시 비상업 자유 이용, 상업 이용은 소유자 허락 | 혈관 분할 학습·평가, 위치 라벨 |
| Lausanne TOF-MRA (OpenNeuro ds003949) | 284명: 환자 157명(동맥류 198개), 대조군 127명 | 동맥류 위치·크기 (약한 라벨: 구 근사 — 내려받은 뒤 실제 형식 확인) | CC0 | 동맥류 검출 학습·평가 |
| ADAM | TOF-MRA 113건 | 동맥류 화소 단위 | 기밀유지 서약, 목적 외 사용 금지 | **사용하지 않음** (참고 문헌으로만) |
| 합성 팬텀 | 자체 생성 관 모양 구조 + 구형 돌출 | 정답 좌표·지름을 알고 있음 | 자체 | 좌표·측정·방향 시험 |
| 가짜 식별 정보 DICOM | 가짜 이름·ID·생년월일·기관명, 사설 태그, 화면에 박힌 글자 | — | 자체 | 비식별 시험 |

### 9.2 데이터 기록 단위와 저장 원칙

```
검사(Study) → 시리즈(Series) → 볼륨(Volume) → 분석 작업(Job) → 결과 객체(Result: SEG/SR) → 후보(Candidate) → 판독 검토(Review → Revision)
```

- 원본 영상은 파일(DICOM), 해시·좌표·작업 상태·검토는 DB.
- 결과 객체는 원본 Study에 연결한다(같은 StudyInstanceUID, ReferencedSeriesSequence).
- 학습·평가 데이터는 별도 `ml/data/manifest.parquet`로 관리: 데이터셋, 원래 ID, 내부 ID, 영상 해시, 분할(train/val/test), 크기 구간 등.

### 9.3 공개 데이터 → DICOM 변환

공개 데이터는 NIfTI라서 PACS 흐름을 재현하려면 DICOM으로 바꿔야 한다.

- `ml/data/nifti_to_dicom.py`: NIfTI affine(RAS) → LPS로 변환해 슬라이스마다 `ImagePositionPatient`, `ImageOrientationPatient`, `PixelSpacing` 기록. MR이면 MR Image Storage, CT면 CT Image Storage(Rescale Slope/Intercept로 HU 보존).
- 가짜 환자 정보(가명 이름, 가짜 생년월일)를 넣어 **비식별 기능 시험 겸용**으로 쓴다.
- 왕복 검사: DICOM → SimpleITK로 다시 읽은 볼륨이 원래 NIfTI와 화소·affine이 같아야 한다(TST-COORD-002).

### 9.4 분할과 데이터 누수 방지

| 원칙 | 방법 |
|---|---|
| 환자 단위 분할 | 한 사람의 영상은 한 분할에만. Lausanne는 피험자 ID, TopCoW는 환자 번호 기준 |
| 고정 시드 | 분할 결과를 `split_v1.csv`로 커밋, 이후 절대 바꾸지 않음(바꾸면 v2로 새로 만들고 보고서에 명시) |
| 데이터셋 간 중복 | TopCoW MRA_Lausanne 20건 ↔ ds003949 대조군. ① 화소 배열 SHA-256 비교 ② 64³로 줄인 볼륨 정규화 상관계수 ≥ 0.98이면 동일인 의심 → 사람 눈으로 확인 → 검출 평가셋에서 제외 |
| 평가셋 봉인 | test 분할은 `ml/eval/`만 읽을 수 있게 경로를 분리하고, 학습 스크립트가 test 경로를 열면 예외 |
| 크기 층화 | 동맥류 크기 구간 비율이 train/val/test에서 비슷하도록 층화 분할 |

`ml/data/leakage.py` 결과는 `docs/regulatory/performance-eval-report.md`의 "데이터 독립성" 절에 그대로 들어간다.

### 9.5 합성 팬텀 설계 (tools/phantom)

| 팬텀 | 내용 | 시험 |
|---|---|---|
| P1 기준점 | 알려진 LPS 좌표에 1화소 점 8개(좌우·앞뒤·위아래 비대칭 배치) | 좌표 왕복 0.5 voxel 이내 |
| P2 비등방 | 0.4×0.4×1.0mm, 경사(oblique) 방향 | 재표본 후 위치 보존 |
| P3 관+구 | 지름 3mm 관 Y자 분지 + 분지부에 지름 2/4/6/8mm 구 | 검출 위치, 지름 측정 오차 |
| P4 좌우 표시 | 왼쪽에만 구 | 좌우 뒤바뀜 즉시 발견 (HAZ-05) |

---

## 10. DB 설계 (PostgreSQL, ORM 없이 SQL)

### 10.1 테이블 개요

| 테이블 | 용도 |
|---|---|
| study, series | 원본 검사·시리즈 메타 (가명 UID 기준) |
| uid_map | 원본 UID ↔ 가명 UID (접근 제한 스키마 `phi`) |
| volume | 재구성된 볼륨 메타 (spacing, direction, origin, 해시) |
| routing_rule | 라우팅 규칙 (버전 관리) |
| job, job_event | 작업 큐와 상태 변경 이력 |
| model_version, model_deployment | 모델 등록·활성화 이력 |
| result_object | 생성·전송한 SEG/SR |
| candidate | 동맥류 후보 |
| review, review_revision | 판독 검토와 개정 |
| app_user | 사용자·역할 |
| audit_entry | 감사 로그 (추가만 가능) |
| gateway_cursor | Orthanc 변경 번호 |

### 10.2 핵심 DDL (설계 발췌 — 실제 마이그레이션은 작업별 0001~0015, 01-아키텍처 5장)

```sql
-- =====================================================================
-- 파일: db/migrations/0001_core.sql
-- 목적: NeuroVessel 핵심 테이블 생성 (검사·작업·결과·검토·감사)
-- 연관: db/queries/*.sql, services/internal/db, worker/nvworker/queue.py
-- 요구사항: REQ-ING-001, REQ-REV-001, REQ-AUD-001, REQ-DEID-002
-- =====================================================================

CREATE SCHEMA IF NOT EXISTS phi;   -- 식별 연결 정보만. worker_export 역할만 접근

CREATE TABLE study (
  id            BIGSERIAL PRIMARY KEY,
  pseudo_uid    TEXT NOT NULL UNIQUE,          -- 가명 StudyInstanceUID
  modality_set  TEXT[] NOT NULL,
  study_date_offset_days INT,                  -- 날짜는 이동값만 (원본 날짜 저장 안 함)
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE series (
  id            BIGSERIAL PRIMARY KEY,
  study_id      BIGINT NOT NULL REFERENCES study(id),
  pseudo_uid    TEXT NOT NULL UNIQUE,
  orthanc_id    TEXT NOT NULL,                 -- ainode 내부 ID (UID 해시)
  modality      TEXT NOT NULL CHECK (modality IN ('MR','CT')),
  description   TEXT,                          -- 비식별 처리 후 값
  num_instances INT NOT NULL,
  files_sha256  TEXT NOT NULL,                 -- 정렬된 파일 해시들의 해시
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE phi.uid_map (
  pseudo_uid    TEXT PRIMARY KEY,
  original_uid  TEXT NOT NULL,                 -- pgcrypto로 암호화 저장
  level         TEXT NOT NULL CHECK (level IN ('STUDY','SERIES','INSTANCE','FOR')),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at    TIMESTAMPTZ NOT NULL           -- 결과 전송 후 보존 기간
);

CREATE TABLE volume (
  id            BIGSERIAL PRIMARY KEY,
  series_id     BIGINT NOT NULL REFERENCES series(id),
  size_xyz      INT[3] NOT NULL,
  spacing_mm    DOUBLE PRECISION[3] NOT NULL,
  origin_lps    DOUBLE PRECISION[3] NOT NULL,
  direction     DOUBLE PRECISION[9] NOT NULL,
  voxel_sha256  TEXT NOT NULL
);

CREATE TYPE job_state AS ENUM (
  'RECEIVED','SKIPPED','QUEUED','RUNNING','RETRY_WAIT',
  'SUCCEEDED','FAILED_FINAL','RESULT_SENT','SEND_FAILED','CANCELLED'
);

CREATE TABLE job (
  id              BIGSERIAL PRIMARY KEY,
  series_id       BIGINT REFERENCES series(id),
  state           job_state NOT NULL,
  stage           TEXT,                        -- DEID/LOAD/.../SEND
  priority        SMALLINT NOT NULL DEFAULT 5,
  attempts        SMALLINT NOT NULL DEFAULT 0,
  max_attempts    SMALLINT NOT NULL DEFAULT 3,
  run_after       TIMESTAMPTZ NOT NULL DEFAULT now(),
  lease_owner     TEXT,
  lease_until     TIMESTAMPTZ,
  model_version_id BIGINT,
  pipeline_hash   TEXT,                        -- 전처리 설정+코드 버전 해시 (재현성)
  routing_decision JSONB NOT NULL,
  outcome         TEXT CHECK (outcome IN ('CANDIDATES','NO_CANDIDATES','FAILED','NOT_ELIGIBLE')),
  error_code      TEXT,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX job_pick_idx ON job (priority, run_after) WHERE state IN ('QUEUED','RETRY_WAIT');

CREATE TABLE job_event (
  id         BIGSERIAL PRIMARY KEY,
  job_id     BIGINT NOT NULL REFERENCES job(id),
  from_state job_state,
  to_state   job_state NOT NULL,
  stage      TEXT,
  detail     JSONB,                            -- 식별 정보 금지 (린트로 검사)
  at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE model_version (
  id              BIGSERIAL PRIMARY KEY,
  name            TEXT NOT NULL,               -- 'seg-unet', 'det-cls'
  semver          TEXT NOT NULL,
  onnx_sha256     TEXT NOT NULL,
  train_manifest_sha256 TEXT NOT NULL,
  train_config    JSONB NOT NULL,
  gate_report     JSONB,
  status          TEXT NOT NULL CHECK (status IN ('CANDIDATE','ACTIVE','STANDBY','REJECTED','RETIRED')),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (name, semver)
);
CREATE UNIQUE INDEX one_active_per_model ON model_version(name) WHERE status = 'ACTIVE';

CREATE TABLE result_object (
  id             BIGSERIAL PRIMARY KEY,
  job_id         BIGINT NOT NULL REFERENCES job(id),
  kind           TEXT NOT NULL CHECK (kind IN ('SEG','SR','SC')),
  sop_instance_uid TEXT NOT NULL,              -- 원본 Study에 붙는 새 UID
  file_sha256    TEXT NOT NULL,
  sent_at        TIMESTAMPTZ,
  send_status    TEXT
);

CREATE TABLE candidate (
  id             BIGSERIAL PRIMARY KEY,
  job_id         BIGINT NOT NULL REFERENCES job(id),
  ordinal        SMALLINT NOT NULL,            -- 화면 번호 1,2,3…
  center_lps     DOUBLE PRECISION[3] NOT NULL,
  diameter_mm    DOUBLE PRECISION NOT NULL,
  score          REAL NOT NULL,
  location_label TEXT,                         -- ACom, L-MCA, R-PCom …
  size_bin       TEXT GENERATED ALWAYS AS (
                   CASE WHEN diameter_mm < 3 THEN 'LT3'
                        WHEN diameter_mm < 7 THEN '3TO7' ELSE 'GE7' END) STORED,
  UNIQUE (job_id, ordinal)
);

CREATE TABLE app_user (
  id        BIGSERIAL PRIMARY KEY,
  login     TEXT NOT NULL UNIQUE,
  role      TEXT NOT NULL CHECK (role IN ('READER','RESEARCHER','OPERATOR','WORKER')),
  pw_hash   TEXT NOT NULL
);

CREATE TABLE review (
  id          BIGSERIAL PRIMARY KEY,
  job_id      BIGINT NOT NULL UNIQUE REFERENCES job(id),
  opened_by   BIGINT REFERENCES app_user(id),
  status      TEXT NOT NULL CHECK (status IN ('UNREVIEWED','IN_PROGRESS','SIGNED')),
  current_rev INT NOT NULL DEFAULT 0
);

CREATE TABLE review_revision (
  id           BIGSERIAL PRIMARY KEY,
  review_id    BIGINT NOT NULL REFERENCES review(id),
  rev_no       INT NOT NULL,
  author_id    BIGINT NOT NULL REFERENCES app_user(id),
  decisions    JSONB NOT NULL,   -- [{candidate_id, action: CONFIRM|MODIFY|REJECT, reason, new_center, new_diameter}]
  added_lesions JSONB NOT NULL DEFAULT '[]',   -- 판독의가 추가한 놓친 병변
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (review_id, rev_no)
);

CREATE TABLE audit_entry (
  id        BIGSERIAL PRIMARY KEY,
  actor     TEXT NOT NULL,       -- 'user:12', 'svc:gateway'
  action    TEXT NOT NULL,       -- 'ROUTING_RULE_UPDATE','MODEL_ACTIVATE',...
  target    TEXT NOT NULL,
  detail    JSONB,
  at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- 추가만 허용: 애플리케이션 역할에서 UPDATE/DELETE 권한 회수
REVOKE UPDATE, DELETE ON audit_entry, review_revision, job_event FROM nv_app;
```

### 10.3 작업 가져오기 쿼리 (db/queries/jobs.sql)

```sql
-- name: PickJob
-- 목적: 실행 가능한 작업 하나를 잠그고 임대(lease)한다. 여러 worker 동시 실행 안전.
UPDATE job SET state = 'RUNNING', lease_owner = $1,
       lease_until = now() + interval '10 minutes',
       attempts = attempts + 1, updated_at = now()
WHERE id = (
  SELECT id FROM job
  WHERE state IN ('QUEUED','RETRY_WAIT') AND run_after <= now()
  ORDER BY priority, run_after
  FOR UPDATE SKIP LOCKED
  LIMIT 1)
RETURNING id, series_id, stage, attempts, max_attempts;

-- name: ReapExpiredLeases
-- 목적: worker가 죽어 임대가 만료된 작업을 재시도 대기로 돌린다 (gateway가 30초마다 실행)
UPDATE job SET state = 'RETRY_WAIT', lease_owner = NULL,
       run_after = now() + (interval '30 seconds' * power(2, attempts))
WHERE state = 'RUNNING' AND lease_until < now() AND attempts < max_attempts;
```

- 작업 생성 시 `NOTIFY nv_jobs`로 worker를 깨우고, 놓친 알림 대비로 5초 폴링을 병행한다.
- worker는 긴 단계 중간에 `lease_until`을 연장한다(하트비트).

---

## 11. 작업 상태 기계

```mermaid
stateDiagram-v2
    [*] --> RECEIVED
    RECEIVED --> SKIPPED: 라우팅 불합격
    RECEIVED --> QUEUED: 라우팅 합격·수신 완료
    QUEUED --> RUNNING: worker 임대
    RUNNING --> RETRY_WAIT: 재시도 가능 오류 / 임대 만료
    RETRY_WAIT --> RUNNING: run_after 경과
    RUNNING --> FAILED_FINAL: 재시도 소진·영구 오류
    RUNNING --> SUCCEEDED: EXPORT 완료
    SUCCEEDED --> RESULT_SENT: PACS 저장 확인
    SUCCEEDED --> SEND_FAILED: 전송 5회 실패
    FAILED_FINAL --> RESULT_SENT: "분석 실패" SR 전송
    SKIPPED --> RESULT_SENT: "대상 아님" SR 전송(설정 시)
    SEND_FAILED --> [*]: 운영자 알림
    RESULT_SENT --> [*]
```

| 오류 코드 | 예 | 재시도 |
|---|---|---|
| E_IO_TRANSIENT | Orthanc 응답 없음, DB 연결 끊김 | 예 |
| E_DICOM_CORRUPT | 파일 손상, 슬라이스 누락 | 아니오 |
| E_GEOMETRY | 슬라이스 간격 불균일 > 10%, 방향 불일치 | 아니오 |
| E_QC_VESSEL | 혈관 부피가 정상 범위 밖 (분할 실패 의심) | 아니오 → "분석 실패" |
| E_MODEL | ONNX 로드 실패, 해시 불일치 | 아니오, 운영자 알림 |
| E_TIMEOUT | 단계 시간 초과 | 예 (1회) |

상태 전이는 반드시 `db/queries/jobs.sql`의 `TransitionJob` 하나로만 하고, 이 쿼리가 허용 전이 표를 검사하며 `job_event`를 같은 트랜잭션에서 기록한다.

---

## 12. API 설계 (neurovessel serve, Go)

### 12.1 엔드포인트

| 메서드 | 경로 | 역할 | 설명 |
|---|---|---|---|
| POST | /api/auth/login | 전체 | 세션 토큰 발급 (httpOnly 쿠키) |
| GET | /api/worklist?status=&from=&to= | READER | 판독 대기 목록 (결과 상태, 후보 수, 검토 상태) |
| GET | /api/jobs/{id} | READER, OPERATOR | 작업 상세, 단계별 시간, 결과 객체 |
| GET | /api/jobs/{id}/candidates | READER | 후보 목록 + 현재 개정 반영 결과 |
| GET | /api/jobs/{id}/review | READER | 검토 상태와 개정 이력 |
| POST | /api/jobs/{id}/review/revisions | READER | 새 개정 저장 (낙관적 잠금: `expected_rev`) |
| POST | /api/jobs/{id}/review/sign | READER | 검토 완료 서명 |
| GET | /api/events/stream | READER, OPERATOR | SSE: 작업 진행·완료 이벤트 |
| GET | /api/ops/jobs?state= | OPERATOR | 운영 대시보드 |
| POST | /api/ops/jobs/{id}/retry | OPERATOR | 수동 재시도 (감사 로그) |
| GET/PUT | /api/ops/routing-rules | OPERATOR | 규칙 조회·변경 (새 버전 행 추가) |
| GET | /api/ops/models | OPERATOR | 모델 목록, 게이트 결과 |
| POST | /api/ops/models/{id}/activate | OPERATOR | 게이트 통과 모델만 활성화 |
| POST | /api/ops/models/rollback | OPERATOR | 직전 STANDBY로 되돌리기 |
| GET | /api/research/metrics | RESEARCHER | 검토 기반 모니터링 지표 (수정·기각 비율, 추가 병변 수) |
| GET | /dicomweb/* | READER | pacs DICOMweb 프록시 (QIDO/WADO, 읽기 전용) |

### 12.2 개정 저장 요청 예

```json
POST /api/jobs/42/review/revisions
{
  "expected_rev": 1,
  "decisions": [
    {"candidate_id": 101, "action": "CONFIRM"},
    {"candidate_id": 102, "action": "MODIFY", "new_center_lps": [-12.4, 30.1, 18.0], "new_diameter_mm": 4.1},
    {"candidate_id": 103, "action": "REJECT", "reason": "VESSEL_LOOP"}
  ],
  "added_lesions": [
    {"center_lps": [14.0, 28.2, 20.5], "diameter_mm": 2.5, "note": "R-PCom 놓침"}
  ]
}
```

- `expected_rev`가 현재와 다르면 409 → 화면이 최신 개정을 다시 불러온다(두 판독의 동시 수정 대비).
- 응답으로 새 `rev_no`. 저장과 동시에 `audit_entry`와 캐시 이벤트(`review.updated`)를 남긴다.

### 12.3 캐시와 이벤트

Redis 없이 서버 메모리 캐시 + PostgreSQL NOTIFY 버스(`nv_events`, `nv_jobs`)를 쓴다. Go와 Python worker가 같은 DB 함수 `nv_publish()`로 이벤트를 발행한다. 캐시 키·무효화 이벤트·브라우저 쿼리 키 표는 `docs/ai-tasks/01-아키텍처.md` 3·4장이 기준이다.

캐시는 성능용일 뿐, 판단에 쓰는 데이터(라우팅·작업 상태·결과 연결·모델 활성·검토)는 항상 DB에서 읽는다.

## 13. AI 파이프라인 상세

### 13.1 전처리

| 단계 | 내용 | 설정값(초기) |
|---|---|---|
| 방향 정렬 | SimpleITK `DICOMOrient(img, 'LPS')` | — |
| 재표본 | 등방 0.5mm (MRA), 선형 보간 / 마스크는 최근접 | 0.5mm |
| 강도 정규화 | MRA: 뇌 영역 0.5~99.5 백분위 클리핑 후 0~1 / CTA: HU [-100, 700] 창 | — |
| 관심 영역 | MRA: 볼륨 위쪽 절반 중 혈관 밝기 상위 영역으로 윌리스 고리 주변 상자 crop (160×160×96mm) | 패딩 10mm |
| 기록 | 전처리 설정 + 코드 커밋 → `pipeline_hash` | — |

### 13.2 혈관 분할 모델

| 항목 | 선택 | 이유 |
|---|---|---|
| 구조 | MONAI 3D UNet, 채널 (16, 32, 64, 128), 잔차 블록 | CPU 추론 가능한 크기 (~2M 파라미터) |
| 입력 | 96³ 패치, 슬라이딩 윈도 겹침 0.25 | 메모리 2GB 이내 |
| 출력 V1 | 이진 혈관 | TopCoW 라벨 합쳐서 |
| 출력 V2 | 윌리스 고리 13클래스 + 배경 | 위치 라벨에 사용 |
| 손실 | Dice + CE, V2에 clDice(중심선 기반) 추가 | 가는 혈관 끊김 줄이기 |
| 학습 | 무료 GPU 노트북(Kaggle/Colab) 또는 CPU 소량(90건, 200 epoch, 패치 샘플링) | 하드웨어 제약 |
| 추론 | ONNX Runtime CPU, 스레드 4 | 목표 60초 이내 |
| 품질 검사 | 혈관 부피·연결 요소 수가 학습셋 분포 1~99 백분위 밖이면 E_QC_VESSEL | 분할 실패를 조용히 넘기지 않기 |

### 13.3 동맥류 후보 검출 (2단계, CPU 친화적)

**1단계 후보 생성 (규칙, 민감도 최대)**

- 혈관 마스크의 거리 변환에서 국소 최대점 + 헤시안 고유값 기반 "구 모양 정도(blobness)" 점수.
- 골격(중심선)의 분지점 주변 8mm 안을 우선.
- 윌리스 고리 상자 밖은 제외(호발 위치 사전 지식).
- 목표: 환자당 후보 30~80개, 학습셋 동맥류의 98% 이상 포함(이 값을 재서 보고).

**2단계 패치 분류 (학습)**

- 후보 중심 32³ 패치(0.5mm → 16mm 정육면체), 채널 2개: 원본 강도 + 혈관 마스크.
- 작은 3D CNN(4층) 또는 3D ResNet-10. 클래스 불균형은 양성 오버샘플링 + 회전·뒤집기 증강(좌우 뒤집기 시 위치 라벨도 뒤집음).
- 출력 점수 → 3D 비최대 억제(4mm) → 임계값. 임계값은 val에서 "건당 오탐 1개"가 되는 점으로 정하고 고정.

**대안(비교 실험):** 3D UNet 히트맵 직접 회귀. 2단계 방식과 FROC를 비교해 ADR로 남긴다.

### 13.4 크기 측정과 위치 라벨

- 지름: 후보 패치에서 혈관 마스크와 점수 지도로 동맥류 영역을 국소 분리 → 최대 Feret 지름과 등가구 지름 둘 다 계산, 보고는 최대 지름. 정답이 구 근사 라벨이므로 **"추정 지름(연구용)"** 으로 표시하고 평균 절대 오차를 보고한다.
- 위치: V2 다중 클래스 분할에서 후보 중심에 가장 가까운 혈관 클래스 → ACom, L/R-ICA, L/R-MCA, L/R-PCom, L/R-ACA, BA, L/R-PCA. 거리가 5mm를 넘으면 "기타".
- 좌우는 LPS 좌표의 x 부호로 판정하고, P4 팬텀으로 매 빌드마다 시험한다.

### 13.5 재현성

- 난수 시드 고정, ONNX Runtime 결정적 실행 옵션, 스레드 수 고정.
- 결과 해시 = 후보 목록(좌표 0.01mm 반올림) + 마스크 화소 해시. 같은 입력·모델·`pipeline_hash`로 3번 돌려 해시가 같아야 한다(TST-PERF-001).

---

## 14. 결과 DICOM 설계 (highdicom)

### 14.1 내보내는 객체

| 객체 | SOP Class | 내용 |
|---|---|---|
| 혈관 SEG | Segmentation Storage | 세그먼트 1: 혈관(V1) / V2는 13개 혈관 세그먼트, BINARY |
| 후보 SEG | Segmentation Storage | 후보별 구형 영역 세그먼트(선택) — 뷰어 겹쳐 보기용 |
| 후보 SR | Comprehensive 3D SR, TID 1500 Measurement Report | 후보별 측정 그룹 |
| 상태 SR | 같은 템플릿, 측정 없음 | "후보 없음"/"분석 실패"/"대상 아님" |
| 보조 영상 (선택) | Secondary Capture | 후보 위치 MIP 이미지 (SR을 못 보는 PACS 대비) |

### 14.2 SR 내용 (후보 하나당 측정 그룹)

| 항목 | 값 |
|---|---|
| Finding | "Aneurysm (suspected)" 코드 + 판독 보조 문구 |
| Finding Site | 위치 라벨 (가능하면 SNOMED CT 혈관 코드) |
| Image Region | SCOORD3D POINT (LPS mm), Referenced Frame of Reference = 원본 |
| Measurement | Diameter (mm), 방법: "추정(연구용)" |
| Algorithm | TID 4019: 알고리즘 이름 NeuroVessel, 버전 = SW 버전 + 모델 버전 |
| Confidence | 점수 (0~1) — 화면에서는 높음/중간 3단계로만 표시 |
| 결과 상태 | CANDIDATES / NO_CANDIDATES / FAILED / NOT_ELIGIBLE |
| 고지 | "연구용·판독 보조. 결과 없음이 동맥류 없음을 의미하지 않음" |

### 14.3 원본 연결 (HAZ-04 대응)

- 분석은 가명 UID로 하고, EXPORT 단계에서 `phi.uid_map`으로 원본 StudyInstanceUID, SeriesInstanceUID, FrameOfReferenceUID, 참조 SOPInstanceUID를 복원한다.
- 결과 객체의 환자 모듈(이름·ID 등)은 **원본 PACS 시리즈에서 다시 읽어 그대로 복사**한다(비식별 사본에서 가져오지 않음). 환자 정보는 메모리에서만 다루고 디스크·로그에 남기지 않는다.
- 전송 전 검증: 결과의 StudyInstanceUID = 원본, 참조 시리즈 존재, 프레임 수 = 원본 슬라이스 수(SEG), 환자 ID 해시 = 원본 환자 ID 해시. 하나라도 다르면 전송 중단.
- 시험: 두 환자를 동시에 넣고 결과가 서로 바뀌지 않는지(TST-DEID-004), worker 2개로 100건 무작위 순서 처리(TST-DEID-005).

### 14.4 표준 뷰어 확인

- 3D Slicer(QuantitativeReporting / DCMQI), OHIF에서 SEG가 원본과 정렬되어 열리는지 스크린숏으로 남긴다.
- `dicom-conformance.md`에 받는 SOP Class(MR/CT Image Storage)와 보내는 SOP Class(SEG, Comprehensive 3D SR, SC)를 표로 정리한다.

---

## 15. 비식별 처리 (docs/NeuroVessel/deid-profile.md)

### 15.1 원칙

- 기준: DICOM PS3.15 부록 E "Basic Application Level Confidentiality Profile" + 옵션(Retain Longitudinal Temporal Information with Modified Dates, Clean Descriptors).
- 분석용 사본만 비식별하고, 원본 연결 정보는 `phi` 스키마에 분리·암호화·보존 기한.
- 격리 폴더의 원본은 DEID 완료 즉시 삭제, 실패해도 24시간 뒤 자동 삭제.

### 15.2 태그 처리 표 (발췌)

| 태그 | 처리 |
|---|---|
| PatientName, PatientID, OtherPatientIDs | 빈 값 / 가명 ID |
| PatientBirthDate | 삭제 (나이는 PatientAge로만 유지) |
| StudyDate, SeriesDate, AcquisitionDate | 검사별 무작위 이동(같은 검사 안에서는 같은 이동) |
| InstitutionName, ReferringPhysicianName, OperatorsName | 삭제 |
| AccessionNumber | 해시(HMAC) |
| Study/Series/SOP/FrameOfReference UID | 가명 UID (2.25.{UUID 정수}) + uid_map 기록 |
| 사설 태그 전체 | 삭제 (허용 목록에 있는 것만 유지) |
| SeriesDescription, ProtocolName | 허용 단어 목록 외 단어 제거 (Clean Descriptors) |
| BurnedInAnnotation | "YES"이면 분석 거부(E_DICOM_PHI) |
| 화소에 박힌 글자 | MRA·CTA는 보통 없음. 의심 시 거부 (OCR은 범위 밖) |

### 15.3 시험 (tools/fakephi)

- 가짜 정보가 든 DICOM 20종(사설 태그, 시퀀스 안에 숨은 이름, 설명 문구 속 이름, 날짜 형식 여러 가지).
- 처리 후: ① 결과 파일 ② DB 전체 덤프 ③ 모든 로그 ④ 이벤트 outbox·SSE 녹취에서 가짜 이름·ID·생년월일 문자열을 grep → **0건**이어야 통과(TST-DEID-001~003).

---

## 16. 판독 보조 화면 (web/)

### 16.1 화면 구성

| 영역 | 내용 |
|---|---|
| 상단 고정 띠 | "AI 결과는 판독 보조 정보입니다. 최종 판단은 의사가 합니다. 결과가 없다고 동맥류가 없는 것은 아닙니다." + SW·모델 버전 |
| 판독 목록 | 결과 상태 배지(후보 n개 / 후보 없음 / 분석 실패 / 대상 아님), 검토 상태, 도착 시각 |
| 뷰어 | Cornerstone3D: 축상·관상·시상 3면 + MIP, 혈관 마스크 반투명 토글, 후보 원형 마커와 번호 |
| 후보 패널 | 번호, 위치 라벨, 추정 지름, 신뢰 3단계, [확정][수정][기각] 버튼, 기각 사유 |
| 추가 도구 | "놓친 병변 추가": 클릭한 위치 + 지름 입력 |
| 이력 | 개정 목록 (누가·언제·무엇을) |
| 3D 보기 (심화) | Three.js: 혈관 마스크 → 마칭 큐브 메시, 후보 구 표시, 클릭 시 2D 뷰어 위치 동기화 |

### 16.2 사용적합성 고려 (IEC 62366-1 참고)

| 오사용 시나리오 | 설계 대응 |
|---|---|
| "후보 없음"을 "정상"으로 읽음 | 문구를 "AI가 후보를 찾지 못함"으로, 회색 배지(초록 금지) |
| "분석 실패"를 못 보고 지나침 | 빨간 배지 + 목록 최상단 정렬 |
| 신뢰 점수를 확률로 오해 | 숫자 대신 3단계, 툴팁에 의미 설명 |
| 마커만 보고 원본을 안 봄 | 기본 화면은 마스크·마커 끈 상태 옵션(설정), 검토 시간 기록 |
| 좌우 혼동 | 화면 모서리 R/L 방향 표시 상시 |

사용 과제 5개(검사 열기, 후보 확정, 수정, 기각, 놓친 병변 추가)를 정의하고, 지인 2~3명에게 과제를 시켜 실패·지연 지점을 `usability.md`에 기록한다(형식 연습).

---
## 17. 성능 평가 설계 (performance-eval-plan.md 요약)

### 17.1 평가 질문

1. 혈관 분할은 정답과 얼마나 겹치고, 가는 혈관이 얼마나 이어져 있는가?
2. 동맥류 후보는 크기 구간별로 얼마나 찾고, 건당 오탐은 몇 개인가?
3. 환자 단위로 "동맥류 있는 환자"를 얼마나 가려내는가?
4. 추정 지름은 정답과 얼마나 차이 나는가?
5. 하위군(크기·위치·성별·장비 자장 세기)별로 성능이 무너지는 곳이 있는가?

### 17.2 지표 정의

| 지표 | 정의 |
|---|---|
| Dice | 2|A∩B| / (|A|+|B|), 환자별 계산 후 중앙값·사분위 |
| clDice | 중심선 기반 Dice (끊김에 민감) |
| 분할 실패율 | Dice < 0.5 또는 QC 실패 비율 |
| 병변 적중(TP) | 예측 중심과 정답 중심 거리 ≤ max(정답 반지름, 3mm). 정답 하나에 예측 여럿이면 하나만 TP, 나머지 FP |
| 병변 민감도 | TP 정답 수 / 전체 정답 동맥류 수 |
| 건당 오탐 | FP 수 / 전체 검사 수 (대조군 포함) |
| FROC | 건당 오탐 0.25, 0.5, 1, 2, 4에서 민감도 + 평균 |
| 환자 민감도·특이도 | 환자에 후보 ≥1개(임계값 기준)면 양성 |
| 지름 오차 | TP 쌍의 |예측 − 정답| 평균·중앙값, Bland-Altman 그림 |

- 신뢰구간: **환자 단위 부트스트랩 2,000회**로 95% 구간. 병변 지표도 환자를 단위로 다시 뽑는다(같은 환자의 병변이 서로 독립이 아니므로).
- 크기 구간: 3mm 미만 / 3~7mm / 7mm 이상. 각 구간 병변 수를 함께 적고, 20개 미만이면 "표본 적음" 표시.

### 17.3 연구용 목표 (주장 아님, 방향 설정용)

| 항목 | 목표 | 참고 |
|---|---|---|
| 혈관 Dice (이진, TopCoW test) | ≥ 0.85 | — |
| 병변 민감도 (≥3mm, 건당 오탐 1개 지점) | ≥ 0.75 | Lausanne 원 연구는 같은 데이터 교차검증에서 민감도 83%, 건당 오탐 0.8개를 보고 |
| 3mm 미만 민감도 | 측정·보고만 (목표 없음) | 공개 라벨 한계 |
| 한 검사 처리 시간 (CPU 4코어) | ≤ 5분 | REQ-NFR-001 |

### 17.4 보고서 자동 생성

`ml/eval/report.py`가 JSON 결과를 받아 `performance-eval-report.md`의 표와 그림(FROC, 크기별 막대, Bland-Altman, 실패 사례 10개 MIP 모음)을 만든다. 해석 문단은 사람이 쓴다. 보고서 첫 줄에 항상:

> 본 결과는 공개 데이터(TopCoW, Lausanne TOF-MRA) 범위의 **연구용 성능**이며, 임상 성능이나 다른 기관·장비에서의 성능을 뜻하지 않는다.

---

## 18. 변경관리 계획 (change-control-plan.md 요약)

가이드라인의 구성(변경 대상과 판단, 변경 항목·방법, 검증 방법, 위험·이익 분석, 변경 이후 고려사항)을 따라 쓴다.

| 항목 | 내용 |
|---|---|
| 계획 범위 안 변경 | 같은 구조·같은 입력에서 학습 데이터 추가 재학습, 임계값 재조정, 전처리 정규화 값 조정 |
| 계획 범위 밖 변경 | 새 영상 종류(CTA 추가), 사용 목적 변경, 모델 구조 변경, 새 출력(크기 분류 등) → 새 허가 필요로 분류 |
| 검증 방법 | 봉인된 고정 평가셋(gate set)으로 §17 지표 재측정 + 이전 모델과 같은 사례 비교 |
| 합격 기준 | ① 병변 민감도(≥3mm) 95% 구간 하한이 현행 모델 점추정 − 0.05 이상 ② 건당 오탐 ≤ 현행 × 1.2 ③ 모든 크기·위치 하위군에서 민감도 하락 ≤ 0.10 ④ 좌표·재현성·비식별 시험 전부 통과 |
| 배포 | 운영자 승인 → ACTIVE, 이전 모델 STANDBY, 모든 결과 SR에 모델 버전 기록 |
| 롤백 | `POST /api/ops/models/rollback` 한 번, 목표 10분 이내, 롤백 시험을 매 배포마다 실행 |
| 변경 후 감시 | 판독의 수정·기각 비율과 추가 병변 수를 주간 집계, 직전 4주 평균보다 2표준편차 벗어나면 운영자 알림 |
| 기록 | `model_version.gate_report`, `audit_entry`, 변경 이력 표 |

`ml/gate/thresholds.yaml`이 이 표의 숫자를 그대로 담고, `run_gate.py`는 숫자를 코드에 박지 않고 이 파일만 읽는다(문서와 코드 일치).

---

## 19. 위험 분석 (risk-analysis.md 요약)

심각도 S(1~5) × 발생 가능성 P(1~5). 완화 후 다시 평가.

| ID | 위해 상황 | 원인 | S | P | 완화 (설계·시험) | 잔여 P |
|---|---|---|---|---|---|---|
| HAZ-01 | 동맥류를 놓침 → 판독의도 놓치면 치료 지연 | 작은 크기, 신호 소실, 모델 한계 | 5 | 3 | "보조" 고지, 크기별 성능 공개, 3mm 미만 한계 명시, 놓친 병변 추가 기능으로 감시 (TST-DET-*) | 3 |
| HAZ-02 | 오탐 과다 → 판독 피로, 불필요 추가 검사 | 혈관 고리·누두 | 3 | 3 | 건당 오탐 기준 임계값, 기각 사유 집계 | 2 |
| HAZ-03 | 지름을 틀리게 측정 → 추적 판단 오류 | 국소 분리 오차 | 4 | 3 | "추정(연구용)" 표시, 오차 보고, 판독의 수정 기능 | 2 |
| HAZ-04 | 다른 환자 결과가 연결됨 | UID 매핑 오류, 동시 처리 경합 | 5 | 2 | 전송 전 4중 검증(§14.3), 동시성 시험 | 1 |
| HAZ-05 | 좌우·위치가 뒤바뀜 | 좌표계 변환 오류 | 5 | 2 | LPS 단일 규약, P1·P4 팬텀 매 빌드 시험 | 1 |
| HAZ-06 | 대상 아닌 영상을 분석해 엉뚱한 결과 | 라우팅 오류 | 4 | 3 | 라우팅 규칙·사유 코드, 제외 대상 명시 | 2 |
| HAZ-07 | 분석 실패를 "이상 없음"으로 오해 | 상태 구분 없음 | 5 | 3 | 4가지 결과 상태, 실패 SR, 빨간 배지 | 1 |
| HAZ-08 | 식별 정보 유출 | 태그·로그·사설 태그 | 4 | 3 | 비식별 프로필, 로그 린트, grep 0건 시험 | 1 |
| HAZ-09 | 모델 변경 후 일부 하위군 성능 저하 | 재학습 데이터 편향 | 4 | 3 | 하위군별 하한 게이트, 롤백 | 2 |
| HAZ-10 | 판독의가 AI만 믿음 (자동화 편향) | 화면 설계 | 4 | 3 | 고지 띠, 마커 끄기 옵션, 미검토 지표 | 2 |
| HAZ-11 | 결과가 늦어 판독 후 도착 | 큐 적체, CPU 부족 | 3 | 3 | 처리 시간 목표·모니터링, 우선순위 | 2 |
| HAZ-12 | 손상·불완전 시리즈로 잘못된 결과 | 전송 중 누락 | 4 | 2 | 안정화 이벤트 후 처리, 슬라이스 간격 검사, E_GEOMETRY | 1 |

---

## 20. 추적표 (docs/regulatory/trace)

### 20.1 연결 구조

```mermaid
flowchart LR
    REQ["요구사항<br/>REQ-*"] --> HAZ["위험<br/>HAZ-*"]
    REQ --> CODE["구현<br/>머리 주석"]
    HAZ --> MIT["완화 조치"]
    MIT --> TST["시험<br/>TST-*"]
    REQ --> TST
    TST --> RES["결과<br/>CI 산출물"]
```

### 20.2 예시 행

| 요구사항 | 위험 | 구현 파일 | 시험 | 최근 결과 |
|---|---|---|---|---|
| REQ-DEID-002 | HAZ-04 | worker/nvworker/dicom_out/uid_link.py | TST-DEID-004, TST-DEID-005 | 통과 (CI #128) |
| REQ-OUT-001 | HAZ-07 | worker/nvworker/dicom_out/sr.py | TST-OUT-003 | 통과 |
| REQ-SEG-001 | HAZ-05 | worker/nvworker/io/geometry.py | TST-COORD-001~004 | 통과 |
| REQ-MDL-001 | HAZ-09 | ml/gate/run_gate.py | TST-MDL-001 | 통과 |

`scripts/trace_check.py`가 CSV 3개 + 머리 주석 + CI 시험 결과(JUnit XML)를 합쳐 `trace-matrix.md`를 만들고, **시험이 없는 요구사항이나 완화 조치가 없는 위험이 있으면 CI 실패**로 처리한다.

---

## 21. 시험 계획

| 시험 ID | 종류 | 방법 | 통과 기준 |
|---|---|---|---|
| TST-COORD-001 | 단위 | P1 팬텀 기준점 인덱스→LPS→인덱스 왕복 | 오차 ≤ 0.5 voxel |
| TST-COORD-002 | 단위 | NIfTI→DICOM→볼륨 왕복 | 화소 동일, affine 오차 ≤ 1e-4 |
| TST-COORD-003 | 단위 | P2 경사·비등방 재표본 후 기준점 위치 | ≤ 0.5mm |
| TST-COORD-004 | 단위 | P4 좌우 팬텀 위치 라벨 | 항상 L |
| TST-ING-001 | 통합 | PACS로 10개 시리즈 → 모두 작업 생성 | 누락·중복 0 |
| TST-ING-002 | 통합 | gateway 재시작 중 전송 | 누락·중복 0 |
| TST-RTE-001~008 | 단위 | 규칙별 합격·불합격 사례 | 사유 코드 일치 |
| TST-DEID-001~003 | 통합 | 가짜 식별 DICOM 20종 → 파일·DB·로그·캐시 검색 | 0건 |
| TST-DEID-004 | 통합 | 두 환자 동시 처리 | 결과 연결 정확 |
| TST-DEID-005 | 부하 | worker 2개, 100건 무작위 | 연결 오류 0 |
| TST-Q-001 | 통합 | worker 강제 종료 → 임대 만료 → 재처리 | 결과 1회만 전송 |
| TST-OUT-001 | 통합 | SEG를 pydicom·highdicom으로 재읽기 | 오류 0, 프레임 수 일치 |
| TST-OUT-002 | 통합 | 손상 시리즈 → 분석 실패 SR이 PACS 도착 | 같은 Study에 실패 SR |
| TST-OUT-003 | 단위 | 4가지 결과 상태 SR | 상태 코드·문구 일치 |
| TST-PERF-001 | 통합 | 같은 입력 3회 | 결과 해시 동일 |
| TST-SEG-001 | 평가 | TopCoW test | §17 표 |
| TST-DET-001 | 평가 | Lausanne test | §17 표 |
| TST-REV-001 | e2e | 확정·수정·기각·추가 → 개정 2개 | 이력 보존, 409 동작 |
| TST-MDL-001 | 통합 | 일부러 나쁜 모델 → 게이트 | 거부 |
| TST-MDL-002 | 통합 | 활성화 → 롤백 | 10분 이내, 결과 해시 이전과 동일 |
| TST-E2E-001 | e2e | 업로드 → PACS에 SEG·SR 도착 → 화면 표시 → 검토 | 전체 통과, 처리 시간 기록 |

**작업 문서에서 더한 시험 번호**

| 시험 ID | 내용 | 작업 |
|---|---|---|
| TST-SYS-001~003 | 롤백 시 이벤트 없음, Orthanc·worker 장애 표시 | W01-02 |
| TST-SEC-001~002 | 권한 전수 표, 세션 만료 | W01-03 |
| TST-COORD-005 | P4 위치 라벨 좌우 | W07-02 |
| TST-VIEW-001~004 | 뷰어 좌우(캡처·3D Slicer 정렬 포함)·방향 표시, 3D 좌우·변환 | W03-01, W10-01 |
| TST-RTE-009 | 여러 규칙 동시 위반 사유 전부 | W03-02 |
| TST-Q-002~003 | worker 4개 × 1,000건, 전이 허용 표 일치 | W04-01 |
| TST-DATA-001~003 | 환자 단위 분할, 누수 검사, 봉인 경로 | W06-01 |
| TST-SEG-002 | 문턱값 ONNX로 분할 기하 경로 검증 | W06-02 |
| TST-DET-002~003 | 팬텀 후보 포함, NMS·결과 상태 | W07-01 |
| TST-MEAS-001 | 팬텀 지름 오차 | W07-02 |
| TST-OUT-004 | 후보 SR 다시 읽기 | W07-02 |
| TST-EVAL-001 | 적중 기준 경계 | W08-01 |
| TST-REV-002 | 동시 검토 409 | W08-02 |
| TST-MDL-003 | 작업 도중 모델 교체 없음 | W09-01 |
| TST-MON-001~002 | 기준선 이탈 알림, 판정 보류 | W09-02 |

(위 표의 TST-OUT-002는 작업 문서 기준으로 "손상 시리즈 → 분석 실패 SR 도착"이다. 3D Slicer 정렬 눈 확인은 TST-VIEW-001에 포함.)

**시험 실행 위치 (PharmaMES와 같다)**

| 시험 | 어디서 | 언제 |
|---|---|---|
| 단위·통합 (Go·Python·web), 헤더·추적표 | GitHub Actions ubuntu-latest + 로컬 Windows (`task lint test test-py test-web`) | PR·master 푸시마다 |
| Orthanc 왕복 (`stack`) | CI `stack` job(같은 compose) + 로컬 `task test-stack` | PR마다 |
| 동시성·강제 종료 | 로컬 `task test-concurrency`·`test-chaos` (CI는 짧은 반복) | 해당 작업·릴리스 |
| 성능 평가 | 로컬 수동 (데이터 크기) | 모델 변경·릴리스 |

---

## 22. 일정과 작업 목록 (10주, 22개 작업)

PharmaMES와 같은 방식으로 작업 지시문서를 만들었다. **작업 문서가 기준이고 이 절은 요약이다**: `docs/ai-tasks/README.md`, 주차별 `docs/ai-tasks/wNN/README.md`, 작업마다 `docs/ai-tasks/wNN/WNN-NN-*.md`. v2.1의 `NV-001~034` 번호는 쓰지 않는다.

| 주 | 작업 | 브랜치 | 시간 |
|---|---|---|---|
| 1 | W01-01 저장소 부트스트랩·개발 스택·헤더 주석 검사 | `chore/w01-01-repo-bootstrap` | 3h |
| 1 | W01-02 시스템 상태 슬라이스 (DB·트랜잭션·HTTP·SSE·캐시 골격·Orthanc·worker 상태 표시줄) | `feat/w01-02-system-status` | 7h |
| 1 | W01-03 로그인 슬라이스 (사용자·세션·역할·로그인 화면·보조 고지 띠) | `feat/w01-03-login` | 6h |
| 2 | W02-01 좌표 규약·팬텀·DICOM 변환·업로드 슬라이스 | `feat/w02-01-geometry-phantom` | 7h |
| 2 | W02-02 PACS 왕복 슬라이스 (Lua 전달·변경 감시·수신·참조 마스크 SEG 반환·실시간 판독 목록) | `feat/w02-02-pacs-roundtrip` | 9h |
| 3 | W03-01 판독 화면 슬라이스 (DICOMweb 프록시·메타 캐시·3면 뷰어·혈관 마스크 겹쳐 보기) | `feat/w03-01-viewer` | 8h |
| 3 | W03-02 라우팅 규칙 슬라이스 (규칙 테이블·순수 평가기·거부 사유·운영 화면) | `feat/w03-02-routing-rules` | 6h |
| 4 | W04-01 작업 큐 슬라이스 ★ (상태 기계·임대·하트비트·재시도·운영 화면·동시성) | `feat/w04-01-job-queue` | 9h |
| 4 | W04-02 결과 상태 슬라이스 (4종 결과·상태 SR·분석 실패 SR·판독 목록 배지) | `feat/w04-02-status-sr` | 5h |
| 5 | W05-01 비식별 슬라이스 (프로필·가명 UID·phi 스키마·격리 폴더 정리·가짜 식별 정보 시험) | `feat/w05-01-deid` | 8h |
| 5 | W05-02 원본 UID 재연결 슬라이스 ★ (4중 검증·전송 차단·동시 처리) | `feat/w05-02-uid-relink` | 6h |
| 6 | W06-01 분할 모델 학습 슬라이스 (매니페스트·환자 단위 분할·누수 검사·학습·ONNX 등록) | `feat/w06-01-seg-train` | 8h |
| 6 | W06-02 분할 추론 슬라이스 (전처리·ONNX CPU 추론·품질 검사·SEG·재현성·진행률) | `feat/w06-02-seg-inference` | 7h |
| 7 | W07-01 동맥류 후보 슬라이스 (후보 생성·패치 분류 학습·NMS·임계값·후보 저장) | `feat/w07-01-candidates` | 8h |
| 7 | W07-02 크기·위치·후보 SR 슬라이스 (지름 측정·위치 라벨·TID 1500·화면 마커) | `feat/w07-02-measure-sr` | 7h |
| 8 | W08-01 성능 평가 슬라이스 (지표·부트스트랩·크기 구간·보고서 자동 생성·연구 화면) | `feat/w08-01-eval-report` | 7h |
| 8 | W08-02 판독 검토 슬라이스 (확정·수정·기각·놓친 병변 추가·개정·서명) | `feat/w08-02-review` | 8h |
| 9 | W09-01 모델 변경 게이트 슬라이스 (게이트 실행·활성화·롤백·배포 이력) | `feat/w09-01-model-gate` | 7h |
| 9 | W09-02 검토 기반 모니터링 슬라이스 (주간 지표·기준선 이탈 알림·연구 화면) | `feat/w09-02-monitoring` | 5h |
| 10 | W10-01 3D 혈관 보기 슬라이스 (마스크→메시·Three.js·2D 위치 동기화) | `feat/w10-01-3d-view` | 6h |
| 10 | W10-02 규제 문서 세트·추적표 슬라이스 (요구사항–위험–시험–결과 연결·SBOM·정보 화면) | `chore/w10-02-regulatory-trace` | 5h |
| 10 | W10-03 릴리스 점검·데모·v0.1.0 | `chore/w10-03-release-v0.1.0` | 3h |

합계 145h / 가용 160h. 착수는 BioSoftSensor 이후(2027 가을 목표). 마일스톤과 '미달 시' 축소 순서는 `docs/ai-tasks/README.md`·`진척.md`.

---

## 24. 위험 요소와 대응 (프로젝트 진행 측면)

| 위험 | 가능성 | 대응 |
|---|---|---|
| CPU로 학습이 너무 느림 | 높음 | 패치·채널 축소, 무료 GPU 노트북으로 학습만, 추론은 CPU 유지 |
| Lausanne 라벨이 구 근사라 크기 평가가 거칠다 | 확정 | "추정 지름(연구용)"으로 표시, 팬텀으로 측정 알고리즘 자체를 따로 검증 |
| 작은 동맥류 성능이 낮음 | 높음 | 숨기지 않고 크기별로 공개, 한계 절에 원인 분석 |
| highdicom SR 작성이 어려움 | 중간 | 공식 예제(TID 1500)에서 시작, 상태 SR부터 먼저 |
| Orthanc 설정 시행착오 | 중간 | W01-01·W02-02에서 왕복만 먼저 성공시키고 기능 추가 |
| 범위 팽창(CTA·3D·규제 문서 동시) | 높음 | 심화 항목은 V2 완료 조건 통과 전 착수 금지 |
| 가이드라인 판 변경 | 중간 | 착수 시·심화 시작 시 두 번 최신 판 확인, refs에 기록 |
| Docker Desktop 메모리 부족 (Orthanc 2대 + DB) | 중간 | Docker 메모리 6GB 이상, worker 동시 작업 1 |
| 경로 길이·파일 잠금 등 Windows 고유 오류 | 중간 | §8.4 규칙, 짧은 해시 파일명, 정리 작업 재시도 |
| CI와 로컬 OS 차이 (Windows ↔ ubuntu) | 중간 | 같은 Taskfile·compose, 줄바꿈 LF, bash 금지 (PharmaMES와 같은 규칙) |

---

## 25. 포트폴리오 산출물

| 산출물 | 내용 |
|---|---|
| README 첫 화면 | 30초 데모 GIF(업로드 → PACS에 결과 도착 → 판독 화면 검토), 구조도, 연구용 고지, 데이터 출처 |
| 성능 보고서 | 크기별 표, FROC, 실패 사례 분석, 데이터 독립성 절 |
| 규제 문서 세트 | 사용 목적, 위험 분석, 성능 평가 계획·보고, 변경관리 계획, 추적표 |
| ADR | Orthanc 2대 구조, 2단계 검출 vs 히트맵, ORM 미사용, 비식별 위치 |
| 블로그 연재 (티스토리) | ① 좌표계 LPS·RAS 지옥 탈출 ② Orthanc로 병원 PACS 흉내 내기 ③ DICOM SEG·SR 직접 만들기 ④ 데이터 누수를 찾은 이야기 ⑤ 크기별 성능을 정직하게 보고하기 ⑥ 변경관리 계획서를 코드로 |
| 면접용 한 장 | 문제 → 구조 → 위험 대응 → 결과 숫자 → 한계 |

---

## 26. 배울 것

| 시점 | 개념 | 확인 방법 |
|---|---|---|
| 착수 전 | 뇌동맥류, CTA·TOF-MRA 차이, 판독 흐름 | 두 검사의 장단점과 AI의 역할을 설명할 수 있다 |
| 착수 전 | DICOM 구조(Study·Series·Instance, UID, FoR), PACS, 좌표계 | 팬텀 좌표를 왕복 검산할 수 있다 |
| 1~2주 | Docker compose로 Orthanc 2대, Lua, REST, DICOMweb, Taskfile | `task stack-up`만으로 PACS 왕복이 된다 |
| 3~4주 | PostgreSQL 큐(SKIP LOCKED, LISTEN/NOTIFY), 비식별 프로필 | 강제 종료 시험·grep 0건 시험 통과 |
| 5~7주 | 3D UNet, 후보 생성, 패치 분류, ONNX | 크기 구간별 성능표를 낼 수 있다 |
| 7~8주 | DICOM SEG·SR(TID 1500), highdicom | 결과가 표준 뷰어에서 열린다 |
| 8주 | 환자 단위 평가, 부트스트랩 신뢰구간, FROC | 보고서 자동 생성 |
| 9~10주 | 디지털의료제품법, AI 가이드라인, 변경관리, IEC 62304·ISO 14971 구조 | 규제 문서 세트와 추적표를 낼 수 있다 |

---

## 27. 참고 출처

- TopCoW 데이터 (Zenodo): https://zenodo.org/records/15692630
- TopCoW 챌린지 데이터 안내: https://topcow24.grand-challenge.org/data/
- TopCoW 논문: https://arxiv.org/abs/2312.17670
- Lausanne TOF-MRA 동맥류 데이터 (OpenNeuro ds003949): https://openneuro.org/datasets/ds003949
- Di Noto 외, Towards Automated Brain Aneurysm Detection in TOF-MRA (Neuroinformatics): https://link.springer.com/article/10.1007/s12021-022-09597-0
- ADAM 챌린지: https://adam.isi.uu.nl/
- 식약처 보도참고, AI 디지털의료기기 변경관리 계획서 심사기준 마련 (2026-06-26): https://www.mfds.go.kr/brd/m_99/view.do?seq=50128
- 디지털의료기기 표시기재 가이드라인 개정 해설 (메디칼타임즈): https://medicaltimes.com/Main/News/NewsView.html?ID=1169875
- DICOM PS3.15 부록 E (비식별 프로필), highdicom 문서, Orthanc Book — 착수 시 최신 판 확인
