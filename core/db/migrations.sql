BEGIN;

DROP TABLE IF EXISTS
    users,
    events,
    ticket_tiers,
    bookings,
    payments
CASCADE;

COMMIT;

CREATE TABLE IF NOT EXISTS users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(255),
    description TEXT,
    starts_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ticket_tiers (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id BIGINT REFERENCES events(id),
    name VARCHAR(100),
    description TEXT,
    price_usd_cents INTEGER,
    total_quantity INTEGER NOT NULL DEFAULT 0,
    reserved_quantity INTEGER NOT NULL DEFAULT 0,
    sold_quantity INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT valid_ticket_inventory CHECK (
        total_quantity >= 0
        AND reserved_quantity >= 0
        AND sold_quantity >= 0
        AND reserved_quantity + sold_quantity <= total_quantity
    )
);

CREATE TABLE IF NOT EXISTS bookings (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    event_id BIGINT REFERENCES events(id),
    ticket_tier_id BIGINT REFERENCES ticket_tiers(id),
    quantity INTEGER,
    status VARCHAR(20),
    total_amount_cents BIGINT,
    idempotency_key VARCHAR(64),
    note TEXT,
    expires_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS payments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id BIGINT NOT NULL REFERENCES bookings(id),
    processor VARCHAR(50) NOT NULL,
    processor_payment_id VARCHAR(255),
    idempotency_key VARCHAR(64) NOT NULL,
    status VARCHAR(20) NOT NULL,
    amount_cents BIGINT NOT NULL,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT payments_idempotency_unique
        UNIQUE (booking_id, idempotency_key)
);


-- To fetch tiers relatted to an event
CREATE INDEX IF NOT EXISTS idx_ticket_tiers_event_id
    ON ticket_tiers(event_id);

-- To fetch bookings related to a user
CREATE INDEX IF NOT EXISTS idx_bookings_user_id
    ON bookings(user_id);

-- To fetch bookings for an event
CREATE INDEX IF NOT EXISTS idx_bookings_event_id
    ON bookings(event_id);

-- To fetch bookings for a ticket tier
CREATE INDEX IF NOT EXISTS idx_bookings_ticket_tier_id
    ON bookings(ticket_tier_id);

-- To find bookings by status
CREATE INDEX IF NOT EXISTS idx_bookings_status
    ON bookings(status);

-- For idempotency lookup
CREATE UNIQUE INDEX IF NOT EXISTS idx_bookings_idempotency
    ON bookings(user_id, idempotency_key);

-- Only one captured payment per booking.
CREATE UNIQUE INDEX payments_one_captured_per_booking
ON payments(booking_id)
WHERE status = 'captured';

CREATE INDEX payments_booking_id_idx
ON payments(booking_id);

-- Intial data for testing.
INSERT INTO users (name, created_at, updated_at)
VALUES
    ('Alice Johnson', NOW(), NOW()),
    ('Bob Smith', NOW(), NOW()),
    ('Charlie Brown', NOW(), NOW()),
    ('David Wilson', NOW(), NOW()),
    ('Emma Davis', NOW(), NOW());

WITH new_event AS (
    INSERT INTO events (name, description)
    VALUES (
        'Summer Music Festival',
        'A live music festival featuring local and international artists.'
    )
    RETURNING id
)
INSERT INTO ticket_tiers (
    event_id,
    name,
    price_usd_cents,
    total_quantity,
    reserved_quantity,
    sold_quantity
)
SELECT
    new_event.id,
    tiers.name,
    tiers.price_usd_cents,
    tiers.total_quantity,
    tiers.reserved_quantity,
    tiers.sold_quantity
FROM new_event
CROSS JOIN (
    VALUES
        ('VIP', 10000, 20, 0, 0),
        ('Front Row', 5000, 100, 0, 0),
        ('General Admission', 1000, 300, 0, 0)
) AS tiers(name, price_usd_cents, total_quantity, reserved_quantity, sold_quantity);