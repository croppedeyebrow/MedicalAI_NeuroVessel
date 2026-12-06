// 파일: internal/config/config.go
// 목적: 환경변수와 선택적 .env 에서 서버 설정을 읽어 기본값만으로도 뜨게 한다.
// 기능:
//   - Config: DB·수신 주소·Orthanc·로그·쿠키
//   - Load, LoadFrom: 환경변수 → .env → 기본값
// 연관:
//   - internal/config/doc.go — 패키지 설명
//   - .env.example — 같은 기본값
//   - cmd/neurovessel/serve.go — Load
//   - cmd/neurovessel/migrate.go — DBURL
//   - deploy/compose.dev.yml — 개발 DB·Orthanc 포트
//   - internal/pacs/client.go — PACSURL·AINodeURL
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// 기본값은 .env.example 과 같아야 한다.
const (
	// DefaultDBURL 은 개발 DB 주소다.
	DefaultDBURL = "postgres://nv:nv@localhost:55433/nv?sslmode=disable"
	// DefaultAddr 는 HTTP 수신 주소다.
	DefaultAddr = ":8090"
	// DefaultLogLevel 은 로그 수준이다.
	DefaultLogLevel = "info"
	// DefaultPACSURL 은 개발 PACS(Orthanc) 주소다.
	DefaultPACSURL = "http://nv:nv@localhost:8042"
	// DefaultAINodeURL 은 개발 AI 노드(Orthanc) 주소다.
	DefaultAINodeURL = "http://nv:nv@localhost:8043"
)

// Config 는 서버가 뜨는 데 필요한 설정이다. 버전 문자열은 빌드 변수라 여기 없다.
type Config struct {
	DBURL        string
	Addr         string
	LogLevel     string
	CookieSecure bool
	PACSURL      string
	AINodeURL    string
}

// Load 는 현재 작업 디렉터리의 .env 를 보고 설정을 읽는다.
// 호출: cmd/neurovessel/serve.go, migrate.go.
func Load() (Config, error) {
	dir, err := os.Getwd()
	if err != nil {
		return Config{}, fmt.Errorf("작업 디렉터리를 알 수 없다: %w", err)
	}
	return LoadFrom(dir)
}

// LoadFrom 은 dir 의 .env 를 보고 설정을 읽는다.
// 우선순위는 환경변수, .env, 기본값이다. .env 가 없으면 넘어간다.
func LoadFrom(dir string) (Config, error) {
	fromFile, err := readDotEnv(filepath.Join(dir, ".env"))
	if err != nil {
		return Config{}, err
	}
	lookup := func(key, fallback string) string {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
		if value, ok := fromFile[key]; ok && value != "" {
			return value
		}
		return fallback
	}
	cfg := Config{
		DBURL:     lookup("NV_DB_URL", DefaultDBURL),
		Addr:      lookup("NV_ADDR", DefaultAddr),
		LogLevel:  lookup("NV_LOG_LEVEL", DefaultLogLevel),
		PACSURL:   lookup("NV_PACS_URL", DefaultPACSURL),
		AINodeURL: lookup("NV_AINODE_URL", DefaultAINodeURL),
	}
	secure := lookup("NV_COOKIE_SECURE", "false")
	cfg.CookieSecure, err = strconv.ParseBool(secure)
	if err != nil {
		return Config{}, fmt.Errorf("NV_COOKIE_SECURE 는 true 나 false 여야 한다")
	}
	return cfg, nil
}

func readDotEnv(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf(".env 를 읽을 수 없다: %w", err)
	}
	defer func() { _ = file.Close() }()

	values := map[string]string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key != "" {
			values[key] = value
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf(".env 를 읽는 중 오류: %w", err)
	}
	return values, nil
}
