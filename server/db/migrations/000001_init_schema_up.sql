-- Serial counters (prefix + year scoped)
CREATE TABLE serial_counters (
    prefix  TEXT    NOT NULL,
    year    INTEGER NOT NULL,
    counter INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (prefix, year)
);

-- Observations table
CREATE TABLE observations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    prefix   TEXT    NOT NULL DEFAULT 'PMS-OBS',
    year     INTEGER NOT NULL DEFAULT EXTRACT(YEAR FROM NOW())::int,
    sequence INTEGER NOT NULL,

    -- Computed serial number
    serial_number TEXT GENERATED ALWAYS AS (
        prefix || '-' || year || '-' || LPAD(sequence::text, 4, '0')
    ) STORED UNIQUE,

    observation_date         DATE        NOT NULL,
    location                 TEXT        NOT NULL DEFAULT '',
    observer_name            TEXT        NOT NULL DEFAULT '',
    observer_position        TEXT        NOT NULL DEFAULT '',
    description              TEXT        NOT NULL DEFAULT '',
    corrective_actions       TEXT        NOT NULL DEFAULT '',
    responsible              TEXT        NOT NULL DEFAULT '',
    closing_date             DATE,

    corrective_action_status TEXT        NOT NULL DEFAULT ''
        CHECK (corrective_action_status IN ('', 'OPEN', 'IN_PROGRESS', 'CLOSED')),

    hse_observation_type     TEXT        NOT NULL DEFAULT ''
        CHECK (hse_observation_type IN (
            '', 'SAFE_ACT', 'UNSAFE_ACT', 'NEAR_MISS',
            'UNSAFE_CONDITION', 'IMPROVEMENT_OPPORTUNITY'
        )),

    status TEXT NOT NULL DEFAULT 'OPEN'
        CHECK (status IN ('OPEN', 'CLOSED')),

    categories          JSONB       NOT NULL DEFAULT '[]'::jsonb,
    additional_comments TEXT        NOT NULL DEFAULT '',
    submitted_by        TEXT        NOT NULL DEFAULT '',
    submitted_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_observations_submitted_at  ON observations(submitted_at DESC);
CREATE INDEX idx_observations_status        ON observations(status);
CREATE INDEX idx_observations_hse_type      ON observations(hse_observation_type);
CREATE INDEX idx_observations_year_sequence ON observations(year, sequence);