
INSERT INTO articles_kd7 (
    id,
    author_id,
    title,
    body,
    created_at
)
SELECT
    md5('kumparan-kd7-benchmark-' || seq)::uuid::text,

    CASE
        WHEN seq <= 300000 THEN 'a1000000-0000-4000-8000-000000000001'
        WHEN seq <= 400000 THEN 'a1000000-0000-4000-8000-000000000002'
        WHEN seq <= 500000 THEN 'a1000000-0000-4000-8000-000000000003'
        WHEN seq <= 600000 THEN 'a1000000-0000-4000-8000-000000000004'
        WHEN seq <= 680000 THEN 'a1000000-0000-4000-8000-000000000005'
        WHEN seq <= 750000 THEN 'a1000000-0000-4000-8000-000000000006'
        WHEN seq <= 810000 THEN 'a1000000-0000-4000-8000-000000000007'
        WHEN seq <= 870000 THEN 'a1000000-0000-4000-8000-000000000008'
        WHEN seq <= 920000 THEN 'a1000000-0000-4000-8000-000000000009'
        ELSE 'a1000000-0000-4000-8000-000000000010'
    END,

    CASE
        WHEN seq % 2 = 0
            THEN 'Artikel Benchmark KD7 #' || seq
        ELSE 'Benchmark Article KD7 #' || seq
    END,

    CASE
        WHEN seq % 2 = 0 THEN
            'Teknologi digital berkembang di Indonesia. Artikel benchmark nomor '
            || seq ||
            ' membahas inovasi teknologi, layanan publik, transformasi ekonomi, dan perkembangan sistem informasi.'
        ELSE
            'Digital transformation continues to reshape public services and the global economy. Benchmark article number '
            || seq ||
            ' explores technology, innovation, information systems, and modern digital services.'
    END,

    NOW()
        - ((seq % 365)::int * INTERVAL '1 day')
        - ((seq % 86400)::int * INTERVAL '1 second')

FROM generate_series(1, 1000000) AS g(seq)

ON CONFLICT (id) DO NOTHING;
