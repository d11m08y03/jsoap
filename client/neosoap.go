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

// NeoSOAPClient consumes our own SOAP NEO web service.
type NeoSOAPClient struct {
	Endpoint   string
	HTTPClient *http.Client
}

func NewNeoSOAPClient(endpoint string) *NeoSOAPClient {
	return &NeoSOAPClient{
		Endpoint:   endpoint,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// GetNeo fetches NEO data via SOAP and returns the raw response bytes
// along with the parsed response.
func (c *NeoSOAPClient) GetNeo(startDate, endDate string) ([]byte, *domain.GetNeoResponse, error) {
	req := domain.GetNeoRequest{
		StartDate: startDate,
		EndDate:   endDate,
	}
	innerXML, _ := xml.Marshal(req)

	envelope := domain.SOAPEnvelope{
		Body: domain.SOAPBody{Content: innerXML},
	}
	payload, _ := xml.Marshal(envelope)
	payload = append([]byte(xml.Header), payload...)

	httpReq, err := http.NewRequest(http.MethodPost, c.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, nil, fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "text/xml; charset=utf-8")
	httpReq.Header.Set("SOAPAction", "http://jsoap/neo/GetNeo")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, nil, fmt.Errorf("soap request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return body, nil, fmt.Errorf("soap service returned %d", resp.StatusCode)
	}

	var respEnvelope domain.SOAPEnvelope
	if err := xml.Unmarshal(body, &respEnvelope); err != nil {
		return body, nil, fmt.Errorf("unmarshaling envelope: %w", err)
	}

	var result domain.GetNeoResponse
	if err := xml.Unmarshal(respEnvelope.Body.Content, &result); err != nil {
		return body, nil, fmt.Errorf("unmarshaling response: %w", err)
	}

	return body, &result, nil
}
