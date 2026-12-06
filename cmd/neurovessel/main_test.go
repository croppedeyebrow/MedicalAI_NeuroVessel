// 파일: cmd/neurovessel/main_test.go
// 목적: help 가 하위 명령 이름을 출력하고, 아직 없는 명령은 성공으로 끝나지 않음을 증명한다.
// 기능:
//   - TestHelp_PrintsSubcommands: help 종료 코드 0 과 명령 이름
//   - TestUnimplemented_DoesNotSucceed: gateway·seed·models·monitor 는 아직 동작하지 않음
// 연관:
//   - cmd/neurovessel/main.go — Run
//   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
//   - 요구사항: 없음 (기반 코드)

package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHelp_PrintsSubcommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("help 종료 코드 = %d, stderr = %s", code, stderr.String())
	}
	out := stdout.String()
	for _, name := range []string{"serve", "gateway", "migrate", "seed", "models", "monitor", "help"} {
		if !strings.Contains(out, name) {
			t.Fatalf("help 출력에 %s 가 없다: %s", name, out)
		}
	}
}

func TestUnimplemented_DoesNotSucceed(t *testing.T) {
	for _, cmd := range []string{"gateway", "seed", "models", "monitor"} {
		var stdout, stderr bytes.Buffer
		if code := Run([]string{cmd}, &stdout, &stderr); code == 0 {
			t.Fatalf("%s 는 아직 성공하면 안 된다", cmd)
		}
	}
}
