CREATE TABLE IF NOT EXISTS translation_cache(hash TEXT PRIMARY KEY,data TEXT NOT NULL,created TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS translation_usage(month TEXT PRIMARY KEY,characters INTEGER NOT NULL CHECK(characters>=0));
UPDATE schema_version SET version=4 WHERE version<4;
