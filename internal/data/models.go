package data

import "time"

type BpfSimLog struct {
	ExecutedBy     uint64
	CreatedAt      time.Time
	PcapExpression string
	Optimized      bool
	NotExpand      bool
	SymbolicBPF    string
	PcapFileMeta   string //TODO: craete struct for this metadata
	NumberOfPacket uint
}

type PcapDashboard struct {
	PcapExpId      uint64
	CreatedBy      uint64
	CreatedAt      time.Time
	PcapExpression string
	Description    string
	Upvote         uint64
	DownVote       uint64
}
