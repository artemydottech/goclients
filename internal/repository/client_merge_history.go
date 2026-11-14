package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

func (r *ClientRepository) GetMergeHistory(ctx context.Context, id int, page models.Page) ([]models.ClientMergeEvent, error) {
	query, args := paginate("SELECT id,source_id,target_id,source_json,appointments_moved,tags_added,reason,merged_at FROM client_merges WHERE target_id=? ORDER BY id DESC", []any{id}, page)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []models.ClientMergeEvent{}
	for rows.Next() {
		var e models.ClientMergeEvent
		var source, at string
		if err := rows.Scan(&e.ID, &e.SourceID, &e.TargetID, &source, &e.AppointmentsMoved, &e.TagsAdded, &e.Reason, &at); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(source), &e.Source); err != nil {
			return nil, err
		}
		e.MergedAt, err = time.Parse(time.RFC3339Nano, at)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}
