-- +goose Up
CREATE TABLE user_skills (
  user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  skill_id BIGINT NOT NULL REFERENCES skills (id) ON DELETE CASCADE,

  PRIMARY KEY (user_id, skill_id)
);

CREATE INDEX user_skills_skill_id_idx ON user_skills (skill_id);

-- +goose Down
DROP TABLE user_skills;
