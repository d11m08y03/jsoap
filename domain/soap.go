package domain

import "encoding/xml"

// SOAP envelope types for marshaling and unmarshaling SOAP messages.

type SOAPEnvelope struct {
	XMLName xml.Name  `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Body    SOAPBody  `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

type SOAPBody struct {
	Content []byte `xml:",innerxml"`
}

// SOAPFault represents a SOAP fault response.
type SOAPFault struct {
	XMLName xml.Name `xml:"http://schemas.xmlsoap.org/soap/envelope/ Fault"`
	Code    string   `xml:"faultcode"`
	Message string   `xml:"faultstring"`
}

// NumberToWordsRequest is the request type for the external NumberConversion SOAP service.
type NumberToWordsRequest struct {
	XMLName xml.Name `xml:"http://www.dataaccess.com/webservicesserver/ NumberToWords"`
	Number  uint64   `xml:"ubiNum"`
}

// NumberToWordsResponse is the response from the NumberConversion SOAP service.
type NumberToWordsResponse struct {
	XMLName xml.Name `xml:"http://www.dataaccess.com/webservicesserver/ NumberToWordsResponse"`
	Result  string   `xml:"NumberToWordsResult"`
}

// GetNeoRequest is the request for our own SOAP NEO service.
type GetNeoRequest struct {
	XMLName   xml.Name `xml:"http://jsoap/neo GetNeoRequest"`
	StartDate string   `xml:"start_date"`
	EndDate   string   `xml:"end_date"`
}

// GetNeoResponse wraps the NEO list in a SOAP-compatible response.
type GetNeoResponse struct {
	XMLName xml.Name `xml:"http://jsoap/neo GetNeoResponse"`
	NeoList NeoList  `xml:"neo_list"`
}
