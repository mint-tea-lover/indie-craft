-- +goose Up
CREATE TABLE vacancy_skills (
  vacancy_id BIGINT NOT NULL REFERENCES vacancies (id) ON DELETE CASCADE,
  skill_id BIGINT NOT NULL REFERENCES skills (id) ON DELETE CASCADE,

  PRIMARY KEY (vacancy_id, skill_id)
);

CREATE INDEX vacancy_skills_skill_id_idx ON vacancy_skills (skill_id);

-- +goose Down
DROP TABLE vacancy_skills;
