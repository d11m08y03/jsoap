package service

import (
	"encoding/xml"
	"io"
	"net/http"

	"jsoap/domain"
)

// SOAPHandler exposes NEO data as a SOAP/XML web service.
type SOAPHandler struct {
	neo *NeoService
}

func NewSOAPHandler(neo *NeoService) *SOAPHandler {
	return &SOAPHandler{neo: neo}
}

// neoRequestEnvelope decodes the full SOAP envelope in one pass so that
// Go's XML decoder resolves namespace prefixes from parent elements.
// The generic SOAPEnvelope uses innerxml which loses parent namespace
// context and breaks when prefixes like neo: are declared on <Envelope>.
type neoRequestEnvelope struct {
	XMLName xml.Name `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Body    struct {
		Request domain.GetNeoRequest
	} `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

func (h *SOAPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h.serveWSDL(w)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeSOAPFault(w, "Client", "failed to read request body")
		return
	}
	defer r.Body.Close()

	var env neoRequestEnvelope
	if err := xml.Unmarshal(body, &env); err != nil {
		writeSOAPFault(w, "Client", "malformed SOAP envelope")
		return
	}

	start, end := env.Body.Request.StartDate, env.Body.Request.EndDate
	if start == "" || end == "" {
		writeSOAPFault(w, "Client", "start_date and end_date are required")
		return
	}

	list, err := h.neo.GetNeoData(start, end)
	if err != nil {
		writeSOAPFault(w, "Server", err.Error())
		return
	}

	resp := domain.GetNeoResponse{NeoList: list}
	writeSOAPResponse(w, resp)
}

func writeSOAPResponse(w http.ResponseWriter, content any) {
	inner, _ := xml.Marshal(content)
	env := domain.SOAPEnvelope{
		Body: domain.SOAPBody{Content: inner},
	}

	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	w.Write([]byte(xml.Header))
	xml.NewEncoder(w).Encode(env)
}

func writeSOAPFault(w http.ResponseWriter, code, message string) {
	fault := domain.SOAPFault{Code: code, Message: message}
	inner, _ := xml.Marshal(fault)
	env := domain.SOAPEnvelope{
		Body: domain.SOAPBody{Content: inner},
	}

	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte(xml.Header))
	xml.NewEncoder(w).Encode(env)
}

func (h *SOAPHandler) serveWSDL(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	w.Write([]byte(wsdl))
}

const wsdl = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://schemas.xmlsoap.org/wsdl/"
             xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/"
             xmlns:tns="http://jsoap/neo"
             xmlns:xsd="http://www.w3.org/2001/XMLSchema"
             name="NeoService"
             targetNamespace="http://jsoap/neo">

  <types>
    <xsd:schema targetNamespace="http://jsoap/neo">
      <xsd:element name="GetNeoRequest">
        <xsd:complexType>
          <xsd:sequence>
            <xsd:element name="start_date" type="xsd:string"/>
            <xsd:element name="end_date" type="xsd:string"/>
          </xsd:sequence>
        </xsd:complexType>
      </xsd:element>
      <xsd:element name="GetNeoResponse">
        <xsd:complexType>
          <xsd:sequence>
            <xsd:element name="neo_list" type="tns:NeoList"/>
          </xsd:sequence>
        </xsd:complexType>
      </xsd:element>
    </xsd:schema>
  </types>

  <message name="GetNeoInput">
    <part name="parameters" element="tns:GetNeoRequest"/>
  </message>
  <message name="GetNeoOutput">
    <part name="parameters" element="tns:GetNeoResponse"/>
  </message>

  <portType name="NeoPortType">
    <operation name="GetNeo">
      <input message="tns:GetNeoInput"/>
      <output message="tns:GetNeoOutput"/>
    </operation>
  </portType>

  <binding name="NeoBinding" type="tns:NeoPortType">
    <soap:binding style="document" transport="http://schemas.xmlsoap.org/soap/http"/>
    <operation name="GetNeo">
      <soap:operation soapAction="http://jsoap/neo/GetNeo"/>
      <input><soap:body use="literal"/></input>
      <output><soap:body use="literal"/></output>
    </operation>
  </binding>

  <service name="NeoService">
    <port name="NeoPort" binding="tns:NeoBinding">
      <soap:address location="http://localhost:8080/soap/neo"/>
    </port>
  </service>
</definitions>`
