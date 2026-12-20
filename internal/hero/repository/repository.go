package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"sdn/api"
	"sdn/internal/hero/model"
	"sdn/internal/infra"
)

type Repository struct{ db infra.Store }

func New(db infra.Store) Repository { return Repository{db: db} }

func (r Repository) Load(owner string) (model.Team, error) {
	rows, err := r.db.Query(context.Background(), `SELECT id, name, bravery, strength, mobility, charisma, intelligence, bonus, power, mission, ready_at, xp, points, version
		FROM heroes WHERE owner=$1 ORDER BY id`, owner)
	if err != nil {
		return model.Team{}, err
	}
	defer rows.Close()
	var t model.Team
	for rows.Next() {
		h := &api.Hero{Stats: make([]int32, 5)}
		var version int
		if err := rows.Scan(&h.Id, &h.Name, &h.Stats[0], &h.Stats[1], &h.Stats[2], &h.Stats[3], &h.Stats[4], &h.Bonus, &h.Power, &h.Mission, &h.Ready, &h.Xp, &h.Points, &version); err != nil {
			return model.Team{}, err
		}
		t.Heroes = append(t.Heroes, h)
		if version > t.Version {
			t.Version = version
		}
	}
	return t, rows.Err()
}

func (r Repository) Save(owner string, t model.Team) error {
	ctx := context.Background()
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM heroes WHERE owner=$1`, owner); err != nil {
			return err
		}
		for _, h := range t.Heroes {
			if _, err := tx.Exec(ctx, `INSERT INTO heroes(owner, id, name, bravery, strength, mobility, charisma, intelligence, bonus, power, mission, ready_at, xp, points, version)
				VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`, owner, h.Id, h.Name, h.Stats[0], h.Stats[1], h.Stats[2], h.Stats[3], h.Stats[4], h.Bonus, h.Power, h.Mission, h.Ready, h.Xp, h.Points, t.Version); err != nil {
				return err
			}
		}
		return nil
	})
}
