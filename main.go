package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"

	"jsoap/client"
	"jsoap/handler"
	"jsoap/service"
)

func main() {
	apiKey := os.Getenv("NASA_API_KEY")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	tmpl := template.Must(template.ParseGlob("templates/*.html"))

	nasa := client.NewNASAClient(apiKey)
	numConv := client.NewNumberConvClient()
	neoSvc := service.NewNeoService(nasa)

	app := handler.NewApp(tmpl, nasa, numConv, neoSvc, "http://localhost:"+port)

	mux := http.NewServeMux()
	app.Routes(mux)

	addr := ":" + port
	fmt.Printf("JSOAP running at http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
