// 파일: internal/platform/db/tx.go
// 목적: 트랜잭션 경계를 한 함수로 묶어 서비스 계층 밖에서 열리지 않게 한다.
// 기능:
//   - InTx: lock_timeout 3초, 커밋·롤백·재패닉
//   - CommitWith: 커밋은 하고 오류는 돌려주는 표시
// 연관:
//   - internal/platform/db/doc.go — 패키지 설명
//   - internal/platform/db/db.go — MapError
//   - internal/platform/bus/publish.go — InTx 안에서만 Publish
//   - internal/platform/bus/publish_test.go — 롤백 시 NOTIFY 없음 (TST-SYS-001)
//   - worker/nvworker/db.py — Python 쪽 같은 격리·잠금
//   - docs/ai-tasks/00-공통규칙.md — 트랜잭션 안에서 Orthanc·HTTP 금지
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: HAZ-11 / TST-SYS-001

package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// lockTimeout 은 모든 트랜잭션이 잠금을 기다리는 한도다.
const lockTimeout = "3s"

// commitWithError 는 커밋한 뒤 이 오류를 돌려주라는 표시다.
type commitWithError struct{ err error }

func (c commitWithError) Error() string { return c.err.Error() }

func (c commitWithError) Unwrap() error { return c.err }

// CommitWith 는 업무를 거절하면서도 지금까지의 쓰기는 남길 때 쓴다.
// 호출: InTx 의 fn 이 `return db.CommitWith(err)`. nil 이면 평범한 성공과 같다.
func CommitWith(err error) error {
	if err == nil {
		return nil
	}
	return commitWithError{err: err}
}

// InTx 는 트랜잭션 하나를 열어 fn 에 넘긴다.
// 호출: 서비스 계층만. 격리 수준은 READ COMMITTED 이고, 시작과 함께 lock_timeout 을 3초로 둔다.
// fn 이 nil 이면 커밋하고, 오류면 롤백하고, CommitWith 면 커밋한 뒤 그 오류를 돌려주고, 패닉이면 롤백 후 다시 패닉한다.
// fn 안에서는 Orthanc·HTTP 를 부르지 않는다.
func InTx(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return MapError(fmt.Errorf("트랜잭션을 시작할 수 없다: %w", err))
	}

	committed := false
	defer func() {
		if recovered := recover(); recovered != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(recovered)
		}
		if !committed {
			_ = tx.Rollback(context.WithoutCancel(ctx))
		}
	}()

	if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '"+lockTimeout+"'"); err != nil {
		return MapError(fmt.Errorf("lock_timeout 을 설정할 수 없다: %w", err))
	}

	fnErr := fn(ctx, tx)

	var commitWith commitWithError
	wantsCommit := fnErr == nil || errors.As(fnErr, &commitWith)
	if !wantsCommit {
		return MapError(fnErr)
	}

	if err := tx.Commit(ctx); err != nil {
		return MapError(fmt.Errorf("커밋할 수 없다: %w", err))
	}
	committed = true

	if commitWith.err != nil {
		return commitWith.err
	}
	return nil
}
