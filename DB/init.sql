CREATE EXTENSION IF NOT EXISTS vector;
ALTER EXTENSION vector UPDATE;

CREATE TABLE news (
    id serial PRIMARY KEY,
    title text NOT NULL,
    source text,
    link text NOT NULL,
    published_at timestamp,
    description text,
    picture_link text,
    embedding vector(768),
);
