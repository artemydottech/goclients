package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

func clientIn(ctx context.Context, q querier, id int) (models.Client, error) {
	var c models.Client
	err := q.QueryRowContext(ctx, "SELECT id,company_id,name,phone,email,comment FROM clients WHERE id=?", id).Scan(&c.ID, &c.CompanyID, &c.Name, &c.Phone, &c.Email, &c.Comment)
	return c, mapNoRows(err)
}

func previewMerge(ctx context.Context, tx *sql.Tx, source, target int) (models.ClientMergePreview, error) {
	p := models.ClientMergePreview{TagsToAdd: []string{}}
	var err error
	p.Source, err = clientIn(ctx, tx, source)
	if err != nil {
		return p, err
	}
	p.Target, err = clientIn(ctx, tx, target)
	if err != nil {
		return p, err
	}
	if p.Source.CompanyID != p.Target.CompanyID {
		return p, models.Invalid("clients must belong to the same company")
	}
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM appointments WHERE client_id=?", source).Scan(&p.Appointments); err != nil {
		return p, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT tag FROM client_tags s WHERE client_id=? AND NOT EXISTS(SELECT 1 FROM client_tags t WHERE t.client_id=? AND t.tag=s.tag) ORDER BY tag", source, target)
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			rows.Close()
			return p, err
		}
		p.TagsToAdd = append(p.TagsToAdd, tag)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	var existing int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM client_tags WHERE client_id=?", target).Scan(&existing); err != nil {
		return p, err
	}
	if existing+len(p.TagsToAdd) > 20 {
		return p, models.Invalid("merged client would exceed 20 tags")
	}
	return p, nil
}

func (r *ClientRepository) PreviewMerge(ctx context.Context, source, target int) (models.ClientMergePreview, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return models.ClientMergePreview{}, err
	}
	defer tx.Rollback()
	return previewMerge(ctx, tx, source, target)
}

func (r *ClientRepository) Merge(ctx context.Context, source int, request models.ClientMergeRequest) (models.ClientMergeResult, error) {
	if err := request.Validate(source); err != nil {
		return models.ClientMergeResult{}, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ClientMergeResult{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "UPDATE clients SET name=name WHERE id IN (?,?)", source, request.TargetID); err != nil {
		return models.ClientMergeResult{}, err
	}
	var replay models.ClientMergeResult
	replayErr := tx.QueryRowContext(ctx, "SELECT id,source_id,target_id,appointments_moved,tags_added FROM client_merges WHERE source_id=? AND target_id=?", source, request.TargetID).Scan(&replay.ID, &replay.SourceID, &replay.TargetID, &replay.AppointmentsMoved, &replay.TagsAdded)
	if replayErr == nil {
		replay.Replayed = true
		return replay, nil
	}
	if replayErr != sql.ErrNoRows {
		return models.ClientMergeResult{}, replayErr
	}
	p, err := previewMerge(ctx, tx, source, request.TargetID)
	if err != nil {
		return models.ClientMergeResult{}, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE appointments SET client_id=? WHERE client_id=?", request.TargetID, source); err != nil {
		return models.ClientMergeResult{}, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO client_tags(client_id,tag) SELECT ?,tag FROM client_tags WHERE client_id=?", request.TargetID, source); err != nil {
		return models.ClientMergeResult{}, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE client_merges SET target_id=? WHERE target_id=?", request.TargetID, source); err != nil {
		return models.ClientMergeResult{}, err
	}
	raw, err := json.Marshal(p.Source)
	if err != nil {
		return models.ClientMergeResult{}, err
	}
	result, err := tx.ExecContext(ctx, "INSERT INTO client_merges(company_id,source_id,target_id,source_json,appointments_moved,tags_added,reason,merged_at) VALUES(?,?,?,?,?,?,?,?)", p.Source.CompanyID, source, request.TargetID, string(raw), p.Appointments, len(p.TagsToAdd), request.Reason, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return models.ClientMergeResult{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return models.ClientMergeResult{}, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM clients WHERE id=?", source); err != nil {
		return models.ClientMergeResult{}, err
	}
	return models.ClientMergeResult{ID: id, SourceID: source, TargetID: request.TargetID, AppointmentsMoved: p.Appointments, TagsAdded: len(p.TagsToAdd)}, tx.Commit()
}
