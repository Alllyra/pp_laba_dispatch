package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"sdn/internal/infra"
	"sdn/internal/statistics/model"
)

type Repository struct{ db infra.Store }

func New(db infra.Store) Repository { return Repository{db: db} }

func (r Repository) Load(owner string) (model.Report, error) {
	rows, err := r.db.Query(context.Background(), `SELECT m.event_id, title, status, xp, shift,
		array_agg(hero_id ORDER BY hero_id) FILTER (WHERE hero_id IS NOT NULL)
		FROM mission_events m LEFT JOIN event_heroes USING(owner, event_id)
		WHERE owner=$1 GROUP BY m.owner, m.event_id ORDER BY created_at`, owner)
	if err != nil {
		return model.Report{}, err
	}
	defer rows.Close()
	var out model.Report
	for rows.Next() {
		var e infra.Event
		if err := rows.Scan(&e.ID, &e.Title, &e.Status, &e.XP, &e.Shift, &e.Team); err != nil {
			return out, err
		}
		e.Owner = owner
		out.History = append(out.History, e)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	ratings, err := r.db.Query(context.Background(), `SELECT hero_id, total, success FROM hero_ratings WHERE owner=$1`, owner)
	if err != nil {
		return out, err
	}
	defer ratings.Close()
	out.Ranking = map[int32]model.Score{}
	for ratings.Next() {
		var id int32
		var score model.Score
		if err := ratings.Scan(&id, &score.Total, &score.Success); err != nil {
			return out, err
		}
		out.Ranking[id] = score
	}
	return out, ratings.Err()
}

func (r Repository) Save(owner string, report model.Report) error {
	ctx := context.Background()
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		for _, e := range report.History {
			if _, err := tx.Exec(ctx, `INSERT INTO mission_events(owner, event_id, title, status, xp, shift)
				VALUES($1, $2, $3, $4, $5, $6)
				ON CONFLICT(owner, event_id) DO NOTHING`, owner, e.ID, e.Title, e.Status, e.XP, e.Shift); err != nil {
				return err
			}
			for _, id := range e.Team {
				if _, err := tx.Exec(ctx, `INSERT INTO event_heroes(owner, event_id, hero_id)
					VALUES($1, $2, $3)
					ON CONFLICT DO NOTHING`, owner, e.ID, id); err != nil {
					return err
				}
			}
		}
		for id, s := range report.Ranking {
			if _, err := tx.Exec(ctx, `INSERT INTO hero_ratings(owner, hero_id, total, success)
				VALUES($1, $2, $3, $4)
				ON CONFLICT(owner, hero_id) DO UPDATE SET
				total=EXCLUDED.total, success=EXCLUDED.success`, owner, id, s.Total, s.Success); err != nil {
				return err
			}
		}
		return nil
	})
}
