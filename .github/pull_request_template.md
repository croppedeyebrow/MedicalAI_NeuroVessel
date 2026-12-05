<!--
파일: .github/pull_request_template.md
목적: PR 본문 형식을 통일한다.
기능: 작업·변경·확인·안전 점검·리뷰 포인트 칸
연관:
  - docs/ai-tasks/00-공통규칙.md — 2장 PR 규칙, 5장 완료 정의, 7장 리뷰
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
-->

## 작업

- 지시문서: `docs/ai-tasks/...`
- 브랜치:
- 요구사항 / 위험 / 시험: REQ- / HAZ- / TST-

## 변경 내용

-

## 확인

- [ ] `task lint test test-py test-web`
- [ ] `task test-stack` (Orthanc 왕복 — 해당 시, 로컬 결과 요약 첨부)
- [ ] 동시성·강제 종료 시험 (해당 시)
- [ ] 마이그레이션 up → down → up (해당 시)
- [ ] 쓰기 API 멱등키·감사 기록 (해당 시)
- [ ] 계층 6칸 완성 (DB·백엔드·캐싱·통신·프론트·시험), 화면 캡처 첨부
- [ ] 모든 새·수정 파일 헤더 주석, `task check-headers`

```
(확인 명령 출력 요약)
```

## 안전 점검 (해당 항목만)

- [ ] 좌표: `geometry.py` 경유, TST-COORD 통과
- [ ] 식별 정보: 로그·이벤트·예외에 태그 값 없음, `check_phi_logging` 통과
- [ ] 결과 연결: `relink.py` 단일 경로, 4중 검증
- [ ] 결과 상태 4종 문구·색 규칙
- [ ] HAZ 파일 변경 커밋에 `Refs:` 꼬리말

## 리뷰 포인트

- 트랜잭션 경계 (트랜잭션 안 네트워크 호출 없음):
- 만들지 않은 것:
- 성능 숫자 (모델 작업일 때, 목표 미달이어도 그대로):
