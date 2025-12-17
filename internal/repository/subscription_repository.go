package repository

import (
	"database/sql"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/anassstya/subscriptions-service/internal/model"
	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(sub *model.Subscription) error
	GetByID(id uuid.UUID) (*model.Subscription, error)
	Update(sub *model.Subscription) error
	Delete(id uuid.UUID) error
	List(userID *uuid.UUID, serviceName *string) ([]model.Subscription, error)
	Total(userID *uuid.UUID, serviceName *string, start, end time.Time) (int, error)
}

type postgresSubscriptionRepo struct {
	db *sql.DB
}

func NewPostgresSubscriptionRepo(db *sql.DB) SubscriptionRepository {
	return &postgresSubscriptionRepo{db: db}
}

func (r *postgresSubscriptionRepo) Create(sub *model.Subscription) error {
	now := time.Now()
	sub.CreatedAt = now
	sub.UpdatedAt = now

	log.Printf("Create subscription: %+v", sub)

	query := `INSERT INTO subscriptions
	(id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`

	_, err := r.db.Exec(query,
		sub.ID, sub.ServiceName, sub.Price, sub.UserID,
		sub.StartDate, sub.EndDate, sub.CreatedAt, sub.UpdatedAt,
	)
	if err != nil {
		log.Printf("Create subscription failed: %v", err)
		return err
	}

	log.Printf("Subscription created with ID: %s", sub.ID)
	return nil
}

func (r *postgresSubscriptionRepo) GetByID(id uuid.UUID) (*model.Subscription, error) {
	log.Printf("Get subscription by ID: %s", id)

	sub := &model.Subscription{}
	var end sql.NullTime

	query := `
SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
FROM subscriptions
WHERE id = $1
`
	row := r.db.QueryRow(query, id)
	err := row.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &end, &sub.CreatedAt, &sub.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Printf("Subscription not found: %s", id)
			return nil, sql.ErrNoRows
		}
		log.Printf("GetByID scan error: %v", err)
		return nil, err
	}

	if end.Valid {
		sub.EndDate = &end.Time
	}

	log.Printf("Subscription retrieved: %+v", sub)
	return sub, nil
}

func (r *postgresSubscriptionRepo) Update(sub *model.Subscription) error {
	log.Printf("Update subscription: %+v", sub)

	query := `
UPDATE subscriptions
SET service_name=$1, price=$2, user_id=$3, start_date=$4, end_date=$5, updated_at=$6
WHERE id=$7
`
	res, err := r.db.Exec(query,
		sub.ServiceName, sub.Price, sub.UserID,
		sub.StartDate, sub.EndDate, sub.UpdatedAt, sub.ID,
	)
	if err != nil {
		log.Printf("Update failed: %v", err)
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		log.Printf("Update RowsAffected error: %v", err)
		return err
	}
	if n == 0 {
		log.Printf("Update: subscription not found: %s", sub.ID)
		return sql.ErrNoRows
	}

	log.Printf("Subscription updated: %s", sub.ID)
	return nil
}

func (r *postgresSubscriptionRepo) Delete(id uuid.UUID) error {
	log.Printf("Delete subscription by ID: %s", id)
	query := `DELETE FROM subscriptions WHERE id = $1`
	res, err := r.db.Exec(query, id)
	if err != nil {
		log.Printf("Delete failed: %v", err)
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		log.Printf("Delete RowsAffected error: %v", err)
		return err
	}
	if n == 0 {
		log.Printf("Delete: subscription not found: %s", id)
		return sql.ErrNoRows
	}

	log.Printf("Subscription deleted: %s", id)
	return nil
}

func (r *postgresSubscriptionRepo) List(userID *uuid.UUID, serviceName *string) ([]model.Subscription, error) {
	log.Printf("List subscriptions: userID=%v, serviceName=%v", userID, serviceName)

	args := []interface{}{}
	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at FROM subscriptions WHERE 1=1`
	i := 1

	if userID != nil {
		query += ` AND user_id=$` + strconv.Itoa(i)
		args = append(args, *userID)
		i++
	}
	if serviceName != nil {
		query += ` AND service_name=$` + strconv.Itoa(i)
		args = append(args, *serviceName)
		i++
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		log.Printf("List query failed: %v", err)
		return nil, err
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var sub model.Subscription
		var end sql.NullTime
		if err := rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
			&sub.StartDate, &end, &sub.CreatedAt, &sub.UpdatedAt); err != nil {
			log.Printf("List scan error: %v", err)
			return nil, err
		}
		if end.Valid {
			sub.EndDate = &end.Time
		}
		subs = append(subs, sub)
	}

	log.Printf("List returned %d subscriptions", len(subs))
	return subs, nil
}

func (r *postgresSubscriptionRepo) Total(userID *uuid.UUID, serviceName *string, start, end time.Time) (int, error) {
	log.Printf("Total subscriptions: userID=%v, serviceName=%v, start=%s, end=%s", userID, serviceName, start, end)

	args := []interface{}{end, start}
	query := `
SELECT SUM(price)
FROM subscriptions
WHERE start_date <= $1
  AND (end_date IS NULL OR end_date >= $2)
`
	i := 3

	if userID != nil {
		query += ` AND user_id=$` + strconv.Itoa(i)
		args = append(args, *userID)
		i++
	}
	if serviceName != nil {
		query += ` AND service_name=$` + strconv.Itoa(i)
		args = append(args, *serviceName)
		i++
	}

	var total sql.NullInt64
	err := r.db.QueryRow(query, args...).Scan(&total)
	if err != nil {
		log.Printf("Total query failed: %v", err)
		return 0, err
	}
	if !total.Valid {
		log.Printf("Total: no subscriptions found")
		return 0, nil
	}

	log.Printf("Total calculated: %d", total.Int64)
	return int(total.Int64), nil
}
