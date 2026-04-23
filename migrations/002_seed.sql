-- ============================================================
-- Seed data for development / demo purposes
-- Passwords:
--   admin@example.com → admin123
--   staff@example.com → staff123
-- ============================================================

INSERT INTO locations (id, name) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'Jakarta Office'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 'Surabaya Office'),
    ('cccccccc-cccc-cccc-cccc-cccccccccccc', 'Bandung Office')
ON CONFLICT DO NOTHING;

-- admin123  (bcrypt cost=10)
INSERT INTO users (id, name, email, password, role) VALUES
    (
        'dddddddd-dddd-dddd-dddd-dddddddddddd',
        'Admin User',
        'admin@example.com',
        '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy',
        'admin'
    )
ON CONFLICT DO NOTHING;

-- staff123  (bcrypt cost=10)
INSERT INTO users (id, name, email, password, role) VALUES
    (
        'eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee',
        'Staff User',
        'staff@example.com',
        '$2a$10$p9h8oMK17mZMkPYUqWM.2eepHBi8rC7GFwNSHBXAD5w3pXniPB3R2',
        'staff'
    )
ON CONFLICT DO NOTHING;

-- Admin has access to all locations
INSERT INTO user_locations (user_id, location_id) VALUES
    ('dddddddd-dddd-dddd-dddd-dddddddddddd', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa'),
    ('dddddddd-dddd-dddd-dddd-dddddddddddd', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb'),
    ('dddddddd-dddd-dddd-dddd-dddddddddddd', 'cccccccc-cccc-cccc-cccc-cccccccccccc')
ON CONFLICT DO NOTHING;

-- Staff only has Jakarta access
INSERT INTO user_locations (user_id, location_id) VALUES
    ('eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa')
ON CONFLICT DO NOTHING;

-- Sample devices
INSERT INTO devices (id, name, location_id, status) VALUES
    ('11111111-1111-1111-1111-111111111111', 'Temperature Sensor A', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'online'),
    ('22222222-2222-2222-2222-222222222222', 'Door Lock B',          'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'offline'),
    ('33333333-3333-3333-3333-333333333333', 'CCTV Camera 1',        'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 'online'),
    ('44444444-4444-4444-4444-444444444444', 'Smart Light C',        'cccccccc-cccc-cccc-cccc-cccccccccccc', 'online')
ON CONFLICT DO NOTHING;
