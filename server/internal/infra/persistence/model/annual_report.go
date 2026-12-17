package model

import "time"

type AnnualReport struct {
	Year           int       `gorm:"column:year;primaryKey"`
	Preferences    []byte    `gorm:"column:preferences;type:jsonb;not null;default:'{}'"`
	AIReport       []byte    `gorm:"column:ai_report;type:jsonb;not null;default:'{}'"`
	ModelID        string    `gorm:"column:model_id;size:200;not null;default:''"`
	ProviderName   string    `gorm:"column:provider_name;size:100;not null;default:''"`
	DataSnapshotAt time.Time `gorm:"column:data_snapshot_at;not null"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt      time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (AnnualReport) TableName() string { return "annual_report" }
