package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

var tpl *template.Template

type Artist struct {
	Id           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	Dates        string   `json:"dates"`
	Relations    string   `json:"relations"`
}

type Errorstruct struct {
	ErrorCode    int
	ErrorMessage string
}

var errorStruct Errorstruct
var artists []Artist

type Location struct {
	Index []struct {
		Id       int      `json:"id"`
		Location []string `json:"locations"`
		Date     string   `json:"dates"`
	}
}

var locations Location

type Date struct {
	Index []struct {
		Id   int      `json:"id"`
		Date []string `json:"dates"`
	} `json:"index"`
}

var dates Date

type Relation struct {
	Index []struct {
		Id             int                 `json:"id"`
		DatesLocations map[string][]string `json:"datesLocations"`
	} `json:"index"`
}

var relations Relation

var apiLinks = map[string]string{
	"artists":   "https://groupietrackers.herokuapp.com/api/artists",
	"locations": "https://groupietrackers.herokuapp.com/api/locations",
	"dates":     "https://groupietrackers.herokuapp.com/api/dates",
	"relations": "https://groupietrackers.herokuapp.com/api/relation",
}

func messenger() {
	var wg sync.WaitGroup

	for idx, link := range apiLinks {

		wg.Add(1)

		go func(position string, link string) {

			defer wg.Done()

			data, err := http.Get(link)
			if err != nil {
				log.Fatal("Internet Connection Error.")
			}
			defer data.Body.Close()

			if position == "artists" {

				err = json.NewDecoder(data.Body).Decode(&artists)

			} else if position == "locations" {

				err = json.NewDecoder(data.Body).Decode(&locations)

			} else if position == "dates" {

				err = json.NewDecoder(data.Body).Decode(&dates)

			} else {

				err = json.NewDecoder(data.Body).Decode(&relations)

			}

			if err != nil {
				log.Fatal(err)
			}

		}(idx, link)
	}

	wg.Wait()
}

type ComposedData struct {
	Id           int
	Image        string
	Name         string
	Members      []string
	CreationDate int
	FirstAlbum   string
	Locations    []string
	Dates        []string
	Relations    map[string][]string
}

func allDataCompose(id int) (output ComposedData) {
	output.Id = id
	output.Image = artists[id].Image
	output.Name = artists[id].Name
	output.Members = artists[id].Members
	output.CreationDate = artists[id].CreationDate
	output.FirstAlbum = artists[id].FirstAlbum
	output.Locations = locations.Index[id].Location
	output.Dates = dates.Index[id].Date
	output.Relations = relations.Index[id].DatesLocations

	return
}
func homeHandler(w http.ResponseWriter, r *http.Request) {
	defer panicFunc(w)
	if r.URL.Path != "/" {
		errorStruct.ErrorCode = http.StatusNotFound
		errorStruct.ErrorMessage = "Page Not Found"
		tpl.ExecuteTemplate(w, "error.html", errorStruct)
		return
	}
	tpl = template.Must(template.ParseGlob("templates/*.html"))

	id, _ := strconv.Atoi(r.URL.Query().Get("id"))

	switch id {
	case 0:
		tpl.ExecuteTemplate(w, "index.html", artists[:16])
	case 2:
		tpl.ExecuteTemplate(w, "index.html", artists[16:32])
	case 3:
		tpl.ExecuteTemplate(w, "index.html", artists[32:48])
	case 4:
		tpl.ExecuteTemplate(w, "index.html", artists[48:])
	default:
		http.Redirect(w, r, "/?id=0", 302)
	}

}
func moreHandler(w http.ResponseWriter, r *http.Request) {
	defer panicFunc(w)
	id := r.URL.Query().Get("id")
	val, _ := strconv.Atoi(id)
	if len(r.URL.Query()) < 1 || val > len(artists) {
		http.Redirect(w, r, "/", 302)
		return
	}

	allData := allDataCompose(val - 1)

	tpl.ExecuteTemplate(w, "more.html", allData)

}

// handling user auto suggestion saerch request starts here
type Result struct {
	Id          string
	Source      string
	FoundResult string
}

