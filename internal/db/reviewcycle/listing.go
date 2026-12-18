package reviewcycle

import (
	"context"
	"database/sql"
	"fmt"
)

// listing begins a read without JIT compilation. The queries listing someone's reviews repeat the access rules for
// each, so Postgres estimates them as costly enough to compile, which takes seconds where running them takes
// milliseconds.
func (s *Service) listing(ctx context.Context) (*sql.Tx, error) {
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("review listing begin error: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `SET LOCAL jit = off`); err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("review listing settings error: %w", err)
	}

	return tx, nil
}
