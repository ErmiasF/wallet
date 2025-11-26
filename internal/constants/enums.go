package constants

type KYCStatus string

const (
	KYCStatusNew      KYCStatus = "NEW"
	KYCStatusPending  KYCStatus = "PENDING"
	KYCStatusOnReview KYCStatus = "ON-REVIEW"
	KYCStatusVerified KYCStatus = "VERIFIED"
	KYCStatusRejected KYCStatus = "REJECTED"
)

type UserLevel string

const (
	Level_1 UserLevel = "LEVEL_1"
	Level_2 UserLevel = "LEVEL_2"
	Level_3 UserLevel = "LEVEL_3"
)

type UserType string

const (
	UserTypePersonal UserType = "PERSONAL"
	UserTypeBusiness UserType = "BUSINESS"
)

type LanguagePreference string

const (
	LanguagePreferenceEnglish LanguagePreference = "en"
	LanguagePreferenceSpanish LanguagePreference = "am"
)

type Currency string

const (
	CurrencyETB Currency = "ETB"
	CurrencyUSD Currency = "USD"
	CurrencyEUR Currency = "EUR"
	CurrencyGBP Currency = "GBP"
)

type AccountStatus string

const (
	AccountStatusActive    AccountStatus = "ACTIVE"
	AccountStatusInactive  AccountStatus = "INACTIVE"
	AccountStatusLocked    AccountStatus = "LOCKED"
	AccountStatusSuspended AccountStatus = "SUSPENDED"
	AccountStatusPending   AccountStatus = "CLOSED"
)

type AccountType string

const (
	AccountTypeWallet AccountType = "WALLET"
	AccountTypeBank   AccountType = "BANK"
)