func searchArtist(query string, ctx context.Context) ([][]Result, error) {
	var wg sync.WaitGroup

	query = strings.TrimSpace(query)
	query = strings.ToLower(query)
	var results [][]Result
	ch := make(chan []Result)
	if query == "" {
		return results, nil
	}
	wg.Add(3)
	//Artist Goroutine
	go func(ctx context.Context) {
		defer wg.Done()
		var localResultArtist []Result

		for idx, val := range artists {

			if ctx.Err() != nil {
				fmt.Println("search ended")
				return
			}

			if strings.Contains(strings.ToLower(val.Name), strings.ToLower(query)) {
				localResultArtist = append(localResultArtist, Result{
					Id:          strconv.Itoa(idx + 1),
					Source:      "Artist/Band",
					FoundResult: val.Name,
				})
			}
			for _, mem := range val.Members {
				if strings.Contains(strings.ToLower(mem), query) {
					localResultArtist = append(localResultArtist, Result{
						Id:          strconv.Itoa(idx + 1),
						Source:      "Member of " + artists[idx].Name,
						FoundResult: mem,
					})
				}
			}

			if strings.Contains(strconv.Itoa(val.CreationDate), query) {
				localResultArtist = append(localResultArtist, Result{
					Id:          strconv.Itoa(idx + 1),
					Source:      "Creation Date of " + artists[idx].Name,
					FoundResult: strconv.Itoa(val.CreationDate),
				})
			}
			if strings.Contains(strings.ToLower(val.FirstAlbum), query) {
				localResultArtist = append(localResultArtist, Result{
					Id:          strconv.Itoa(idx + 1),
					Source:      "First Album of " + artists[idx].Name,
					FoundResult: val.FirstAlbum,
				})

			}
		}
		if localResultArtist != nil {
			ch <- localResultArtist
		}

	}(ctx)

	//Location Goroutine
	go func(ctx context.Context) {
		defer wg.Done()
		var localResultLocation []Result
		for idx, loc := range locations.Index {

			if ctx.Err() != nil {
				fmt.Println("search ended")
				return
			}

			for _, loca := range loc.Location {
				if strings.Contains(strings.ToLower(loca), query) {
					localResultLocation = append(localResultLocation, Result{
						Id:          strconv.Itoa(idx + 1),
						FoundResult: loca,
						Source:      "Location of " + artists[idx].Name,
					})
				}
			}
		}
		if localResultLocation != nil {
			ch <- localResultLocation
		}

	}(ctx)

	//Date Goroutine
	go func(ctx context.Context) {
		defer wg.Done()
		var localResultDate []Result
		for idx, date := range dates.Index {

			if ctx.Err() != nil {
				fmt.Println("search ended")
				return
			}

			for _, detes := range date.Date {
				if strings.Contains(strings.ToLower(strings.ReplaceAll(detes, "*", "")), query) {
					localResultDate = append(localResultDate, Result{
						Id:          strconv.Itoa(idx + 1),
						FoundResult: strings.ReplaceAll(detes, "*", ""),
						Source:      "Date",
					})
				}
			}
		}
		if localResultDate != nil {
			ch <- localResultDate
		}

	}(ctx)

	go func() {
		wg.Wait()
		close(ch)
	}()

	// var i int = 0

	for val := range ch {
		results = append(results, val)
		// i++
	}

	if ctx.Err() != nil {
		return results, fmt.Errorf("search cancelled")
	}
	
	return results, nil

}

