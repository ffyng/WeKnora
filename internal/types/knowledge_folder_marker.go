package types

import "time"

// KnowledgeFolderMarker records a folder that was created explicitly and may
// not hold any documents yet. Folders are otherwise derived from
// knowledges.folder_path, so without a marker an empty folder would vanish from
// the sidebar tree.
type KnowledgeFolderMarker struct {
	ID              string    `json:"id"                gorm:"type:varchar(36);primaryKey"`
	TenantID        uint64    `json:"tenant_id"         gorm:"not null"`
	KnowledgeBaseID string    `json:"knowledge_base_id" gorm:"type:varchar(36);not null"`
	FolderPath      string    `json:"folder_path"       gorm:"type:varchar(1024);not null"`
	CreatedAt       time.Time `json:"created_at"`
}

// TableName pins the storage name used by the migrations.
func (KnowledgeFolderMarker) TableName() string { return "knowledge_folder_markers" }
