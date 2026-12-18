package repository

import (
	"context"
	"sdn/internal/infra"
	model "sdn/internal/statistics/model"
)

type ReportRepository struct{ db *infra.Store }

func NewReportRepository(db *infra.Store) ReportRepository { return ReportRepository{db: db} }

func (r ReportRepository) Load(owner string) (model.Report, error) {
	rows, err := r.db.Query(context.Background(), `SELECT event_id,title,status,xp,shift FROM mission_events WHERE owner=$1 ORDER BY created_at`, owner)
	if err != nil {
		return model.Report{}, err
	}
	defer rows.Close()
	var out model.Report
	for rows.Next() {
		var e infra.Event
		if err := rows.Scan(&e.ID, &e.Title, &e.Status, &e.XP, &e.Shift); err != nil {
			return out, err
		}
		e.Owner = owner
		out.History = append(out.History, e)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	for i := range out.History {
		teamRows, err := r.db.Query(context.Background(), `SELECT hero_id FROM event_heroes WHERE owner=$1 AND event_id=$2 ORDER BY hero_id`, owner, out.History[i].ID)
		if err != nil {
			return out, err
		}
		for teamRows.Next() {
			var id int32
			if err := teamRows.Scan(&id); err != nil {
				teamRows.Close()
				return out, err
			}
			out.History[i].Team = append(out.History[i].Team, id)
		}
		teamRows.Close()
	}
	rows2, err := r.db.Query(context.Background(), `SELECT hero_id,total,success FROM hero_ratings WHERE owner=$1`, owner)
	if err != nil {
		return out, err
	}
	defer rows2.Close()
	out.Ranking = map[int32]model.Score{}
	for rows2.Next() {
		var id int32
		var score model.Score
		if err := rows2.Scan(&id, &score.Total, &score.Success); err != nil {
			return out, err
		}
		out.Ranking[id] = score
	}
	return out, rows2.Err()
}

func (r ReportRepository) Save(owner string, report model.Report) error {
	ctx := context.Background()
	for _, e := range report.History {
		if _, err := r.db.Exec(ctx, `INSERT INTO mission_events(owner,event_id,title,status,xp,shift) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(owner,event_id) DO NOTHING`, owner, e.ID, e.Title, e.Status, e.XP, e.Shift); err != nil {
			return err
		}
		for _, id := range e.Team {
			if _, err := r.db.Exec(ctx, `INSERT INTO event_heroes(owner,event_id,hero_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, owner, e.ID, id); err != nil {
				return err
			}
		}
	}
	for id, s := range report.Ranking {
		if _, err := r.db.Exec(ctx, `INSERT INTO hero_ratings(owner,hero_id,total,success) VALUES($1,$2,$3,$4) ON CONFLICT(owner,hero_id) DO UPDATE SET total=EXCLUDED.total,success=EXCLUDED.success`, owner, id, s.Total, s.Success); err != nil {
			return err
		}
	}
	return nil
}
