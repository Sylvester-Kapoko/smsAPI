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


func Load() Config {
	godotenv.Load()
	return Config{
		SMSAPIKey:   os.Getenv("SMS_API_KEY"),
		SMSUsername: os.Getenv("SMS_USERNAME"),
		SMSEndpoint: "https://bulksms.talksasa.com/api/v3/sms/send",
	}
}
