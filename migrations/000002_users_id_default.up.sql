CREATE EXTENSION IF NOT EXISTS pgcrypto;

ALTER TABLE todoapp.users
    ALTER COLUMN id SET DEFAULT gen_random_uuid();
