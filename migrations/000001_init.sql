-- +goose Up
DROP TABLE IF EXISTS absence_attachments CASCADE;
DROP TABLE IF EXISTS absences CASCADE;
DROP TABLE IF EXISTS user_positions CASCADE;
DROP TABLE IF EXISTS users CASCADE;

CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY,
    full_name TEXT,
    external_id TEXT,
    tsu_accounts_id TEXT,
    tsu_linked BOOLEAN DEFAULT FALSE,
    is_teacher BOOLEAN DEFAULT FALSE,
    is_student BOOLEAN DEFAULT FALSE,
    is_dean_office BOOLEAN DEFAULT FALSE,
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_positions (
    id SERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    position_type VARCHAR(64),
    status VARCHAR(16),
    nationality_type VARCHAR(16),
    faculty_name VARCHAR(128),
    department_name VARCHAR(64),
    program_name VARCHAR(64),
    stream_name VARCHAR(64),
    group_code VARCHAR(16),
    group_name VARCHAR(32)
);

CREATE TABLE IF NOT EXISTS absences (
    id SERIAL PRIMARY KEY,
    student_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    application_type VARCHAR(20) NOT NULL,
    date_from TIMESTAMP NOT NULL,
    date_to TIMESTAMP NOT NULL,
    related_to BIGINT DEFAULT NULL,
    application_status VARCHAR(10) DEFAULT 'pending',
    rejection_reason TEXT,
    create_time TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS absence_attachments (
    id SERIAL PRIMARY KEY,
    application_id BIGINT NOT NULL REFERENCES absences(id) ON DELETE CASCADE,
    file_id VARCHAR(512) NOT NULL,
    file_name VARCHAR(256) NOT NULL,
    mime_type TEXT NOT NULL,
    file_type VARCHAR(64) NOT NULL,
    storage_url TEXT NOT NULL,
    uploaded_at TIMESTAMP DEFAULT NOW()
);


CREATE INDEX idx_abs_users_tsu_accounts_id ON users(tsu_accounts_id);
CREATE INDEX idx_abs_user_positions_user_id ON user_positions(user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_abs_users_tsu_accounts_id;
DROP INDEX IF EXISTS idx_abs_user_positions_user_id;
DROP TABLE IF EXISTS absence_attachments;
DROP TABLE IF EXISTS absences;
DROP TABLE IF EXISTS user_positions;
DROP TABLE IF EXISTS users;