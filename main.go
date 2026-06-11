package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Job struct {
	Title    string `json:"title"`
	Company  string `json:"company"`
	Location string `json:"location"`
}

var jobs []Job

func jobsHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodPost:

		var job Job

		err := json.NewDecoder(r.Body).Decode(&job)

		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		jobs = append(jobs, job)

		fmt.Println("Job berhasil ditambahkan", job.Title)

		w.WriteHeader(http.StatusCreated)
		fmt.Fprintln(w, "Job created")

	case http.MethodGet:

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jobs)

	default:

		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func getJobsHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(jobs)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintln(w, "Smart Job Alert API Runing")
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/jobs", jobsHandler)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
