// Package store berisi seluruh akses PostgreSQL.
package store

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

var (
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrTokenExpired = errors.New("token kedaluwarsa")
)

type Store struct{ DB *pgxpool.Pool }

func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	s := &Store{DB: pool}
	if err := s.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrasi database: %w", err)
	}
	return s, nil
}

func (s *Store) migrate(ctx context.Context) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// Kunci agar dua proses server tidak bermigrasi bersamaan.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7203511)`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY)`); err != nil {
			return err
		}
		for _, f := range files {
			var done bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name=$1)`, f).Scan(&done); err != nil {
				return err
			}
			if done {
				continue
			}
			sql, err := migrations.ReadFile(f)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("%s: %w", f, err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations VALUES ($1)`, f); err != nil {
				return err
			}
		}
		return nil
	})
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// ---- Proktor ----

type Proctor struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	RoomName  string `json:"room_name"`
}

const proctorCols = `p.id, p.email, p.name, p.avatar_url, p.room_name`

func scanProctor(r pgx.Row) (Proctor, error) {
	var p Proctor
	err := r.Scan(&p.ID, &p.Email, &p.Name, &p.AvatarURL, &p.RoomName)
	return p, notFound(err)
}

// UpsertProctor menerima email yang sudah huruf kecil dan sudah terverifikasi.
func (s *Store) UpsertProctor(ctx context.Context, email, name, avatar string) (Proctor, error) {
	return scanProctor(s.DB.QueryRow(ctx, `
		INSERT INTO proctors AS p (email, name, avatar_url) VALUES ($1,$2,$3)
		ON CONFLICT (email) DO UPDATE SET name=EXCLUDED.name, avatar_url=EXCLUDED.avatar_url
		RETURNING `+proctorCols, email, name, avatar))
}

func (s *Store) SetRoomName(ctx context.Context, proctorID, room string) (Proctor, error) {
	return scanProctor(s.DB.QueryRow(ctx,
		`UPDATE proctors p SET room_name=$2 WHERE id=$1 RETURNING `+proctorCols, proctorID, room))
}

func (s *Store) CreateWebSession(ctx context.Context, hash []byte, proctorID string, expires time.Time) error {
	if _, err := s.DB.Exec(ctx, `DELETE FROM web_sessions WHERE expires_at < now()`); err != nil {
		return err
	}
	_, err := s.DB.Exec(ctx, `INSERT INTO web_sessions VALUES ($1,$2,$3)`, hash, proctorID, expires)
	return err
}

func (s *Store) DeleteWebSession(ctx context.Context, hash []byte) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM web_sessions WHERE token_hash=$1`, hash)
	return err
}

func (s *Store) ProctorBySession(ctx context.Context, hash []byte) (Proctor, error) {
	return scanProctor(s.DB.QueryRow(ctx, `SELECT `+proctorCols+`
		FROM web_sessions w JOIN proctors p ON p.id=w.proctor_id
		WHERE w.token_hash=$1 AND w.expires_at > now()`, hash))
}

// ---- Ujian ----

type Exam struct {
	ID               string     `json:"id"`
	URL              string     `json:"url"`
	ExtraHosts       []string   `json:"extra_hosts"`
	Token            string     `json:"token"`
	TokenExpiresAt   time.Time  `json:"token_expires_at"`
	CreatedAt        time.Time  `json:"created_at"`
	ClosedAt         *time.Time `json:"closed_at"`
	ParticipantCount int        `json:"participant_count"`
}

const examSelect = `SELECT e.id, e.url, e.extra_hosts, e.token, e.token_expires_at, e.created_at, e.closed_at,
	(SELECT count(*) FROM participants x WHERE x.exam_id=e.id) FROM exams e `

func scanExam(r pgx.Row) (Exam, error) {
	var e Exam
	err := r.Scan(&e.ID, &e.URL, &e.ExtraHosts, &e.Token, &e.TokenExpiresAt, &e.CreatedAt, &e.ClosedAt, &e.ParticipantCount)
	return e, notFound(err)
}

// IssueToken memperbarui token ujian yang sedang terbuka bila URL-nya sama.
// Bila URL berbeda, ujian lama ditutup dan ujian baru dibuat.
func (s *Store) IssueToken(ctx context.Context, proctorID, url string, hosts []string, token string, ttl time.Duration) (Exam, error) {
	var id string
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// Kunci baris proktor supaya klik ganda tidak membuat dua ujian.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM proctors WHERE id=$1 FOR UPDATE`, proctorID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `UPDATE exams SET token=$3, extra_hosts=$4, token_expires_at=now()+$5::interval
			WHERE proctor_id=$1 AND url=$2 AND closed_at IS NULL RETURNING id`,
			proctorID, url, token, hosts, ttl).Scan(&id)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE exams SET closed_at=now() WHERE proctor_id=$1 AND closed_at IS NULL`, proctorID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO exams (proctor_id,url,extra_hosts,token,token_expires_at)
			VALUES ($1,$2,$3,$4,now()+$5::interval) RETURNING id`, proctorID, url, hosts, token, ttl).Scan(&id)
	})
	if err != nil {
		return Exam{}, err
	}
	return s.Exam(ctx, proctorID, id)
}

