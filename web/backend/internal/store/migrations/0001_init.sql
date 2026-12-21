CREATE TABLE proctors (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email       text NOT NULL UNIQUE CHECK (email = lower(email)),
    name        text NOT NULL,
    avatar_url  text NOT NULL DEFAULT '',
    room_name   text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE web_sessions (
    token_hash  bytea PRIMARY KEY,
    proctor_id  uuid NOT NULL REFERENCES proctors(id) ON DELETE CASCADE,
    expires_at  timestamptz NOT NULL
);

CREATE TABLE exams (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    proctor_id       uuid NOT NULL REFERENCES proctors(id) ON DELETE CASCADE,
    url              text NOT NULL,
    extra_hosts      text[] NOT NULL DEFAULT '{}',
    token            text NOT NULL,
    token_expires_at timestamptz NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    closed_at        timestamptz
);
CREATE INDEX exams_proctor_idx ON exams (proctor_id, created_at DESC);
-- Satu proktor hanya punya satu ujian terbuka.
CREATE UNIQUE INDEX exams_one_open_idx ON exams (proctor_id) WHERE closed_at IS NULL;

CREATE TABLE participants (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    exam_id         uuid NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    token_hash      bytea NOT NULL UNIQUE,
    name            text NOT NULL,
    device_id       text NOT NULL,
    device_name     text NOT NULL DEFAULT '',
    platform        text NOT NULL,
    app_version     text NOT NULL DEFAULT '',
    locked          boolean NOT NULL DEFAULT false,
    violation_count integer NOT NULL DEFAULT 0,
    joined_at       timestamptz NOT NULL DEFAULT now(),
    last_seen_at    timestamptz NOT NULL DEFAULT now(),
    finished_at     timestamptz
);
CREATE INDEX participants_exam_idx ON participants (exam_id, joined_at);
CREATE UNIQUE INDEX participants_active_device_idx
    ON participants (exam_id, device_id, lower(name)) WHERE finished_at IS NULL;

CREATE TABLE activities (
    id             bigserial PRIMARY KEY,
    participant_id uuid NOT NULL REFERENCES participants(id) ON DELETE CASCADE,
    client_id      uuid NOT NULL DEFAULT gen_random_uuid(),
    type           text NOT NULL,
    detail         text NOT NULL DEFAULT '',
    is_violation   boolean NOT NULL,
    occurred_at    timestamptz NOT NULL,
    UNIQUE (participant_id, client_id)
);
