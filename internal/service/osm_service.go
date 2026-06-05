package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"backend/internal/config"
	"backend/internal/model"
)

type OSMPlace struct {
	PlaceID     int64             `json:"place_id"`
	OsmID       string            `json:"osm_id"`
	DisplayName string            `json:"display_name"`
	Name        string            `json:"name"`
	Lat         string            `json:"lat"`
	Lon         string            `json:"lon"`
	Category    string            `json:"category"`
	Type        string            `json:"type"`
	Address     map[string]string `json:"address"`
	ExtraTags   map[string]string `json:"extratags"`
}

type OSMService interface {
	Search(ctx context.Context, q string, lat, lng float64) ([]OSMPlace, error)
	ToPlace(osm OSMPlace) *model.Place
}

type osmService struct{ nominatimURL string; client *http.Client }

func NewOSMService(cfg *config.Config) OSMService {
	return &osmService{nominatimURL: cfg.OSM.NominatimURL, client: &http.Client{}}
}

func (s *osmService) Search(ctx context.Context, q string, lat, lng float64) ([]OSMPlace, error) {
	params := url.Values{}
	params.Set("q", q)
	params.Set("format", "json")
	params.Set("extratags", "1")
	params.Set("addressdetails", "1")
	params.Set("limit", "10")
	if lat != 0 && lng != 0 {
		params.Set("viewbox", fmt.Sprintf("%f,%f,%f,%f", lng-0.1, lat+0.1, lng+0.1, lat-0.1))
		params.Set("bounded", "1")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", s.nominatimURL+"/search?"+params.Encode(), nil)
	if err != nil { return nil, err }
	req.Header.Set("User-Agent", "MrTravel/1.0")
	resp, err := s.client.Do(req)
	if err != nil { return nil, err }
	defer resp.Body.Close()
	var results []OSMPlace
	return results, json.NewDecoder(resp.Body).Decode(&results)
}

func (s *osmService) ToPlace(osm OSMPlace) *model.Place {
	osmID := fmt.Sprintf("%s%d", "osm", osm.PlaceID)
	lat, lng := 0.0, 0.0
	fmt.Sscanf(osm.Lat, "%f", &lat)
	fmt.Sscanf(osm.Lon, "%f", &lng)
	cat := osmCategoryToPlaceCategory(osm.Category, osm.Type)
	tags, _ := json.Marshal(osm.ExtraTags)
	return &model.Place{OsmID: &osmID, Name: osm.Name, Address: osm.DisplayName, Latitude: lat, Longitude: lng, Category: cat, Tags: tags}
}

func osmCategoryToPlaceCategory(cat, typ string) model.PlaceCategory {
	switch cat {
	case "amenity":
		switch typ {
		case "restaurant", "cafe", "food_court", "fast_food": return model.CatRestaurant
		case "hotel", "hostel", "motel": return model.CatAccommodation
		}
	case "tourism": return model.CatAttraction
	case "shop": return model.CatShopping
	case "public_transport", "railway", "aeroway": return model.CatTransport
	}
	return model.CatOther
}
