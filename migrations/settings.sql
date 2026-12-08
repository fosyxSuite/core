CREATE TABLE IF NOT EXISTS platform_settings (
    id INTEGER PRIMARY KEY,
    local_storage BOOLEAN NOT NULL DEFAULT TRUE,
    local_logging BOOLEAN NOT NULL DEFAULT TRUE,
    edition VARCHAR(20) NOT NULL DEFAULT 'community'
);
