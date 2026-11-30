INSERT INTO skills (name)
VALUES
    ('Go'),
    ('Unity'),
    ('Unreal Engine'),
    ('Blender'),
    ('Aseprite'),
    ('Пиксель-арт'),
    ('C++'),
    ('Java')
ON CONFLICT (name) DO NOTHING;

WITH new_genre AS (
    INSERT INTO genres (name)
    VALUES ('Платформер')
    RETURNING id
),
new_user AS (
    INSERT INTO users (name, username, email, password_hash, bio)
    VALUES (
        'Фрося',
        'frosya_cat',
        'superfrosya@example.com',
        'test-placeholder',
        'Рисую пиксель-арт и собираю команду для первой игры'
    )
    RETURNING id
)
INSERT INTO projects (owner_id, genre_id, name, description)
SELECT
    new_user.id,
    new_genre.id,
    'Turbo Kitty 3000',
    'Эпичный пиксельный платформер про котика с мощными сверхспособностями'
FROM new_user
CROSS JOIN new_genre
RETURNING id, name, owner_id, genre_id, status;
