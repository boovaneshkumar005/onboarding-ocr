package models

type Employee struct {
	ID             string
	Name           string
	DOB            string
	Aadhaar        string
	PAN            string
	BankAccount    string
	IFSC           string
	OCRText        map[string]string
	VerifiedFields map[string]bool
	RiskScore      int
	Alerts         []string
}