func (s *Store) Exam(ctx context.Context, proctorID, id string) (Exam, error) {
	return scanExam(s.DB.QueryRow(ctx, examSelect+`WHERE e.id=$2 AND e.proctor_id=$1`, proctorID, id))
}

func (s *Store) Exams(ctx context.Context, proctorID string) ([]Exam, error) {
	rows, err := s.DB.Query(ctx, examSelect+`WHERE e.proctor_id=$1 ORDER BY e.created_at DESC LIMIT 50`, proctorID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Exam, error) { return scanExam(r) })
}

func (s *Store) CloseExam(ctx context.Context, proctorID, id string) error {
	tag, err := s.DB.Exec(ctx, `UPDATE exams SET closed_at=COALESCE(closed_at,now()) WHERE id=$2 AND proctor_id=$1`, proctorID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// ---- Peserta ----

type Participant struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	DeviceName     string     `json:"device_name"`
	Platform       string     `json:"platform"`
	AppVersion     string     `json:"app_version"`
	Locked         bool       `json:"locked"`
	Online         bool       `json:"online"`
	ViolationCount int        `json:"violation_count"`
	JoinedAt       time.Time  `json:"joined_at"`
	LastSeenAt     time.Time  `json:"last_seen_at"`
	FinishedAt     *time.Time `json:"finished_at"`
}

func (s *Store) Participants(ctx context.Context, examID string, offlineAfter time.Duration) ([]Participant, error) {
	rows, err := s.DB.Query(ctx, `SELECT id,name,device_name,platform,app_version,locked,
		(finished_at IS NULL AND last_seen_at > now()-$2::interval),
		violation_count,joined_at,last_seen_at,finished_at
		FROM participants WHERE exam_id=$1 ORDER BY lower(name), joined_at`, examID, offlineAfter)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Participant])
}

