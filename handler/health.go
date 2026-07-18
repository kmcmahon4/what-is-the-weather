package handler

import (
	"encoding/json"
	"net/http"
)

type healthResponse struct {
	Status string `json:"status"`
}

func HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res := healthResponse{
			Status: "ok",
		}

		w.WriteHeader(200)
		json.NewEncoder(w).Encode(res)
	}
}
