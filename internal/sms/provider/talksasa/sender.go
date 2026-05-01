package talksasa

import (

	"bytes"
	"encoding/json"
	"net/http"
	"github.com/joho/godotenv"
	"github.com/Sylvester-Kapoko/smsAPI/internal/sms"
	"log"
	"io"
)

type Sender struct {
	APIKey   string
	Username string
	Endpoint string
	Client   *http.Client
}

func init() {
	    godotenv.Load() // loads .env from current directory
    }


func (a Sender) Send(msg sms.Message) (sms.Result, error) {
	payload := map[string]string{
		"recipient": msg.To,
		"sender_id": a.Username,
		"type":      "plain",
		"message":   msg.Content,
	}

	// temporarily in sender.go before making the request
	log.Println("Using API Key:", a.APIKey)

	body, _ := json.Marshal(payload)
	

	req, err := http.NewRequest("POST", a.Endpoint, bytes.NewBuffer(body))
	if err != nil {
		return sms.Result{}, err
	}

	// ✅ API KEY USED HERE
	req.Header.Set("Authorization", "Bearer "+a.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := a.Client.Do(req)
	if err != nil {
		return sms.Result{}, err
	}
	defer resp.Body.Close()

	// Debug — remove after confirmed working
	respBody, _ := io.ReadAll(resp.Body)
	log.Println("TalkSasa raw response:", string(respBody))

	var raw struct {
		Status    string `json:"status"`
		Data string `json:"data"`
	} 

	json.Unmarshal(respBody, &raw)
	
	return sms.Result{
		Status:  raw.Status,
		Data: raw.Data,
	}, nil
}
