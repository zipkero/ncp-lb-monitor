package ncp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	BaseURL = "https://ncloud.apigw.ntruss.com"
)

type Client struct {
	accessKey  string
	secretKey  string
	region     string
	httpClient *http.Client

	// OnRequest는 API 호출 완료 시 호출되는 콜백 (경로, 소요시간)
	OnRequest func(path string, duration time.Duration)
}

func NewClient(accessKey, secretKey, region string) *Client {
	return &Client{
		accessKey:  accessKey,
		secretKey:  secretKey,
		region:     region,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) makeSignature(method, uri string, timestamp string) string {
	message := method + " " + uri + "\n" + timestamp + "\n" + c.accessKey

	h := hmac.New(sha256.New, []byte(c.secretKey))
	h.Write([]byte(message))

	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func (c *Client) request(method, path string, result interface{}) error {
	timestamp := strconv.FormatInt(time.Now().UnixNano()/int64(time.Millisecond), 10)

	url := BaseURL + path

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return fmt.Errorf("요청 생성 실패: %w", err)
	}

	signature := c.makeSignature(method, path, timestamp)
	req.Header.Set("x-ncp-apigw-timestamp", timestamp)
	req.Header.Set("x-ncp-iam-access-key", c.accessKey)
	req.Header.Set("x-ncp-apigw-signature-v2", signature)
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := c.httpClient.Do(req)
	elapsed := time.Since(start)
	if c.OnRequest != nil {
		c.OnRequest(path, elapsed)
	}
	if err != nil {
		return fmt.Errorf("요청 실행 실패: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("응답 읽기 실패: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API 요청 실패 (status: %d): %s", resp.StatusCode, string(body))
	}

	if err := xml.Unmarshal(body, result); err != nil {
		return fmt.Errorf("응답 파싱 실패: %w (body: %s)", err, string(body[:min(500, len(body))]))
	}

	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
