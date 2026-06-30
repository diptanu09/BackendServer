package models

type Subscriber struct {
	SeriesID       string `json:"series_id"`
	AccountNo      string `json:"account_no"`
	SubscriberName string `json:"subscriber_name"`
	Designation    string `json:"designation"`
	MobileNo       string `json:"mobile_no"`
}

// SubscriberLoginRequest represents the incoming JSON credentials from the Android app
type SubscriberLoginRequest struct {
	SeriesID  string `json:"series_id" binding:"required"`
	AccountNo string `json:"account_no" binding:"required"`
	Pin       string `json:"pin" binding:"required"`
}

// LoginResponse returns the secure authorization token back to the app upon successful validation
type LoginResponse struct {
	Token          string `json:"token"`
	SubscriberName string `json:"subscriber_name"`
	Designation    string `json:"designation"`
}
