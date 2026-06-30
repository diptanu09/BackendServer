package repository

import (
	"context"

	"tripura-gpf-backend/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type GPFRepository struct {
	db *pgxpool.Pool
}

func NewGPFRepository(db *pgxpool.Pool) *GPFRepository {
	return &GPFRepository{db: db}
}

// GetAnnualStatement pulls the consolidated dynamic totals for a target financial year
func (r *GPFRepository) GetAnnualStatement(ctx context.Context, seriesID, accountNo, finYear string) (*models.GPFStatement, error) {
	var stmt models.GPFStatement

	query := `SELECT financial_year, series_id, account_no, opening_balance, total_deposit, total_withdrawal, interest, closing_balance 
	          FROM agartala.gpf_yearly_statements 
	          WHERE series_id = $1 AND account_no = $2 AND financial_year = $3`

	err := r.db.QueryRow(ctx, query, seriesID, accountNo, finYear).Scan(
		&stmt.FinancialYear,
		&stmt.SeriesID,
		&stmt.AccountNo,
		&stmt.OpeningBalance,
		&stmt.TotalDeposit,
		&stmt.TotalWithdrawal,
		&stmt.Interest,
		&stmt.ClosingBalance,
	)
	if err != nil {
		return nil, err
	}
	return &stmt, nil
}

// GetMonthlySubscriptions extracts transactional arrays safely mapped through explicit variable casting
func (r *GPFRepository) GetMonthlySubscriptions(ctx context.Context, seriesID, accountNo string) ([]models.MonthlySubscription, error) {
	query := `SELECT salary_month, voucher_no, voucher_date, amount, recovery_type 
	          FROM agartala.ledger_entries 
	          WHERE series_id = $1 AND account_no = $2 
	          ORDER BY voucher_date DESC`

	rows, err := r.db.Query(ctx, query, seriesID, accountNo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subscriptions []models.MonthlySubscription
	for rows.Next() {
		var sub models.MonthlySubscription
		err := rows.Scan(&sub.SalaryMonth, &sub.VoucherNo, &sub.VoucherDate, &sub.Amount, &sub.RecoveryType)
		if err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, sub)
	}
	return subscriptions, nil
}

// GetMissingCredits aggregates unverified records to surface them directly to user feeds
func (r *GPFRepository) GetMissingCredits(ctx context.Context, seriesID, accountNo string) ([]models.MissingCredit, error) {
	query := `SELECT month_year, schedule_no, ddo_code, estimated_amount, remarks 
	          FROM agartala.missing_credits 
	          WHERE series_id = $1 AND account_no = $2`

	rows, err := r.db.Query(ctx, query, seriesID, accountNo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var credits []models.MissingCredit
	for rows.Next() {
		var mc models.MissingCredit
		err := rows.Scan(&mc.MonthYear, &mc.ScheduleNo, &mc.DDOCode, &mc.EstimatedAmt, &mc.Remarks)
		if err != nil {
			return nil, err
		}
		credits = append(credits, mc)
	}
	return credits, nil
}
