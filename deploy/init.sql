CREATE DATABASE incidents_db;
CREATE DATABASE heroes_db;
CREATE DATABASE statistics_db;

\connect incidents_db
CREATE TABLE IF NOT EXISTS dispatchers (login text PRIMARY KEY, password_hash bytea NOT NULL);
CREATE TABLE IF NOT EXISTS shifts (id bigserial PRIMARY KEY, login text UNIQUE NOT NULL REFERENCES dispatchers(login) ON DELETE CASCADE, number integer NOT NULL, status text NOT NULL, paused_at bigint NOT NULL DEFAULT 0, next_at bigint NOT NULL DEFAULT 0, exhausted boolean NOT NULL DEFAULT false);
CREATE TABLE IF NOT EXISTS calls (id text PRIMARY KEY, shift_id bigint NOT NULL REFERENCES shifts(id) ON DELETE CASCADE, title text NOT NULL, text text NOT NULL, district text NOT NULL, level integer NOT NULL, status text NOT NULL, source text NOT NULL, until_at bigint NOT NULL, chance integer NOT NULL, xp integer NOT NULL, bravery integer NOT NULL, strength integer NOT NULL, mobility integer NOT NULL, charisma integer NOT NULL, intelligence integer NOT NULL, created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS call_heroes (call_id text NOT NULL REFERENCES calls(id) ON DELETE CASCADE, hero_id integer NOT NULL, PRIMARY KEY(call_id, hero_id));
CREATE TABLE IF NOT EXISTS pending_events (event_id text PRIMARY KEY, owner text NOT NULL, title text NOT NULL, status text NOT NULL, xp integer NOT NULL, shift integer NOT NULL, team integer[] NOT NULL DEFAULT '{}');

\connect heroes_db
CREATE TABLE IF NOT EXISTS heroes (owner text NOT NULL, id integer NOT NULL, name text NOT NULL, bravery integer NOT NULL, strength integer NOT NULL, mobility integer NOT NULL, charisma integer NOT NULL, intelligence integer NOT NULL, bonus integer NOT NULL, power text NOT NULL, mission text NOT NULL DEFAULT '', ready_at bigint NOT NULL DEFAULT 0, xp integer NOT NULL DEFAULT 0, points integer NOT NULL DEFAULT 0, version integer NOT NULL DEFAULT 0, PRIMARY KEY(owner, id));

\connect statistics_db
CREATE TABLE IF NOT EXISTS mission_events (owner text NOT NULL, event_id text NOT NULL, title text NOT NULL, status text NOT NULL, xp integer NOT NULL, shift integer NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(owner, event_id));
CREATE TABLE IF NOT EXISTS event_heroes (owner text NOT NULL, event_id text NOT NULL, hero_id integer NOT NULL, PRIMARY KEY(owner, event_id, hero_id), FOREIGN KEY(owner, event_id) REFERENCES mission_events(owner, event_id) ON DELETE CASCADE);
CREATE TABLE IF NOT EXISTS hero_ratings (owner text NOT NULL, hero_id integer NOT NULL, total integer NOT NULL DEFAULT 0, success integer NOT NULL DEFAULT 0, PRIMARY KEY(owner, hero_id));
