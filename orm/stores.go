// Package ormbench compares goichi-orm with database/sql, sqlx, GORM and
// native pgx on the same table and the same operations, on Postgres, MySQL and
// MariaDB.
package ormbench

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jmoiron/sqlx"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	selectByID = "SELECT id, name, hosp, email, created_at FROM patients WHERE id = "
	selectPage = "SELECT id, name, hosp, email, created_at FROM patients WHERE hosp = ? ORDER BY id LIMIT ?"
	selectIn   = "SELECT id, name, hosp, email, created_at FROM patients WHERE id IN "
	insertHead = "INSERT INTO patients (name, hosp, email, created_at) VALUES "
	insertRow  = insertHead + "(?, ?, ?, ?)"
	updateByID = "UPDATE patients SET name = ?, email = ? WHERE id = ?"
	returning  = " RETURNING id"
)

var (
	postgresSQL = statements{
		byID:   selectByID + "$1",
		page:   "SELECT id, name, hosp, email, created_at FROM patients WHERE hosp = $1 ORDER BY id LIMIT $2",
		insert: insertHead + "($1, $2, $3, $4)" + returning,
		update: "UPDATE patients SET name = $1, email = $2 WHERE id = $3",
	}
	mysqlSQL = statements{mysql: true, byID: selectByID + "?", page: selectPage, insert: insertRow, update: updateByID}
)

// Patient is the row every library reads and writes.
type Patient struct {
	ID        int64          `db:"id" gorm:"primaryKey"`
	Name      string         `db:"name"`
	Hosp      string         `db:"hosp"`
	Email     sql.NullString `db:"email"`
	CreatedAt time.Time      `db:"created_at"`
}

// TableName names the table for goichi-orm and GORM.
func (Patient) TableName() string { return "patients" }

// Store is one library doing the measured operations its usual way.
type Store interface {
	ByID(ctx context.Context, id int64) (Patient, error)
	Page(ctx context.Context, hosp string, limit int) ([]Patient, error)
	ByIDs(ctx context.Context, ids []int64) ([]Patient, error)
	Insert(ctx context.Context, p *Patient) error
	InsertAll(ctx context.Context, rows []Patient) error
	Update(ctx context.Context, p *Patient) error
}

type named struct {
	name  string
	store Store
}

type statements struct {
	mysql                      bool
	byID, page, insert, update string
}

type sqlStore struct {
	db *sql.DB
	q  statements
}

type sqlxStore struct {
	db *sqlx.DB
	q  statements
}

type gormStore struct{ db *gorm.DB }

type goichiStore struct{ db *orm.DB }

type pgxStore struct{ db *pgxpool.Pool }

func sqlStores(db *sql.DB, d orm.Dialect) ([]named, error) {
	q, driver := postgresSQL, "pgx"
	dialector := postgres.New(postgres.Config{Conn: db})
	if d != orm.Postgres {
		q, driver = mysqlSQL, "mysql"
		dialector = mysql.New(mysql.Config{Conn: db})
	}
	g, err := gorm.Open(dialector, &gorm.Config{
		Logger:                 logger.Discard,
		SkipDefaultTransaction: true,
		DisableAutomaticPing:   true,
	})
	if err != nil {
		return nil, err
	}
	return []named{
		{"database-sql", sqlStore{db, q}},
		{"goichi-orm", goichiStore{orm.New(db, d)}},
		{"sqlx", sqlxStore{sqlx.NewDb(db, driver), q}},
		{"gorm", gormStore{g}},
	}, nil
}

func (q statements) mark(b *strings.Builder, n int) {
	if q.mysql {
		b.WriteByte('?')
		return
	}
	b.WriteByte('$')
	b.WriteString(strconv.Itoa(n))
}

func (q statements) list(b *strings.Builder, first, n int) {
	b.WriteByte('(')
	for i := range n {
		if i > 0 {
			b.WriteByte(',')
		}
		q.mark(b, first+i)
	}
	b.WriteByte(')')
}

