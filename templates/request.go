package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type userReq struct {
	Name string `json:"name"`
}
type mapResult struct {
	Places []struct {
		FormattedAddress string `json:"formattedAddress"`
		Location         struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"location"`
		Viewport struct {
			Low struct {
				Latitude  float64 `json:"latitude"`
				Longitude float64 `json:"longitude"`
			} `json:"low"`
			High struct {
				Latitude  float64 `json:"latitude"`
				Longitude float64 `json:"longitude"`
			} `json:"high"`
		} `json:"viewport"`
		GoogleMapUrl string `json:"googleMapsUri"`
	} `json:"places"`
}

var tpl *template.Template

func main() {
	tpl, _ = template.ParseFiles("map.html")
	http.HandleFunc("/map", mapHandler)
	http.HandleFunc("/", homeHandler)
	fmt.Println("server started on http://localhost:6060")
	http.ListenAndServe(":6060", nil)

}

var user userReq

func mapHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		err := json.NewDecoder(r.Body).Decode(&user)
		if err != nil {
			log.Fatal(err)
		}
	}
	json.NewEncoder(w).Encode(mapReq(user.Name))
}
func homeHandler(w http.ResponseWriter, r *http.Request) {
	tpl.Execute(w, nil)
}

func mapReq(str string) mapResult {
	url := "https://google-map-places-new-v2.p.rapidapi.com/v1/places:searchText"

	type SearchRequest struct {
		TextQuery string `json:"textQuery"`
	}

	reqBody := SearchRequest{
		TextQuery: str,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Fatal(err)
	}
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))

	req.Header.Add("x-rapidapi-key", "fc9455b037mshe7b86dafd86902cp1741dejsn3e1dffba3c53")
	req.Header.Add("x-rapidapi-host", "google-map-places-new-v2.p.rapidapi.com")
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("X-Goog-FieldMask", "*")

	res, _ := http.DefaultClient.Do(req)
	var result mapResult
	defer res.Body.Close()
	json.NewDecoder(res.Body).Decode(&result)
	return result
}
