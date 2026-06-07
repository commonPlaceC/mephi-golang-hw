package cbr

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beevik/etree"
	"github.com/sirupsen/logrus"
)

const cbrURL = "https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx"

type Client struct {
	httpClient *http.Client
	margin     float64
}

func NewClient(margin float64) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		margin:     margin,
	}
}

func buildSOAPRequest() string {
	fromDate := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	toDate := time.Now().Format("2006-01-02")
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <KeyRate xmlns="http://web.cbr.ru/">
      <fromDate>%s</fromDate>
      <ToDate>%s</ToDate>
    </KeyRate>
  </soap12:Body>
</soap12:Envelope>`, fromDate, toDate)
}

func (c *Client) FetchRateWithMargin() (float64, error) {
	soapRequest := buildSOAPRequest()
	req, err := http.NewRequest("POST", cbrURL, bytes.NewBuffer([]byte(soapRequest)))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("cbr request: %w", err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("read cbr response: %w", err)
	}

	rate, err := parseXMLResponse(rawBody)
	if err != nil {
		return 0, err
	}

	rate += c.margin
	logrus.WithField("rate", rate).Info("CBR key rate fetched")
	return rate, nil
}

func parseXMLResponse(rawBody []byte) (float64, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(rawBody); err != nil {
		return 0, fmt.Errorf("parse xml: %w", err)
	}

	krElements := doc.FindElements("//diffgram/KeyRate/KR")
	if len(krElements) == 0 {
		return 0, errors.New("key rate data not found")
	}

	latestKR := krElements[len(krElements)-1]
	rateElement := latestKR.FindElement("./Rate")
	if rateElement == nil {
		return 0, errors.New("rate tag missing")
	}

	var rate float64
	if _, err := fmt.Sscanf(rateElement.Text(), "%f", &rate); err != nil {
		return 0, fmt.Errorf("convert rate: %w", err)
	}
	return rate, nil
}
