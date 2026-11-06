CREATE TABLE IF NOT EXISTS category_parents(category_id TEXT PRIMARY KEY REFERENCES categories(id) ON DELETE CASCADE,parent_id TEXT NOT NULL REFERENCES categories(id) ON DELETE CASCADE,CHECK(category_id<>parent_id));
CREATE INDEX IF NOT EXISTS category_parent_lookup ON category_parents(parent_id);
UPDATE schema_version SET version=3 WHERE version<3;
