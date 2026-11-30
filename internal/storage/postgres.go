package storage

import (
	"context"
	"database/sql"

	"github.com/albionmaksbad-jpg/distributed-job-queue/internal/job"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Postgres struct {
	db *sql.DB
}

func Open(ctx context.Context, dsn string) (*Postgres, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return &Postgres{db: db}, nil
}

func (s *Postgres) Close() error {
	return s.db.Close()
}

func (s *Postgres) Create(ctx context.Context, in job.CreateInput) (job.Job, error) {
	var j job.Job
	var payload []byte
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO jobs (id, job_type, payload)
		VALUES (gen_random_uuid(), $1, $2::jsonb)
		RETURNING id::text, job_type, payload, status, attempts, max_attempts, created_at, updated_at
	`, in.Type, []byte(in.Payload)).Scan(
		&j.ID,
		&j.Type,
		&payload,
		&j.Status,
		&j.Attempts,
		&j.MaxAttempts,
		&j.CreatedAt,
		&j.UpdatedAt,
	)
	if err != nil {
		return job.Job{}, err
	}
	j.Payload = payload
	return j, nil
}
