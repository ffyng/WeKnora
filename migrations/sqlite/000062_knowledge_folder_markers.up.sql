-- Explicit folder markers so a folder created in an empty knowledge base (or
-- one whose documents have all moved away) still appears in the folder tree.
CREATE TABLE IF NOT EXISTS knowledge_folder_markers (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id INTEGER NOT NULL,
    knowledge_base_id VARCHAR(36) NOT NULL,
    folder_path VARCHAR(1024) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_knowledge_folder_markers UNIQUE (tenant_id, knowledge_base_id, folder_path)
);
CREATE INDEX IF NOT EXISTS idx_knowledge_folder_markers_kb
    ON knowledge_folder_markers (tenant_id, knowledge_base_id);
