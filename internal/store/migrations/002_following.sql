CREATE TABLE IF NOT EXISTS follows(id TEXT PRIMARY KEY,data TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS article_follows(article_id TEXT REFERENCES articles(id) ON DELETE CASCADE,follow_id TEXT REFERENCES follows(id) ON DELETE CASCADE,PRIMARY KEY(article_id,follow_id));
CREATE TABLE IF NOT EXISTS article_discovery(article_id TEXT PRIMARY KEY REFERENCES articles(id) ON DELETE CASCADE);
CREATE TABLE IF NOT EXISTS feature_categories(role TEXT PRIMARY KEY,category_id TEXT UNIQUE REFERENCES categories(id) ON DELETE CASCADE);
CREATE INDEX IF NOT EXISTS follows_article_lookup ON article_follows(follow_id,article_id);
UPDATE schema_version SET version=2 WHERE version<2;

CREATE TABLE IF NOT EXISTS follow_assignments(source_id TEXT,category_id TEXT,PRIMARY KEY(source_id,category_id),FOREIGN KEY(source_id,category_id) REFERENCES assignments(source_id,category_id) ON DELETE CASCADE);
-- An explicit edit in Sources is an independent category restriction, unlike seeded defaults.
CREATE TABLE IF NOT EXISTS follow_custom_rules(source_id TEXT NOT NULL,category_id TEXT NOT NULL,PRIMARY KEY(source_id,category_id),FOREIGN KEY(source_id,category_id) REFERENCES assignments(source_id,category_id) ON DELETE CASCADE);