func (q statements) in(ids []int64) (string, []any) {
	var b strings.Builder
	b.WriteString(selectIn)
	q.list(&b, 1, len(ids))
	b.WriteString(" ORDER BY id")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return b.String(), args
}

func (q statements) insertAll(rows []Patient) (string, []any) {
	var b strings.Builder
	b.WriteString(insertHead)
	args := make([]any, 0, len(rows)*4)
	for i := range rows {
		if i > 0 {
			b.WriteByte(',')
		}
		q.list(&b, i*4+1, 4)
		p := &rows[i]
		args = append(args, p.Name, p.Hosp, p.Email, p.CreatedAt)
	}
	return b.String(), args
}

func setID(p *Patient, res sql.Result, err error) error {
	if err == nil {
		p.ID, err = res.LastInsertId()
	}
	return err
}

func (s sqlStore) ByID(ctx context.Context, id int64) (p Patient, err error) {
	err = s.db.QueryRowContext(ctx, s.q.byID, id).Scan(&p.ID, &p.Name, &p.Hosp, &p.Email, &p.CreatedAt)
	return p, err
}

func (s sqlStore) list(ctx context.Context, query string, args ...any) ([]Patient, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Patient
	for rows.Next() {
		var p Patient
		if err := rows.Scan(&p.ID, &p.Name, &p.Hosp, &p.Email, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s sqlStore) Page(ctx context.Context, hosp string, limit int) ([]Patient, error) {
	return s.list(ctx, s.q.page, hosp, limit)
}

func (s sqlStore) ByIDs(ctx context.Context, ids []int64) ([]Patient, error) {
	query, args := s.q.in(ids)
	return s.list(ctx, query, args...)
}

func (s sqlStore) Insert(ctx context.Context, p *Patient) error {
	if s.q.mysql {
		res, err := s.db.ExecContext(ctx, s.q.insert, p.Name, p.Hosp, p.Email, p.CreatedAt)
		return setID(p, res, err)
	}
	return s.db.QueryRowContext(ctx, s.q.insert, p.Name, p.Hosp, p.Email, p.CreatedAt).Scan(&p.ID)
}

func (s sqlStore) InsertAll(ctx context.Context, rows []Patient) error {
	query, args := s.q.insertAll(rows)
	_, err := s.db.ExecContext(ctx, query, args...)
	return err
}

func (s sqlStore) Update(ctx context.Context, p *Patient) error {
	_, err := s.db.ExecContext(ctx, s.q.update, p.Name, p.Email, p.ID)
	return err
}

func (s goichiStore) ByID(ctx context.Context, id int64) (Patient, error) {
	return orm.Get[Patient](ctx, s.db, selectByID+"?", id)
}

func (s goichiStore) Page(ctx context.Context, hosp string, limit int) ([]Patient, error) {
	return orm.Select[Patient](ctx, s.db, selectPage, hosp, limit)
}

func (s goichiStore) ByIDs(ctx context.Context, ids []int64) ([]Patient, error) {
	return orm.Select[Patient](ctx, s.db, selectIn+"(?) ORDER BY id", ids)
}

func (s goichiStore) Insert(ctx context.Context, p *Patient) error { return orm.Insert(ctx, s.db, p) }

func (s goichiStore) InsertAll(ctx context.Context, rows []Patient) error {
	return orm.InsertAll(ctx, s.db, rows)
}

func (s goichiStore) Update(ctx context.Context, p *Patient) error {
	_, err := orm.Update(ctx, s.db, p, "name", "email")
	return err
}

func (s sqlxStore) ByID(ctx context.Context, id int64) (p Patient, err error) {
	err = s.db.GetContext(ctx, &p, s.q.byID, id)
	return p, err
}

func (s sqlxStore) Page(ctx context.Context, hosp string, limit int) (out []Patient, err error) {
	err = s.db.SelectContext(ctx, &out, s.q.page, hosp, limit)
	return out, err
}

func (s sqlxStore) ByIDs(ctx context.Context, ids []int64) (out []Patient, err error) {
	query, args, err := sqlx.In(selectIn+"(?) ORDER BY id", ids)
	if err != nil {
		return nil, err
	}
	err = s.db.SelectContext(ctx, &out, s.db.Rebind(query), args...)
	return out, err
}

func (s sqlxStore) Insert(ctx context.Context, p *Patient) error {
	if s.q.mysql {
		res, err := s.db.NamedExecContext(ctx, insertHead+"(:name, :hosp, :email, :created_at)", p)
		return setID(p, res, err)
	}
	rows, err := s.db.NamedQueryContext(ctx, insertHead+"(:name, :hosp, :email, :created_at)"+returning, p)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		return rows.Err()
	}
	return rows.Scan(&p.ID)
}

func (s sqlxStore) InsertAll(ctx context.Context, rows []Patient) error {
	_, err := s.db.NamedExecContext(ctx, insertHead+"(:name, :hosp, :email, :created_at)", rows)
	return err
}

func (s sqlxStore) Update(ctx context.Context, p *Patient) error {
	_, err := s.db.NamedExecContext(ctx, "UPDATE patients SET name = :name, email = :email WHERE id = :id", p)
	return err
}

func (s gormStore) ByID(ctx context.Context, id int64) (p Patient, err error) {
	err = s.db.WithContext(ctx).Take(&p, id).Error
	return p, err
}

func (s gormStore) Page(ctx context.Context, hosp string, limit int) (out []Patient, err error) {
	err = s.db.WithContext(ctx).Where("hosp = ?", hosp).Order("id").Limit(limit).Find(&out).Error
	return out, err
}

func (s gormStore) ByIDs(ctx context.Context, ids []int64) (out []Patient, err error) {
	err = s.db.WithContext(ctx).Where("id IN ?", ids).Order("id").Find(&out).Error
	return out, err
}

func (s gormStore) Insert(ctx context.Context, p *Patient) error {
	return s.db.WithContext(ctx).Create(p).Error
}

func (s gormStore) InsertAll(ctx context.Context, rows []Patient) error {
	return s.db.WithContext(ctx).Create(&rows).Error
}

func (s gormStore) Update(ctx context.Context, p *Patient) error {
	return s.db.WithContext(ctx).Model(p).Select("name", "email").Updates(p).Error
}

func (s pgxStore) ByID(ctx context.Context, id int64) (Patient, error) {
	rows, err := s.db.Query(ctx, postgresSQL.byID, id)
	if err != nil {
		return Patient{}, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Patient])
}

func (s pgxStore) list(ctx context.Context, query string, args ...any) ([]Patient, error) {
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Patient])
}

func (s pgxStore) Page(ctx context.Context, hosp string, limit int) ([]Patient, error) {
	return s.list(ctx, postgresSQL.page, hosp, limit)
}

func (s pgxStore) ByIDs(ctx context.Context, ids []int64) ([]Patient, error) {
	query, args := postgresSQL.in(ids)
	return s.list(ctx, query, args...)
}

func (s pgxStore) Insert(ctx context.Context, p *Patient) error {
	return s.db.QueryRow(ctx, postgresSQL.insert, p.Name, p.Hosp, p.Email, p.CreatedAt).Scan(&p.ID)
}

func (s pgxStore) InsertAll(ctx context.Context, rows []Patient) error {
	query, args := postgresSQL.insertAll(rows)
	_, err := s.db.Exec(ctx, query, args...)
	return err
}

func (s pgxStore) Update(ctx context.Context, p *Patient) error {
	_, err := s.db.Exec(ctx, postgresSQL.update, p.Name, p.Email, p.ID)
	return err
}
