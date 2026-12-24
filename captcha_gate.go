package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

type Signup struct {
	Email          string `json:"email"`
	Name           string `json:"name"`
	Token          string `json:"token"`
	IP             string `json:"ip"`
	WidgetRecordID string `json:"widget_record_id"`
}

type Receipt struct {
	Email  string
	Amount int64
}

type Reminder struct {
	Email string
	Text  string
}

type CampaignReport struct {
	Accepted  int
	Receipts  int
	Reminders int
}

type Envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type Client struct {
	BaseURL string
	Key     string
	HTTP    *http.Client
}

func NewClient() (*Client, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, errors.New("INFRAI_API_KEY is required")
	}
	return &Client{BaseURL: "https://api.infrai.cc", Key: key, HTTP: &http.Client{Timeout: 10 * time.Second}}, nil
}

func (c *Client) post(ctx context.Context, path string, input any, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.Key)
		req.Header.Set("Content-Type", "application/json")
		res, err := c.HTTP.Do(req)
		if err != nil {
			return err
		}
		payload, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return readErr
		}
		var env Envelope
		if err := json.Unmarshal(payload, &env); err != nil {
			return fmt.Errorf("decode envelope: %w", err)
		}
		if res.StatusCode == http.StatusTooManyRequests {
			delay := time.Duration(1<<attempt) * 100 * time.Millisecond
			if retryAfter, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && retryAfter > 0 {
				delay = time.Duration(retryAfter) * time.Second
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
			continue
		}
		if !env.OK {
			return fmt.Errorf("infrai request rejected: %s", string(env.Error))
		}
		if res.StatusCode >= 500 {
			return fmt.Errorf("infrai transport status %d", res.StatusCode)
		}
		if output != nil && len(env.Data) > 0 {
			return json.Unmarshal(env.Data, output)
		}
		return nil
	}
	return errors.New("request retry budget exhausted")
}

func (c *Client) VerifyCaptcha(ctx context.Context, signup Signup) error {
	var result map[string]any
	return c.post(ctx, "/v1/captcha/verify", map[string]any{
		"widget_record_id": signup.WidgetRecordID, "token": signup.Token, "vendor": "hcaptcha", "ip": signup.IP,
		"action": "nonprofit_signup", "score_threshold": 0.5,
	}, &result)
}

func AcceptSignup(ctx context.Context, client *Client, signup Signup) (Receipt, Reminder, error) {
	if signup.Email == "" || signup.Token == "" {
		return Receipt{}, Reminder{}, errors.New("email and captcha token are required")
	}
	if err := client.VerifyCaptcha(ctx, signup); err != nil {
		return Receipt{}, Reminder{}, err
	}
	return Receipt{Email: signup.Email, Amount: 0}, Reminder{Email: signup.Email, Text: "Thank you for joining the nonprofit community."}, nil
}

func main() {
	client, err := NewClient()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	recipient := os.Getenv("INFRAI_TEST_RECIPIENT")
	if recipient == "" {
		fmt.Fprintln(os.Stderr, "INFRAI_TEST_RECIPIENT is required")
		os.Exit(1)
	}
	widgetRecordID := os.Getenv("INFRAI_WIDGET_RECORD_ID")
	if widgetRecordID == "" {
		fmt.Fprintln(os.Stderr, "INFRAI_WIDGET_RECORD_ID is required")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, reminder, err := AcceptSignup(ctx, client, Signup{Email: recipient, Name: "A donor", Token: "from-request", IP: "127.0.0.1", WidgetRecordID: widgetRecordID})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	report := CampaignReport{Accepted: 1, Receipts: 1, Reminders: 1}
	fmt.Printf("accepted signup for %s; report=%+v\n", reminder.Email, report)
}
