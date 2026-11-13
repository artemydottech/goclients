package models

import (
	"strings"
	"time"
	"unicode/utf8"
)

type ClientMergeRequest struct {
	TargetID int    `json:"target_id"`
	Reason   string `json:"reason"`
}

func (r ClientMergeRequest) Validate(source int) error {
	if source <= 0 || r.TargetID <= 0 || source == r.TargetID {
		return Invalid("source and target must be different positive client ids")
	}
	if utf8.RuneCountInString(strings.TrimSpace(r.Reason)) > 500 {
		return Invalid("merge reason cannot exceed 500 characters")
	}
	return nil
}

type ClientMergePreview struct {
	Source       Client   `json:"source"`
	Target       Client   `json:"target"`
	Appointments int      `json:"appointments"`
	TagsToAdd    []string `json:"tags_to_add"`
}

type ClientMergeResult struct {
	ID                int64 `json:"id"`
	SourceID          int   `json:"source_id"`
	TargetID          int   `json:"target_id"`
	AppointmentsMoved int   `json:"appointments_moved"`
	TagsAdded         int   `json:"tags_added"`
	Replayed          bool  `json:"replayed"`
}

type ClientMergeEvent struct {
	ClientMergeResult
	Source   Client    `json:"source"`
	Reason   string    `json:"reason"`
	MergedAt time.Time `json:"merged_at"`
}
