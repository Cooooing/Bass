package model

type CheckRegistrationAvailabilityReq struct {
	Name  *string
	Email *string
	Phone *string
}

type CheckRegistrationAvailabilityResp struct {
	NameAvailable    *bool
	EmailCanRegister *bool
	PhoneCanRegister *bool
}

type PasswordResetIdentifierReq struct {
	Email string
	Phone string
}

type CompletePasswordResetReq struct {
	Email    string
	Phone    string
	Code     string
	Password string
	TotpCode string
}
