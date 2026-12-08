CREATE INDEX IF NOT EXISTS ix_health_samples_cluster_bucket ON health_samples (cluster_id, bucket);
CREATE UNIQUE INDEX IF NOT EXISTS ix_health_node_marks_node ON health_node_marks (node_id);
