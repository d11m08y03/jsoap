package client

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"time"

	"jsoap/domain"
)

// NumberConvClient consumes the public NumberConversion SOAP web service
// at dataaccess.com.
type NumberConvClient struct {
	Endpoint   string
	HTTPClient *http.Client
}

func NewNumberConvClient() *NumberConvClient {
	return &NumberConvClient{
		Endpoint:   "https://www.dataaccess.com/webservicesserver/NumberConversion.wso",
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
	}
}

// ConversionResult contains the result and the raw SOAP exchange for display.
type ConversionResult struct {
	Words       string
	RequestXML  string
	ResponseXML string
}

// NumberToWords converts a number to its English word representation
// via the external SOAP service. Returns the result and raw XML exchange.
func (c *NumberConvClient) NumberToWords(number uint64) (*ConversionResult, error) {
	req := domain.NumberToWordsRequest{Number: number}
	innerXML, err := xml.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	envelope := domain.SOAPEnvelope{
		Body: domain.SOAPBody{Content: innerXML},
	}
	payload, err := xml.Marshal(envelope)
	if err != nil {
		return nil, fmt.Errorf("marshaling envelope: %w", err)
	}

	payload = append([]byte(xml.Header), payload...)
	requestXML := string(payload)

	httpReq, err := http.NewRequest(http.MethodPost, c.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "text/xml; charset=utf-8")
	httpReq.Header.Set("SOAPAction", "")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("soap request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	responseXML := string(body)

	var respEnvelope domain.SOAPEnvelope
	if err := xml.Unmarshal(body, &respEnvelope); err != nil {
		return nil, fmt.Errorf("unmarshaling envelope: %w", err)
	}

	var result domain.NumberToWordsResponse
	if err := xml.Unmarshal(respEnvelope.Body.Content, &result); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}

	return &ConversionResult{
		Words:       result.Result,
		RequestXML:  requestXML,
		ResponseXML: responseXML,
	}, nil
}
