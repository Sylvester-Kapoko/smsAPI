package main

import ( 
	"log" 
	"net/http"
	"github.com/joho/godotenv"
	"github.com/Sylvester-Kapoko/smsAPI/internal/config" 
	"github.com/Sylvester-Kapoko/smsAPI/internal/sms" 
	"github.com/Sylvester-Kapoko/smsAPI/internal/sms/provider/talksasa"
)


func main() { 
	godotenv.Load()

	cfg := config.Load()

	// --- Provider ---
	sender := talksasa.Sender{ APIKey: cfg.SMSAPIKey, 
		Username: cfg.SMSUsername, Endpoint: 
		cfg.SMSEndpoint, Client: &http.Client{},
	}

	// --- Handler ---
	smsHandler := sms.NewHandler(sender)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", serveForm)
	mux.HandleFunc("POST /api/sms/send", smsHandler.SendSMS)
	// Bulk SMS Routes - always registered but protected inside handler (safer)
  mux.HandleFunc("/api/sms/bulk", smsHandler.BulkSend)
    // mux.HandleFunc("/api/sms/send", smsHandler.Send)   // if you have this
	log.Println("Server running on :8080") 
	http.ListenAndServe(":8080", mux)
}

func serveForm(w http.ResponseWriter, r *http.Request) {
	    http.ServeFile(w, r, "ui/sms_test.html")
    }
