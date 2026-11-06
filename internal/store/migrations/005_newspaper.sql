CREATE TABLE IF NOT EXISTS newspaper_editions (
 id TEXT PRIMARY KEY,
 created TEXT NOT NULL,
 kept INTEGER NOT NULL DEFAULT 0,
 data TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS newspaper_recent ON newspaper_editions(kept,created DESC);
CREATE TABLE IF NOT EXISTS newspaper_images (key TEXT PRIMARY KEY, data TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS newspaper_edition_images (
 edition_id TEXT NOT NULL REFERENCES newspaper_editions(id) ON DELETE CASCADE,
 image_key TEXT NOT NULL REFERENCES newspaper_images(key),
 PRIMARY KEY(edition_id,image_key)
);
