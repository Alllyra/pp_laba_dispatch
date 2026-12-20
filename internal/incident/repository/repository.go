package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"sdn/internal/incident/model"
	"sdn/internal/infra"
)

type Repository struct{ db infra.Store }

func New(db infra.Store) Repository { return Repository{db: db} }

func (r Repository) Owners() ([]string, error) {
	rows, err := r.db.Query(context.Background(), `SELECT login FROM dispatchers ORDER BY login`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func (r Repository) Save(owner string, a model.Account) error {
	ctx := context.Background()
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO dispatchers(login, password_hash)
			VALUES($1, $2)
			ON CONFLICT(login) DO UPDATE SET
			password_hash=EXCLUDED.password_hash`, owner, a.Hash); err != nil {
			return err
		}
		var sid int64
		if err := tx.QueryRow(ctx, `INSERT INTO shifts(login, number, status, paused_at, next_at, exhausted)
			VALUES($1, $2, $3, $4, $5, $6)
			ON CONFLICT(login) DO UPDATE SET
			number=EXCLUDED.number, status=EXCLUDED.status, paused_at=EXCLUDED.paused_at, next_at=EXCLUDED.next_at, exhausted=EXCLUDED.exhausted RETURNING id`, owner, a.Shift.Number, a.Shift.Status, a.Shift.PausedAt, a.Shift.Next, a.Shift.Exhausted).Scan(&sid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM calls WHERE shift_id=$1`, sid); err != nil {
			return err
		}
		for _, c := range a.Shift.Calls {
			if _, err := tx.Exec(ctx, `INSERT INTO calls(id, shift_id, title, text, district, level, status, source, until_at, chance, xp, bravery, strength, mobility, charisma, intelligence, created_at)
				VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, clock_timestamp())`, c.ID, sid, c.Title, c.Text, c.District, c.Level, c.Status, c.Source, c.Until, c.Chance, c.XP, c.Need[0], c.Need[1], c.Need[2], c.Need[3], c.Need[4]); err != nil {
				return err
			}
			for _, id := range c.Team {
				if _, err := tx.Exec(ctx, `INSERT INTO call_heroes(call_id, hero_id)
					VALUES($1, $2)
					ON CONFLICT DO NOTHING`, c.ID, id); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM pending_events WHERE owner=$1`, owner); err != nil {
			return err
		}
		for _, e := range a.Pending {
			if e.Team == nil {
				e.Team = []int32{}
			}
			if _, err := tx.Exec(ctx, `INSERT INTO pending_events(event_id, owner, title, status, xp, shift, team)
				VALUES($1, $2, $3, $4, $5, $6, $7)`, e.ID, owner, e.Title, e.Status, e.XP, e.Shift, e.Team); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r Repository) Load(owner string) (model.Account, error) {
	ctx := context.Background()
	var a model.Account
	var sid int64
	if err := r.db.QueryRow(ctx, `SELECT password_hash, id, number, status, paused_at, next_at, exhausted FROM dispatchers JOIN shifts USING(login) WHERE login=$1`, owner).Scan(&a.Hash, &sid, &a.Shift.Number, &a.Shift.Status, &a.Shift.PausedAt, &a.Shift.Next, &a.Shift.Exhausted); err != nil {
		return a, err
	}
	rows, err := r.db.Query(ctx, `SELECT id, title, text, district, level, status, source, until_at, chance, xp, bravery, strength, mobility, charisma, intelligence,
		array_agg(h.hero_id ORDER BY h.hero_id) FILTER (WHERE h.hero_id IS NOT NULL)
		FROM calls c LEFT JOIN call_heroes h ON h.call_id=c.id
		WHERE shift_id=$1 GROUP BY c.id ORDER BY created_at`, sid)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	for rows.Next() {
		var c model.Call
		if err := rows.Scan(&c.ID, &c.Title, &c.Text, &c.District, &c.Level, &c.Status, &c.Source, &c.Until, &c.Chance, &c.XP, &c.Need[0], &c.Need[1], &c.Need[2], &c.Need[3], &c.Need[4], &c.Team); err != nil {
			return a, err
		}
		a.Shift.Calls = append(a.Shift.Calls, &c)
	}
	if err := rows.Err(); err != nil {
		return a, err
	}
	pendingRows, err := r.db.Query(ctx, `SELECT event_id, title, status, xp, shift, team FROM pending_events WHERE owner=$1 ORDER BY event_id`, owner)
	if err != nil {
		return a, err
	}
	defer pendingRows.Close()
	for pendingRows.Next() {
		var e infra.Event
		if err := pendingRows.Scan(&e.ID, &e.Title, &e.Status, &e.XP, &e.Shift, &e.Team); err != nil {
			return a, err
		}
		e.Owner = owner
		a.Pending = append(a.Pending, e)
	}
	return a, pendingRows.Err()
}
