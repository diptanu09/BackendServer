package models

import "time"

// GPFStatement represents the annual account structure
type GPFStatement struct {
	FinancialYear   string  `json:"financial_year"`
	SeriesID        string  `json:"series_id"`
	AccountNo       string  `json:"account_no"`
	OpeningBalance  float64 `json:"opening_balance"`
	TotalDeposit    float64 `json:"total_deposit"`
	TotalWithdrawal float64 `json:"total_withdrawal"`
	Interest        float64 `json:"interest"`
	ClosingBalance  float64 `json:"closing_balance"`
}

// MonthlySubscription tracks individual ledger entries
type MonthlySubscription struct {
	SalaryMonth  string    `json:"salary_month"`
	VoucherNo    string    `json:"voucher_no"`
	VoucherDate  time.Time `json:"voucher_date"`
	Amount       float64   `json:"amount"`
	RecoveryType string    `json:"recovery_type"` // Regular subscription vs Loan recovery
}

// MissingCredit highlights unposted transactions requiring reconciliation
type MissingCredit struct {
	MonthYear    string  `json:"month_year"`
	ScheduleNo   string  `json:"schedule_no"`
	DDOCode      string  `json:"ddo_code"`
	EstimatedAmt float64 `json:"estimated_amount"`
	Remarks      string  `json:"remarks"`
}
