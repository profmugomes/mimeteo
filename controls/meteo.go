// Copyright (C) 2026 Murilo Gomes <profmugomes.com.br>
// SPDX-License-Identifier: GPL-2.0-only

// Site: https://www.profmugomes.com.br

package controls

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func BuscarClima(lat, lon string) (map[string]any, error) {
	sURL := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%s&longitude=%s&current=rain,snowfall,wind_speed_10m,temperature_2m&daily=temperature_2m_max,temperature_2m_min,precipitation_sum,snowfall_sum,rain_sum&timezone=auto",
		lat,
		lon,
	)

	resp, err := http.Get(sURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erro Open-Meteo: %s", resp.Status)
	}
	
	var data map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	
	return data, nil
}

func ClimaAtual(data map[string]any) []string {
	current, ok := data["current"].(map[string]any)
	if !ok {
		return []string{"Indisponível"}
	}

	temp, _ := current["temperature_2m"].(float64)
	wind, _ := current["wind_speed_10m"].(float64)
	time, _ := current["time"].(string)
	rain, _ := current["rain"].(float64)

	return []string{time, strconv.FormatFloat(temp, 'f', 2, 64) + " °C", strconv.FormatFloat(wind, 'f', 2, 64) + " mm", strconv.FormatFloat(rain, 'f', 2, 64) + " mm\n"}
}

func PrevisaoDiaria(data map[string]any, days int) ([]string, string) {
	daily, ok := data["daily"].(map[string]any)
	if !ok {
		return nil, "Previsão diária indisponível"
	}

	dates := daily["time"].([]any)
	max := daily["temperature_2m_max"].([]any)
	min := daily["temperature_2m_min"].([]any)
	precipitation_sum := daily["precipitation_sum"].([]any)
	snow := daily["snowfall_sum"].([]any)
	rain := daily["rain_sum"].([]any)

	var c []string
	for i := 0; i < days && i < len(dates); i++ {
		c = append(c, fmt.Sprintf(
			"%s | %.1f °C / %.1f °C | %.1f mm | %.1f mm | %.1f mm",
			dates[i],
			max[i],
			min[i],
			precipitation_sum[i],
			snow[i],
			rain[i],
		))
	}

	return c, ""
}
