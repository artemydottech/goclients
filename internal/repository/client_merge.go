package repository

import (
	"context"
	"database/sql"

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
