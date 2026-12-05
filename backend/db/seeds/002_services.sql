INSERT INTO services (code, name, price, daily_quota) VALUES
    ('EXP', 'Layanan Express', 150000, 3),
    ('REG', 'Layanan Reguler',  75000, 10),
    ('PRM', 'Layanan Premium', 250000, 5)
ON CONFLICT (code) DO UPDATE SET
    name        = excluded.name,
    price       = excluded.price,
    daily_quota = excluded.daily_quota;
