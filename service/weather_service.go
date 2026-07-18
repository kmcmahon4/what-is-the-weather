package service

import "what-is-the-weather/config"

type WeatherService interface {
	GetWeather() (WeatherResponse, error)
}

type weatherService struct {
	config config.Config
}

type WeatherResponse struct {
	Weather string `json:"weather"`
}

func NewWeatherService(config config.Config) WeatherService {
	return &weatherService{
		config: config,
	}

}

func (w *weatherService) GetWeather() (WeatherResponse, error) {
	return WeatherResponse{
		Weather: "sunny",
	}, nil
}
