INSERT INTO users (name, created_at, updated_at)
VALUES
    ('Alice Johnson', NOW(), NOW()),
    ('Bob Smith', NOW(), NOW()),
    ('Charlie Brown', NOW(), NOW()),
    ('David Wilson', NOW(), NOW()),
    ('Emma Davis', NOW(), NOW()),
    ('Frank Miller', NOW(), NOW()),
    ('Grace Taylor', NOW(), NOW()),
    ('Henry Anderson', NOW(), NOW()),
    ('Isabella Thomas', NOW(), NOW()),
    ('Jack Moore', NOW(), NOW()),
    ('Liam Martin', NOW(), NOW()),
    ('Olivia Jackson', NOW(), NOW()),
    ('Noah White', NOW(), NOW()),
    ('Ava Harris', NOW(), NOW()),
    ('Ethan Clark', NOW(), NOW()),
    ('Sophia Lewis', NOW(), NOW()),
    ('Mason Robinson', NOW(), NOW()),
    ('Mia Walker', NOW(), NOW()),
    ('Lucas Hall', NOW(), NOW()),
    ('Amelia Allen', NOW(), NOW()),
    ('James Young', NOW(), NOW()),
    ('Charlotte King', NOW(), NOW()),
    ('Benjamin Wright', NOW(), NOW()),
    ('Harper Scott', NOW(), NOW()),
    ('Daniel Green', NOW(), NOW());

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