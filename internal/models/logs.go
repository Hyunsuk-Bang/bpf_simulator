package models

import (
	"database/sql"
	"time"
)

type BpfSimLog struct {
	Id         uint64
	ExecutedBy uint64
	CreatedAt  time.Time
	PcapExp    string
	Optimized  bool
	NotExpand  bool
	// SymbolicBPF    string
	// PcapFileMeta   string //TODO: craete struct for this metadata
	NumberOfPacket uint
}

type BpfSimLogModel struct {
	DB *sql.DB
}

func (m *BpfSimLogModel) Insert(userId uint64, pcapExp string, opt bool, notExpand bool) (int, error) {
	query := `
		INSERT INTO bpfsimlogs (userId, pcapexp, optimize, notexpand)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, version
	`
}

func (m *BpfSimLogModel) Get(id uint64) (BpfSimLog, error) {
	return BpfSimLog{}, nil
}

func (m *BpfSimLogModel) Latest() ([]BpfSimLog, error) {
	return nil, nil
}
