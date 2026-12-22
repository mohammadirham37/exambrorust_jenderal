package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// ProctorSummary adalah satu baris di halaman superadmin.
type ProctorSummary struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	RoomName     string    `json:"room_name"`
	CreatedAt    time.Time `json:"created_at"`
	ExamCount    int       `json:"exam_count"`
	ExamOpen     bool      `json:"exam_open"`
	StudentCount int       `json:"student_count"`
	OnlineCount  int       `json:"online_count"`
}

func (s *Store) ProctorSummaries(ctx context.Context, offlineAfter time.Duration) ([]ProctorSummary, error) {
	rows, err := s.DB.Query(ctx, `SELECT p.id, p.email, p.name, p.room_name, p.created_at,
		count(DISTINCT e.id), COALESCE(bool_or(e.id IS NOT NULL AND e.closed_at IS NULL), false), count(x.id),
		count(x.id) FILTER (WHERE x.finished_at IS NULL AND x.last_seen_at > now()-$1::interval)
		FROM proctors p LEFT JOIN exams e ON e.proctor_id=p.id LEFT JOIN participants x ON x.exam_id=e.id
		GROUP BY p.id ORDER BY p.created_at DESC`, offlineAfter)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[ProctorSummary])
}

func (s *Store) Proctor(ctx context.Context, id string) (Proctor, error) {
	return scanProctor(s.DB.QueryRow(ctx, `SELECT `+proctorCols+` FROM proctors p WHERE p.id=$1`, id))
}

func (s *Store) ExamOwner(ctx context.Context, examID string) (id string, err error) {
	err = s.DB.QueryRow(ctx, `SELECT proctor_id FROM exams WHERE id=$1`, examID).Scan(&id)
	return id, notFound(err)
}

func (s *Store) ParticipantOwner(ctx context.Context, participantID string) (id string, err error) {
	err = s.DB.QueryRow(ctx, `SELECT e.proctor_id FROM participants p JOIN exams e ON e.id=p.exam_id WHERE p.id=$1`,
		participantID).Scan(&id)
	return id, notFound(err)
}
