-- Guided tours each user has finished or skipped, e.g. 'welcome', 'page:ops/plan'.
ALTER TABLE users ADD COLUMN tours_seen TEXT[] NOT NULL DEFAULT '{}';
