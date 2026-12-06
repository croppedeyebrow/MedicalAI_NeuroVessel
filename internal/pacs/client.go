// 파일: internal/pacs/client.go
// 목적: Orthanc 이 응답하는지 기본 인증과 3초 제한으로 확인한다.
// 기능:
//   - New: 주소에서 사용자·비밀번호를 분리
//   - Health: GET /system 이 200 이면 살아 있음
// 연관:
//   - internal/pacs/doc.go — 패키지 설명
//   - internal/app/system_handlers.go — pacs:health 캐시가 Health 를 부른다. 트랜잭션 밖에서만.
//   - internal/config/config.go — NV_PACS_URL·NV_AINODE_URL
//   - deploy/orthanc/pacs.json — 개발 계정
//   - deploy/orthanc/ainode.json — 개발 계정
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: TST-SYS-002

package pacs

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const healthTimeout = 3 * time.Second

// Client 는 Orthanc 한 대의 /system 만 호출한다.
type Client struct {
	systemURL string
	user      string
	pass      string
	http      *http.Client
}

// New 는 rawURL 에서 기본 인증 정보와 /system 주소를 만든다.
// 호출: internal/app. 주소가 http(s) 가 아니거나 호스트가 없으면 오류다.
func New(rawURL string) (*Client, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("orthanc 주소가 올바르지 않다")
	}
	user := ""
	pass := ""
	if parsed.User != nil {
		user = parsed.User.Username()
		pass, _ = parsed.User.Password()
		parsed.User = nil
	}
	systemURL, err := url.JoinPath(parsed.String(), "system")
	if err != nil {
		return nil, fmt.Errorf("orthanc 주소가 올바르지 않다")
	}
	return &Client{
		systemURL: systemURL,
		user:      user,
		pass:      pass,
		http:      &http.Client{Timeout: healthTimeout},
	}, nil
}

// Health 는 GET /system 이 200 이면 true 를 돌려준다.
// 호출: 상태 API 의 캐시 로더. 트랜잭션 안에서 부르지 않는다.
// 응답 본문은 읽기만 하고 로그나 반환 값에 넣지 않는다.
func (c *Client) Health(ctx context.Context) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.systemURL, nil)
	if err != nil {
		return false, err
	}
	if c.user != "" {
		req.SetBasicAuth(c.user, c.pass)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("orthanc 상태 코드 %d", resp.StatusCode)
	}
	return true, nil
}
