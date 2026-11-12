package models

type PricingPlan struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Price        float64 `json:"price"`
	DurationDays int32   `json:"duration_days"`
	SyncStatus   string  `json:"sync_status"`
}

type UpdatePlanDto struct {
	ID    string  `json:"id"`
	Price float64 `json:"price"`
}
