-- +goose Up
INSERT INTO genres (name)
VALUES
  ('Платформер'),
  ('Головоломка'),
  ('Приключение'),
  ('RPG'),
  ('Стратегия'),
  ('Симулятор'),
  ('Хоррор')
ON CONFLICT (name) DO NOTHING;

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

INSERT INTO positions (name)
VALUES
  ('Программист'),
  ('Художник'),
  ('Композитор'),
  ('Геймдизайнер')
ON CONFLICT (name) DO NOTHING;
