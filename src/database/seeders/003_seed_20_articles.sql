INSERT INTO articles_kd7 (
    id,
    author_id,
    title,
    body,
    created_at
)
SELECT
    gen_random_uuid()::TEXT,
    CASE
        WHEN i <= 6 THEN '550e8400-e29b-41d4-a716-446655440001'
        WHEN i <= 13 THEN '550e8400-e29b-41d4-a716-446655440002'
        ELSE '550e8400-e29b-41d4-a716-446655440003'
    END,
    'Artikel Kumparan #' || i,
    'Ini adalah konten artikel nomor ' || i ||
    '. Artikel ini dibuat untuk pengujian backend assessment Kumparan.',
    NOW() - (i || ' hours')::INTERVAL
FROM generate_series(1, 20) AS i;