package models

type Attendance struct {
	ID         string   `json:"id"`
	MemberID   string   `json:"member_id"`
	CheckIn    DateTime `json:"check_in"`
	SyncStatus string   `json:"sync_status"`
}

type AttendanceRecord struct {
	ID               string   `json:"id"`
	MemberID         string   `json:"member_id"`
	FullName         string   `json:"full_name"`
	CheckIn          DateTime `json:"check_in"`
	Status           string   `json:"status"`
	MembershipStatus string   `json:"membership_status"`
}
