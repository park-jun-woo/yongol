package postgres

// sensitiveWords are the words of a column name that suggest secret or
// personal data (legacy XDD-61). A word with "_" matches consecutive
// words of the name.
var sensitiveWords = []string{
	"password", "passwd", "passphrase", "secret", "token", "hash", "salt", "credential", "otp", "pin",
	"private_key", "cipher", "encrypted",
	"credit_card", "card_number", "cvv", "bank_account", "routing_number",
	"ssn", "passport", "license_number", "biometric",
}
