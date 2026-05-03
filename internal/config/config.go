package config

import (
	"os"
	"github.com/joho/godotenv"
)


type Config struct {
	SMSAPIKey   string
	SMSUsername string
	SMSEndpoint string
}


// ==================== Feature Flags ====================

// BulkSMS_enabled returns whether the Bulk SMS feature is active
func BulkSMS_enabled() bool {
    val := os.Getenv("FEATURE_BULK_SMS")
    return val == "true" || val == "1"
}


func Load() Config {
	godotenv.Load()
	return Config{
		SMSAPIKey:   os.Getenv("SMS_API_KEY"),
		SMSUsername: os.Getenv("SMS_USERNAME"),
		SMSEndpoint: "https://bulksms.talksasa.com/api/v3/sms/send",
	}
}
