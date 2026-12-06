// 파일: internal/platform/db/db.go
// 목적: PostgreSQL 연결 풀을 열고, SQLSTATE 를 업무 오류로 바꾼다.
// 기능:
//   - Open: 풀을 만들고 Ping 으로 확인
//   - MapError: 55P03·40P01·40001 → 503 LOCK_TIMEOUT
// 연관:
//   - internal/platform/db/doc.go — 패키지 설명
//   - internal/platform/db/tx.go — InTx 가 MapError 를 거친다
//   - internal/platform/apperr/apperr.go — LockTimeout
//   - internal/config/config.go — DBURL
//   - cmd/neurovessel/serve.go — Open 을 부른다
//   - deploy/compose.dev.yml — 개발 DB
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/apperr"
)

const (
	sqlStateLockNotAvailable     = "55P03"
	sqlStateDeadlockDetected     = "40P01"
	sqlStateSerializationFailure = "40001"
)

// Open 은 연결 풀을 만들고 한 번 Ping 해서 붙는지 확인한다.
// 호출: cmd/neurovessel/serve.go. 주소에 비밀번호가 있어도 오류 문자열로 풀지 않는다.
func Open(ctx context.Context, dbURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return nil, fmt.Errorf("DB 주소를 해석할 수 없다: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("DB 연결 풀을 만들 수 없다: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("DB 에 연결할 수 없다: %w", err)
	}
	return pool, nil
}

// MapError 는 PostgreSQL 오류를 업무 오류로 바꾼다.
// 호출: InTx. 잠금 대기 초과·교착·직렬화 실패는 503 LOCK_TIMEOUT 이다.
// 이미 apperr.Error 인 오류와 nil 은 그대로 돌려준다.
func MapError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := apperr.As(err); ok {
		return err
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case sqlStateLockNotAvailable, sqlStateDeadlockDetected, sqlStateSerializationFailure:
			return apperr.LockTimeout().Wrap(err)
		}
	}
	return err
}
