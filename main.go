package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"lab6/db"
	"lab6/dbase"
	"lab6/kmeans"
)

// Poprzedni kod
/*
import (
	"fmt"
	"lab6/kmeans"
)

func main() {
	beers := dbase.GetBeersAll()
	for i := range beers {
		beer := beers[i]
		fmt.Println(i, beer.Id, beer.Name, beer.Rateavg)
	}

	clusters := kmeans.Kmeans(beers, 10)
	for i := range clusters {
		c := clusters[i]
		fmt.Println("Cluster", c.Grupa, "count", len(c.GetBeers()))
		// przypisanie do tabeli `grpa`
		for _, b := range c.GetBeers() {
			_, err := db.Exec("INSERT INTO grpa VALUES(?, ?)", b.Id, c.Grupa)
			if err != nil {
				fmt.Println("db insert error:", err)
			}
		}
	}
}
*/

var beerTmpl = template.Must(template.New("beer").Parse(`
<!doctype html>
<html>
<head><meta charset="utf-8"><title>{{.Beer.Name}}</title></head>
<body>
  <h1>{{.Beer.Name}} (id: {{.Beer.Id}})</h1>
  <p>ABV: {{.Beer.Abv}} | IBU: {{.Beer.Ibu}} | Srednia ocena: {{.Beer.Rateavg}}</p>
  <h2>Piwa z tej samej grupy</h2>
  <ul>
  {{range .Randoms}}
	<li>{{.Id}} - {{.Name}}</li>
  {{else}}
	<li>brak piwa</li>
  {{end}}
  </ul>
</body>
</html>
`))

func beerHandler(w http.ResponseWriter, r *http.Request) {
	// URL path: /beer/{id}
	idStr := strings.TrimPrefix(r.URL.Path, "/beer/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	beer := dbase.GetBeer(id)
	if beer == nil || beer.Id == 0 {
		http.Error(w, "beer not found", http.StatusNotFound)
		return
	}

	var grupa int
	err = db.QueryRow("SELECT grupa FROM grpa WHERE piwo = ?;", id).Scan(&grupa)
	if err != nil {
		grupa = -1
	}

	randoms := dbase.GetBeersFromGroup(grupa, 10)

	data := struct {
		Beer    *dbase.Beer
		Randoms []*dbase.Beer
	}{beer, randoms}

	if err := beerTmpl.Execute(w, data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
}

func initGrpa() {
	db.Exec("DROP TABLE IF EXISTS grpa;")
	_, err := db.Exec("CREATE TABLE grpa (piwo INT, grupa INT);")
	if err != nil {
		log.Println("grpa table create error:", err)
	}
}

func runKMeans() {
	log.Println("Starting kmeans clustering...")
	db.Exec("DELETE FROM grpa;")
	beers := dbase.GetBeersAll()
	log.Printf("Loaded %d beers\n", len(beers))

	clusters := kmeans.Kmeans(beers, 10)
	for i := range clusters {
		c := clusters[i]
		log.Printf("Cluster %d: %d beers\n", c.Grupa, len(c.GetBeers()))
		for _, b := range c.GetBeers() {
			_, err := db.Exec("INSERT INTO grpa VALUES(?, ?)", b.Id, c.Grupa)
			if err != nil {
				fmt.Println("insert error:", err)
			}
		}
	}
	log.Println("Kmeans clustering complete")
}

func main() {
	initGrpa()
	runKMeans()
	http.HandleFunc("/beer/", beerHandler)
	log.Println("Listening on :8080 — open http://localhost:8080/beer/1")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
