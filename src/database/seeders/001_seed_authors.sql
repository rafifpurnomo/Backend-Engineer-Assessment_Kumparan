
INSERT INTO authors (id, name)
VALUES
(
    '550e8400-e29b-41d4-a716-446655440001',
    'Budi Santoso'
),
(
    '550e8400-e29b-41d4-a716-446655440002',
    'Budi Santoso'
),
(
    '550e8400-e29b-41d4-a716-446655440003',
    'Siti Aminah'
)
ON CONFLICT (id) DO NOTHING;
