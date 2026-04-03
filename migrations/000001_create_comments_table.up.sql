CREATE TABLE comments (
    id            SERIAL PRIMARY KEY,
    path          TEXT NOT NULL,
    body          TEXT NOT NULL,
    depth         INT NOT NULL,
    search_vector TSVECTOR GENERATED ALWAYS AS (
                      to_tsvector('russian', body)
                  ) STORED,
    created_at    TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_comments_path   ON comments USING btree (path);
CREATE INDEX idx_comments_search ON comments USING gin (search_vector);
