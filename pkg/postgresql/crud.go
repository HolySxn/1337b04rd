package postgresql

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("not found")

// Querier interface defines methods to execute queries against the database.
func queryRows[S any](ctx context.Context, querier Querier, sql string, args ...any) ([]S, error) {
	rows, err := querier.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	entities, err := pgx.CollectRows(rows, pgx.RowToStructByPos[S])
	if err != nil {
		return nil, err
	}

	return entities, nil
}

// func queryRow[S any](ctx context.Context, querier Querier, sql string, args ...any) (S, error) {
// 	var entityS S
// 	err := querier.QueryRow(ctx, sql, args...).Scan(&entityS)
// 	if err != nil {
// 		return entityS, err
// 	}
// 	return entityS, nil

// }

// GetOne retrieves a single entity from the database.
func GetOne[S any](ctx context.Context, querier Querier, sql string, args ...any) (*S, error) {
	entities, err := GetMany[S](ctx, querier, sql, args...)
	if err != nil {
		return nil, err
	}

	if len(entities) == 0 {
		return nil, ErrNotFound
	}

	return &entities[0], nil
}

// GetMany retrieves multiple entities from the database.
func GetMany[S any](ctx context.Context, querier Querier, sql string, args ...any) ([]S, error) {
	return queryRows[S](ctx, querier, sql, args...)
}