// filter Handler
func filterHandler(w http.ResponseWriter, r *http.Request) {
	defer panicFunc(w)
	if len(r.URL.Query()) < 1 {
		http.Redirect(w, r, "/", 302)
	}
	var ex []Artist
	// exactMember, _ := strconv.Atoi(r.URL.Query().Get("memexact"))

	var exactMembers = make(map[int]bool)

	for i := 1; i <= 8; i++ {
		if r.URL.Query().Get("exactMem"+strconv.Itoa(i)) != "" {
			exactMembers[i] = true
		}
	}

	minMember, _ := strconv.Atoi(r.URL.Query().Get("minMem"))
	maxMember, _ := strconv.Atoi(r.URL.Query().Get("maxMem"))

	creationYearExact, _ := strconv.Atoi(r.URL.Query().Get("exactCreationDate"))
	creationYearMin, _ := strconv.Atoi(r.URL.Query().Get("minCreationDate"))
	creationYearMax, _ := strconv.Atoi(r.URL.Query().Get("maxCreationDate"))

	albumDateExact := r.URL.Query().Get("exactFirstAlbumDate")
	albumDateMin, _ := strconv.Atoi(r.URL.Query().Get("minFirstAlbumDate"))
	albumDateMax, _ := strconv.Atoi(r.URL.Query().Get("maxFirstAlbumDate"))

	location := r.URL.Query().Get("concertsLocation")
	location = strings.Split(location, ",")[0]
	for idx, art := range artists {

		if len(exactMembers) > 0 {
			if !exactMembers[len(art.Members)] {
				continue
			}
		}

		if creationYearExact != 1957 && creationYearExact != art.CreationDate {
			continue
		}
		if albumDateExact != "" && !strings.Contains(art.FirstAlbum, albumDateExact) {
			continue
		}
		if minMember != 0 && maxMember != 0 && !(len(art.Members) >= minMember && len(art.Members) <= maxMember) {
			continue
		}
		if creationYearMin != 0 && creationYearMax != 0 && !(art.CreationDate >= creationYearMin && art.CreationDate <= creationYearMax) {
			continue
		}
		num := strings.Split(art.FirstAlbum, "-")
		number, _ := strconv.Atoi(num[2])

		if albumDateMax != 0 && albumDateMin != 0 && !(number >= albumDateMin && number <= albumDateMax) {
			continue
		}

		skip := true

		for _, loc := range locations.Index[idx].Location {

			if strings.Contains(strings.ToLower(loc), strings.ToLower(location)) {
				skip = false
				break
			}
		}

		if skip {
			continue
		}

		ex = append(ex, art)
	}

	tpl.ExecuteTemplate(w, "filtered.html", ex)

}
func panicFunc(w http.ResponseWriter) {
	if rec := recover(); rec != nil {
		errorStruct.ErrorCode = http.StatusInternalServerError
		errorStruct.ErrorMessage = "Internal Server Error"
		tpl.ExecuteTemplate(w, "error.html", errorStruct)
	}
}
func searchAutoSuggest(w http.ResponseWriter, r *http.Request) {
	defer panicFunc(w)
	//matchingData := make(map[string]string)
	if len(r.URL.Query()) < 1 {
		http.Redirect(w, r, "/", 302)
	}

	ctx := r.Context()

	userInput := r.URL.Query().Get("lookFor")
	output, saerchErr := searchArtist(userInput, ctx)

	if saerchErr != nil {
		return
	}
	// matchingData["members"] = userInput

	json.NewEncoder(w).Encode(output)

	//  fmt.Println(userInput)
	//  fmt.Println(output)

}

func main() {
	messenger()

	port := os.Getenv("port")

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	http.HandleFunc("/more", moreHandler)
	http.HandleFunc("/map", mapHandler)

	/* routing home page request   */
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/filtered", filterHandler)

	/* routing search auto suggestion  request   */
	http.HandleFunc("/search", searchAutoSuggest)

	if port == "" {
		port = "5050"

	}

	fmt.Printf("server running on http://localhost:%v\n", port)
	http.ListenAndServe(":"+port, nil)

}

// map api struct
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

// api for searching

var apiError map[string]string

var mapReqClient = &http.Client{}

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
	req, er := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if er != nil {
		log.Fatal(er)
	}

	req.Header.Add("x-rapidapi-key", "ee481ebb27msh3822fe4764ccec5p1fcfa8jsna690ca09bc6e")
	req.Header.Add("x-rapidapi-host", "google-map-places-new-v2.p.rapidapi.com")
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("X-Goog-FieldMask", "*")

	res, _ := mapReqClient.Do(req)
	var result mapResult

	if res.StatusCode != 200 {
		json.NewDecoder(res.Body).Decode(&apiError)
		return result
	}

	defer res.Body.Close()
	json.NewDecoder(res.Body).Decode(&result)
	return result
}

// map Handler

func mapHandler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()
	var idx int
	for _, art := range artists {
		if strings.ToLower(art.Name) == strings.ToLower(string(body)) {
			idx = art.Id
		}
	}
	if idx == 0 {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	var wg sync.WaitGroup
	var MapChan = make(chan mapResult)
	var AllMap []mapResult
	if idx > 0 {
		for _, each := range locations.Index[idx-1].Location {
			wg.Add(1)
			go func(s string) {
				defer wg.Done()
				MapChan <- mapReq(s)

			}(each)
		}
		go func() {
			wg.Wait()
			close(MapChan)

		}()

		for mapS := range MapChan {
			AllMap = append(AllMap, mapS)
		}
	}

	if _, ok := apiError["message"]; ok {
		w.WriteHeader(429)
		fmt.Fprintln(w, apiError["message"])
		return
	}

	json.NewEncoder(w).Encode(AllMap)

}
