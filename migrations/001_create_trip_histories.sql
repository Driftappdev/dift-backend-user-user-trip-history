-- ===============================
-- EXTENSIONS
-- ===============================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ===============================
-- ENUM TYPE
-- ===============================
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'trip_status') THEN
        CREATE TYPE trip_status AS ENUM (
            'created',
            'started',
            'completed',
            'cancelled'
        );
    END IF;
END$$;

-- ===============================
-- MAIN TABLE
-- ===============================
CREATE TABLE IF NOT EXISTS trip_histories (
    trip_id        UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id        UUID NOT NULL,
    driver_id      UUID NOT NULL,

    origin_lat         NUMERIC(10,6) NOT NULL,
    origin_lng         NUMERIC(10,6) NOT NULL,
    destination_lat    NUMERIC(10,6) NOT NULL,
    destination_lng    NUMERIC(10,6) NOT NULL,

    fare           NUMERIC(12,2) NOT NULL CHECK (fare >= 0),

    status         trip_status NOT NULL,

    start_time     TIMESTAMPTZ NOT NULL,
    end_time       TIMESTAMPTZ,

    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ===============================
-- INDEXES
-- ===============================

-- Query by user
CREATE INDEX IF NOT EXISTS idx_trip_histories_user_id
ON trip_histories (user_id);

-- Timeline query (most common use case)
CREATE INDEX IF NOT EXISTS idx_trip_histories_user_start_time
ON trip_histories (user_id, start_time DESC);

-- Query by driver (admin / analytics)
CREATE INDEX IF NOT EXISTS idx_trip_histories_driver_id
ON trip_histories (driver_id);

-- Status filtering
CREATE INDEX IF NOT EXISTS idx_trip_histories_status
ON trip_histories (status);

-- ===============================
-- AUTO UPDATE updated_at
-- ===============================

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
   NEW.updated_at = now();
   RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_set_updated_at ON trip_histories;

CREATE TRIGGER trg_set_updated_at
BEFORE UPDATE ON trip_histories
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();