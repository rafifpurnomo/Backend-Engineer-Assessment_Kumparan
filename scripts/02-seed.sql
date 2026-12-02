INSERT INTO authors (id, name) VALUES
    ('550e8400-e29b-41d4-a716-446655440001', 'Budi Santoso'),
    ('550e8400-e29b-41d4-a716-446655440002', 'Budi Santoso'),
    ('550e8400-e29b-41d4-a716-446655440003', 'Siti Aminah');

INSERT INTO articles_kd7 (id, author_id, title, body, created_at) VALUES
    ('650e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 'Mengenal Teknologi Backend', 'Backend merupakan bagian aplikasi yang menangani business logic, database, dan komunikasi API.', NOW() - INTERVAL '5 days'),
    ('650e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440001', 'Belajar PostgreSQL', 'PostgreSQL adalah relational database yang mendukung transaksi, indexing, dan query kompleks.', NOW() - INTERVAL '4 days'),
    ('650e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440002', 'Introduction to REST API', 'REST API allows applications to communicate through HTTP methods such as GET and POST.', NOW() - INTERVAL '3 days'),
    ('650e8400-e29b-41d4-a716-446655440004', '550e8400-e29b-41d4-a716-446655440003', 'Belajar Golang', 'Golang merupakan bahasa pemrograman yang cocok untuk membangun backend service.', NOW() - INTERVAL '2 days'),
    ('650e8400-e29b-41d4-a716-446655440005', '550e8400-e29b-41d4-a716-446655440003', 'Building Scalable Services', 'A scalable backend service needs efficient database queries, caching, and monitoring.', NOW() - INTERVAL '1 day');
