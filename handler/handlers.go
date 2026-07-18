package handler

import (
	"encoding/json"
	"net/http"
	"what-is-the-weather/service"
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

func WeatherHandler(ws service.WeatherService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res, err := ws.GetWeather()
		if err != nil {
			w.WriteHeader(500)
			return
		}

		w.WriteHeader(200)
		json.NewEncoder(w).Encode(res)

	}
}
