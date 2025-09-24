package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/smtp"
	"os"
	"strings"
	"time"
	// other imports...
)

const (
	url        = "https://cvs-data-public.s3.us-east-1.amazonaws.com/last-availability.json"
	smtpServer = "smtp.gmail.com"
	smtpPort   = "587"
	sender     = "mya16384@gmail.com"  // replace with your Gmail
	password   = "yrin glgd filr vrzt" // Gmail App Password
	recipient  = "mya16384@gmail.com"
	subject    = "Visa Slot Alert for B2 (Regular)"
)

type VisaEntry struct {
	VisaLocation string `json:"visa_location"`
	VisaType     string `json:"visa_type"`
	CreatedOn    string `json:"createdon"`
	NoOfDates    int    `json:"no_of_dates"`
	NoOfApnts    int    `json:"no_of_apnts"`
	EarliestDate string `json:"earliest_date"`
}

type VisaData struct {
	Result    map[string][]VisaEntry `json:"result"`
	CreatedOn int64                  `json:"createdon"`
}

func isInYear2025(dateStr string) bool {
	t, err := time.Parse("02 Jan, 06", dateStr)
	if err != nil {
		return false
	}
	return t.Year() == 2025
}

func main() {
	lastMsg := ""

	fmt.Println("Tick at", time.Now())

	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:140.0) Gecko/20100101 Firefox/140.0")
	req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	req.Header.Set("Origin", "https://checkvisaslots.com")
	req.Header.Set("Referer", "https://checkvisaslots.com/")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "cross-site")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Read failed: %v", err)
	}

	//fmt.Println("Response body:", string(body))

	var data VisaData
	if err := json.Unmarshal(body, &data); err != nil {
		fmt.Printf("Error unmarshaling JSON: %v\n", err)
		os.Exit(1)
	}

	var matches []VisaEntry
	for _, entries := range data.Result {
		for _, entry := range entries {
			if entry.VisaType == "B2 (Regular)" && isInYear2025(entry.EarliestDate) {
				matches = append(matches, entry)
			}
		}
	}

	if len(matches) == 0 {
		fmt.Println("No B2 (Regular) entries found.")
		return
	}

	message := fmt.Sprintf("Subject: %s\r\n\r\n", subject)
	message += "Matching B2 (Regular) visa slots found:\n\n"
	for i, match := range matches {
		message += fmt.Sprintf("%d. Location: %s, Date: %s, Appointments: %d, Created: %s\n",
			i+1, match.VisaLocation, match.EarliestDate, match.NoOfApnts, match.CreatedOn)
	}

	if lastMsg != message && strings.Contains(message, "VAC") {
		auth := smtp.PlainAuth("", sender, password, smtpServer)
		err = smtp.SendMail(smtpServer+":"+smtpPort, auth, sender, []string{recipient}, []byte(message))
		if err != nil {
			fmt.Printf("Failed to send email: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Email sent successfully to", recipient)
	}
	lastMsg = message

	ticker := time.NewTicker(3 * time.Minute)
	defer ticker.Stop()

	for t := range ticker.C {
		fmt.Println("Tick at", t)

		client := &http.Client{}
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			log.Fatalf("Failed to create request: %v", err)
		}

		req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:140.0) Gecko/20100101 Firefox/140.0")
		req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
		req.Header.Set("Accept-Language", "en-US,en;q=0.5")
		req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
		req.Header.Set("Origin", "https://checkvisaslots.com")
		req.Header.Set("Referer", "https://checkvisaslots.com/")
		req.Header.Set("Connection", "keep-alive")
		req.Header.Set("Sec-Fetch-Dest", "empty")
		req.Header.Set("Sec-Fetch-Mode", "cors")
		req.Header.Set("Sec-Fetch-Site", "cross-site")

		resp, err := client.Do(req)
		if err != nil {
			log.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatalf("Read failed: %v", err)
		}

		//fmt.Println("Response body:", string(body))

		var data VisaData
		if err := json.Unmarshal(body, &data); err != nil {
			fmt.Printf("Error unmarshaling JSON: %v\n", err)
			os.Exit(1)
		}

		var matches []VisaEntry
		for _, entries := range data.Result {
			for _, entry := range entries {
				if entry.VisaType == "B2 (Regular)" && isInYear2025(entry.EarliestDate) {
					matches = append(matches, entry)
				}
			}
		}

		if len(matches) == 0 {
			fmt.Println("No B2 (Regular) entries found.")
			return
		}

		message := fmt.Sprintf("Subject: %s\r\n\r\n", subject)
		message += "Matching B2 (Regular) visa slots found:\n\n"
		for i, match := range matches {
			message += fmt.Sprintf("%d. Location: %s, Date: %s, Appointments: %d, Created: %s\n",
				i+1, match.VisaLocation, match.EarliestDate, match.NoOfApnts, match.CreatedOn)
		}

		if lastMsg != message && strings.Contains(message, "VAC") {
			auth := smtp.PlainAuth("", sender, password, smtpServer)
			err = smtp.SendMail(smtpServer+":"+smtpPort, auth, sender, []string{recipient}, []byte(message))
			if err != nil {
				fmt.Printf("Failed to send email: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("✅ Email sent successfully to", recipient)
		}
		lastMsg = message
	}
}
