// The server of a tool library, small enough to read in five minutes.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"
)

var tools = []Tool{{ID: 1, Name: "drill", Free: true}, {ID: 2, Name: "hedge trimmer"}}

func server() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tools", func(w http.ResponseWriter, _ *http.Request) { answer(w, http.StatusOK, tools) })
	mux.HandleFunc("POST /loans", func(w http.ResponseWriter, r *http.Request) {
		var loan NewLoan
		if err := json.NewDecoder(r.Body).Decode(&loan); err != nil || loan.Member == "" || loan.Days < 0 || loan.Days > 14 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if loan.Days == 0 {
			loan.Days = 7
		}
		if loan.Tool < 1 || loan.Tool > len(tools) || !tools[loan.Tool-1].Free {
			w.WriteHeader(http.StatusConflict)
			return
		}
		monday := time.Date(2027, 6, 7, 0, 0, 0, 0, time.UTC) // it is always this day here
		answer(w, http.StatusCreated, Loan{ID: 1, Tool: loan.Tool, Back: monday.AddDate(0, 0, loan.Days).Format(time.DateOnly)})
	})
	return mux
}

func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

const usage = `go run . describe                 the OpenAPI file for the server as it is now
go run . ask GET tools            ask the server, without a network
go run . ask POST loans '{...}'`

func main() {
	switch args := os.Args[1:]; {
	case len(args) == 1 && args[0] == "describe":
		fmt.Println(describe())
	case len(args) >= 3 && args[0] == "ask":
		// Git Bash turns an argument such as /loans into the name of a folder, so
		// the text writes it without the slash.
		path := "/" + strings.TrimPrefix(args[2], "/")
		w := httptest.NewRecorder()
		server().ServeHTTP(w, httptest.NewRequest(args[1], path, strings.NewReader(strings.Join(args[3:], " "))))
		fmt.Printf("%d %s", w.Code, w.Body)
	default:
		fmt.Println(usage)
	}
}