// FinishByProctor melepas kunci satu peserta dari dashboard.
func (s *Store) FinishByProctor(ctx context.Context, proctorID, participantID string) error {
	tag, err := s.DB.Exec(ctx, `UPDATE participants p SET finished_at=COALESCE(p.finished_at,now())
		FROM exams e WHERE e.id=p.exam_id AND p.id=$2 AND e.proctor_id=$1`, proctorID, participantID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

type Activity struct {
	ID          int64     `json:"id"`
	Type        string    `json:"type"`
	Detail      string    `json:"detail"`
	IsViolation bool      `json:"is_violation"`
	OccurredAt  time.Time `json:"occurred_at"`
}

func (s *Store) Activities(ctx context.Context, proctorID, participantID string) ([]Activity, error) {
	rows, err := s.DB.Query(ctx, `SELECT a.id,a.type,a.detail,a.is_violation,a.occurred_at
		FROM activities a JOIN participants p ON p.id=a.participant_id JOIN exams e ON e.id=p.exam_id
		WHERE p.id=$2 AND e.proctor_id=$1 ORDER BY a.occurred_at DESC, a.id DESC LIMIT 500`, proctorID, participantID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Activity])
}

// ---- Aplikasi siswa ----

type JoinInput struct {
	ProctorEmail, Token, Name, DeviceID, DeviceName, Platform, AppVersion string
	SessionHash                                                           []byte
}

type JoinResult struct {
	ExamURL        string
	ExtraHosts     []string
	RoomName       string
	ProctorName    string
	ViolationCount int
}

func (s *Store) Join(ctx context.Context, in JoinInput) (JoinResult, error) {
	var out JoinResult
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var examID, participantID string
		var valid, created bool
		err := tx.QueryRow(ctx, `SELECT e.id,e.url,e.extra_hosts,p.room_name,p.name,e.token_expires_at>now()
			FROM exams e JOIN proctors p ON p.id=e.proctor_id
			WHERE p.email=$1 AND e.token=$2 AND e.closed_at IS NULL`, in.ProctorEmail, in.Token).
			Scan(&examID, &out.ExamURL, &out.ExtraHosts, &out.RoomName, &out.ProctorName, &valid)
		if err != nil {
			return notFound(err)
		}
		if !valid {
			return ErrTokenExpired
		}
		// Perangkat dan nama yang sama, belum selesai: lanjutkan baris lama.
		err = tx.QueryRow(ctx, `INSERT INTO participants AS p
			(exam_id,token_hash,name,device_id,device_name,platform,app_version) VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (exam_id,device_id,lower(name)) WHERE finished_at IS NULL
			DO UPDATE SET token_hash=EXCLUDED.token_hash, last_seen_at=now(), locked=false,
				device_name=EXCLUDED.device_name, app_version=EXCLUDED.app_version
			RETURNING id, (xmax = 0)`,
			examID, in.SessionHash, in.Name, in.DeviceID, in.DeviceName, in.Platform, in.AppVersion).Scan(&participantID, &created)
		if err != nil {
			return err
		}
		ev := Event{Type: "joined", OccurredAt: time.Now()}
		if !created {
			ev.Type, ev.IsViolation = "rejoined", true
		}
		events := []Event{ev}
		if created {
			// Nama yang sama di perangkat lain bisa berarti orang lain ikut mengerjakan.
			var other string
			err = tx.QueryRow(ctx, `SELECT COALESCE(NULLIF(device_name,''),platform) FROM participants
				WHERE exam_id=$1 AND lower(name)=lower($2) AND device_id<>$3 ORDER BY joined_at DESC LIMIT 1`,
				examID, in.Name, in.DeviceID).Scan(&other)
			if err == nil {
				events = append(events, Event{Type: "duplicate_name", Detail: other, IsViolation: true, OccurredAt: time.Now()})
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		out.ViolationCount, err = addEvents(ctx, tx, participantID, events)
		return err
	})
	return out, err
}

type Event struct {
	ClientID    string // UUID dari aplikasi agar pengiriman ulang tidak tercatat ganda
	Type        string
	Detail      string
	IsViolation bool
	OccurredAt  time.Time
}

// addEvents menyimpan aktivitas dan mengembalikan jumlah pelanggaran terbaru.
func addEvents(ctx context.Context, tx pgx.Tx, participantID string, events []Event) (int, error) {
	added := 0
	for _, e := range events {
		tag, err := tx.Exec(ctx, `INSERT INTO activities (participant_id,client_id,type,detail,is_violation,occurred_at)
			VALUES ($1,COALESCE(NULLIF($2,'')::uuid,gen_random_uuid()),$3,$4,$5,$6)
			ON CONFLICT (participant_id,client_id) DO NOTHING`,
			participantID, e.ClientID, e.Type, e.Detail, e.IsViolation, e.OccurredAt)
		if err != nil {
			return 0, err
		}
		if e.IsViolation {
			added += int(tag.RowsAffected())
		}
	}
	var count int
	err := tx.QueryRow(ctx, `UPDATE participants SET violation_count=violation_count+$2 WHERE id=$1 RETURNING violation_count`,
		participantID, added).Scan(&count)
	return count, err
}

type SyncResult struct {
	Finished       bool
	RoomName       string
	ViolationCount int
}

// Sync mencatat kehadiran dan aktivitas. finish menandai peserta selesai.
func (s *Store) Sync(ctx context.Context, sessionHash []byte, locked, finish bool, events []Event) (SyncResult, error) {
	var out SyncResult
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var id string
		var alreadyFinished bool
		err := tx.QueryRow(ctx, `UPDATE participants p SET last_seen_at=now(), locked=$2
			FROM exams e JOIN proctors r ON r.id=e.proctor_id
			WHERE p.token_hash=$1 AND e.id=p.exam_id
			RETURNING p.id, p.finished_at IS NOT NULL, e.closed_at IS NOT NULL, r.room_name`, sessionHash, locked && !finish).
			Scan(&id, &alreadyFinished, &out.Finished, &out.RoomName)
		if err != nil {
			return notFound(err)
		}
		if finish && !alreadyFinished {
			events = append(events, Event{Type: "finished", OccurredAt: time.Now()})
		}
		if out.ViolationCount, err = addEvents(ctx, tx, id, events); err != nil {
			return err
		}
		out.Finished = out.Finished || alreadyFinished || finish
		if out.Finished && !alreadyFinished {
			_, err = tx.Exec(ctx, `UPDATE participants SET finished_at=now(), locked=false WHERE id=$1`, id)
		}
		return err
	})
	return out, err
}
