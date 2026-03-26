package record_db

import "time"

type ScanCheckpoint struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TaskName    string    `gorm:"column:task_name;type:varchar(64);not null;comment:任务名"`
	SourceTable string    `gorm:"column:source_table;type:varchar(64);not null;comment:被扫的表"`
	LastID      int64     `gorm:"column:last_id;not null;default:0;comment:已扫描到的最大ID"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (ScanCheckpoint) TableName() string {
	return "scan_checkpoint"
}
