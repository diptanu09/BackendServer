package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tripura-gpf-backend/internal/models"
)

type SubscriberRepository struct {
	db *pgxpool.Pool
}

func NewSubscriberRepository(db *pgxpool.Pool) *SubscriberRepository {
	return &SubscriberRepository{db: db}
}

func (r *SubscriberRepository) GetByAccount(ctx context.Context, seriesID string, accountNo string) (*models.Subscriber, error) {
	var sub models.Subscriber

	query := `SELECT series_id, account_no, subscriber_name, designation, mobile_no 
	          FROM agartala.subscriber_details 
	          WHERE series_id = $1 AND account_no = $2`

	err := r.db.QueryRow(ctx, query, seriesID, accountNo).Scan(
		&sub.SeriesID,
		&sub.AccountNo,
		&sub.SubscriberName,
		&sub.Designation,
		&sub.MobileNo,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &sub, nil
}

// VerifySubscriberCredentials looks up the subscriber login records and matches personal info in a single transaction
func (r *SubscriberRepository) VerifySubscriberCredentials(ctx context.Context, seriesID, accountNo string) (string, *models.Subscriber, error) {
	var storedPin string
	var sub models.Subscriber

	query := `
		SELECT l.pin, d.subscriber_name, d.designation, d.mobile_no
		FROM agartala.subscriber_login_details l
		INNER JOIN agartala.subscriber_details d 
			ON l.series_id = d.series_id AND l.account_no = d.account_no
		WHERE l.series_id = $1 AND l.account_no = $2
	`

	err := r.db.QueryRow(ctx, query, seriesID, accountNo).Scan(
		&storedPin,
		&sub.SubscriberName,
		&sub.Designation,
		&sub.MobileNo,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil, nil
		}
		return "", nil, err
	}

	sub.SeriesID = seriesID
	sub.AccountNo = accountNo

	return storedPin, &sub, nil
}
