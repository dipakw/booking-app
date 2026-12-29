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