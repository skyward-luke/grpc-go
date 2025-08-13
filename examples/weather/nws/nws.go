package nws

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"google.golang.org/genproto/googleapis/type/latlng"
)

// LocationMeta represents the main response structure from /points endpoint
type LocationMeta struct {
	Context    []interface{} `json:"@context"`
	ID         string        `json:"@id"`
	Type       string        `json:"@type"`
	Geometry   Geometry      `json:"geometry"`
	Properties Properties    `json:"properties"`
}

// Geometry represents the geometric data
type Geometry struct {
	Type        string      `json:"type"`
	Coordinates interface{} `json:"coordinates"`
}

// Properties contains the main data about the point
type Properties struct {
	ID                  string           `json:"@id"`
	Type                string           `json:"@type"`
	CWA                 string           `json:"cwa"`
	ForecastOffice      string           `json:"forecastOffice"`
	GridID              string           `json:"gridId"`
	GridX               int              `json:"gridX"`
	GridY               int              `json:"gridY"`
	Forecast            string           `json:"forecast"`
	ForecastHourly      string           `json:"forecastHourly"`
	ForecastGridData    string           `json:"forecastGridData"`
	ObservationStations string           `json:"observationStations"`
	RelativeLocation    RelativeLocation `json:"relativeLocation"`
	ForecastZone        string           `json:"forecastZone"`
	County              string           `json:"county"`
	FireWeatherZone     string           `json:"fireWeatherZone"`
	TimeZone            string           `json:"timeZone"`
	RadarStation        string           `json:"radarStation"`
}

// RelativeLocation provides context about the location
type RelativeLocation struct {
	Type       string                     `json:"type"`
	Geometry   Geometry                   `json:"geometry"`
	Properties RelativeLocationProperties `json:"properties"`
}

// RelativeLocationProperties contains relative location details
type RelativeLocationProperties struct {
	City     string   `json:"city"`
	State    string   `json:"state"`
	Distance Distance `json:"distance"`
	Bearing  Bearing  `json:"bearing"`
}

// Distance represents distance information
type Distance struct {
	UnitCode string  `json:"unitCode"`
	Value    float64 `json:"value"`
}

// Bearing represents bearing/direction information
type Bearing struct {
	UnitCode string  `json:"unitCode"`
	Value    float64 `json:"value"`
}

// Forecast represents the forecast response structure
type Forecast struct {
	Context    []interface{}      `json:"@context"`
	Type       string             `json:"@type"`
	Geometry   Geometry           `json:"geometry"`
	Properties ForecastProperties `json:"properties"`
}

// ForecastProperties contains the forecast data
type ForecastProperties struct {
	Updated           string           `json:"updated"`
	Units             string           `json:"units"`
	ForecastGenerator string           `json:"forecastGenerator"`
	GeneratedAt       string           `json:"generatedAt"`
	UpdateTime        string           `json:"updateTime"`
	ValidTimes        string           `json:"validTimes"`
	Elevation         ElevationValue   `json:"elevation"`
	Periods           []ForecastPeriod `json:"periods"`
}

// ElevationValue represents elevation information
type ElevationValue struct {
	UnitCode string  `json:"unitCode"`
	Value    float64 `json:"value"`
}

// ForecastPeriod represents a single forecast period
type ForecastPeriod struct {
	Number                     int32  `json:"number"`
	Name                       string `json:"name"`
	StartTime                  string `json:"startTime"`
	EndTime                    string `json:"endTime"`
	IsDaytime                  bool   `json:"isDaytime"`
	Temperature                int32  `json:"temperature"`
	TemperatureUnit            string `json:"temperatureUnit"`
	TemperatureTrend           string `json:"temperatureTrend"`
	ProbabilityOfPrecipitation *struct {
		UnitCode string `json:"unitCode"`
		Value    int32  `json:"value"`
	} `json:"probabilityOfPrecipitation"`
	Dewpoint *struct {
		UnitCode string  `json:"unitCode"`
		Value    float32 `json:"value"`
	} `json:"dewpoint"`
	RelativeHumidity *struct {
		UnitCode string `json:"unitCode"`
		Value    int32  `json:"value"`
	} `json:"relativeHumidity"`
	WindSpeed        string `json:"windSpeed"`
	WindDirection    string `json:"windDirection"`
	Icon             string `json:"icon"`
	ShortForecast    string `json:"shortForecast"`
	DetailedForecast string `json:"detailedForecast"`
}

// APIError represents error responses from the API
type APIError struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance"`
}

// NWSClient handles requests to the National Weather Service API
type NWSClient struct {
	BaseURL    string
	UserAgent  string
	HTTPClient *http.Client
}

// NewNWSClient creates a new NWS API client
func NewNWSClient() *NWSClient {
	return &NWSClient{
		BaseURL:    "https://api.weather.gov",
		UserAgent:  "GoNWSClient/1.0 (your-email@example.com)", // Replace with your contact info
		HTTPClient: &http.Client{},
	}
}

// makeRequest is a helper method to make HTTP requests to the API
func (c *NWSClient) makeRequest(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set required headers
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	fmt.Println(string(body))
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for API errors
	if resp.StatusCode != http.StatusOK {
		var apiErr APIError
		if err := json.Unmarshal(body, &apiErr); err != nil {
			return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
		}
		return nil, fmt.Errorf("API error %d: %s - %s", apiErr.Status, apiErr.Title, apiErr.Detail)
	}

	return body, nil
}

func (c *NWSClient) GetForecastForLocation(location *latlng.LatLng) (*Forecast, error) {
	p, err := c.GetLocationMeta(location)
	if err != nil {
		return nil, err
	}
	return c.GetForecast(p.Properties.Forecast)
}

// GetLocationMeta fetches metadata for given location (lat/lng)
func (c *NWSClient) GetLocationMeta(location *latlng.LatLng) (*LocationMeta, error) {
	url := fmt.Sprintf("%s/points/%f,%f", c.BaseURL, location.Latitude, location.Longitude)

	body, err := c.makeRequest(url)
	if err != nil {
		return nil, err
	}

	var meta LocationMeta
	if err := json.Unmarshal(body, &meta); err != nil {
		return nil, fmt.Errorf("failed to unmarshal /points response: %w", err)
	}

	return &meta, nil
}

// GetForecast fetches forecast data from the given forecast URL
func (c *NWSClient) GetForecast(forecastURL string) (*Forecast, error) {
	body, err := c.makeRequest(forecastURL)
	if err != nil {
		return nil, err
	}

	var forecast Forecast
	if err := json.Unmarshal(body, &forecast); err != nil {
		return nil, fmt.Errorf("failed to unmarshal forecast response: %w", err)
	}

	return &forecast, nil
}
