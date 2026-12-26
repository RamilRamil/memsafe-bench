package adapters

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/RamilRamil/memsafe-bench/internal/calc"
	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

const (
	SearchPath = "/resource/BaseSearchResource/get/"
	PinPath    = "/resource/PinResource/get/"

	htmlType = "text/html; charset=utf-8"
	jsonType = "application/json"
	textType = "text/plain; charset=utf-8"
)

type pinFields struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Domain      string `json:"domain"`
	Link        string `json:"link"`
}

type pinStats struct {
	Saves int `json:"saves"`
}

type pinCard struct {
	pinFields
	Aggregated struct {
		Stats pinStats `json:"aggregated_stats"`
	} `json:"aggregated_pin_data"`
	CreatedAt string            `json:"created_at"`
	Pinner    map[string]string `json:"pinner"`
	Board     map[string]string `json:"board"`
}

type searchData struct {
	Results []pinFields `json:"results"`
}

type resource struct {
	Data any `json:"data"`
}

type searchResource struct {
	Data     searchData `json:"data"`
	Bookmark *string    `json:"bookmark"`
}

type resourceResponse struct {
	Response any `json:"resource_response"`
}

func fieldsOf(pin domain.FeedPin) pinFields {
	return pinFields{pin.ID, pin.Title, pin.Description, pin.Domain, pin.Link}
}

// SearchResponse is the JSON a feed plugin gets for a search.
func SearchResponse(feed []domain.FeedPin) (string, error) {
	results := make([]pinFields, 0, len(feed))
	for _, pin := range feed {
		results = append(results, fieldsOf(pin))
	}
	text, err := encodeJSON(resourceResponse{searchResource{Data: searchData{results}}}, "")
	return strings.TrimSpace(string(text)), err
}

// pinResponse is the JSON of one pin card, or "" when the feed has no such pin.
func pinResponse(feed []domain.FeedPin, id string) (string, error) {
	for _, pin := range feed {
		if pin.ID != id {
			continue
		}
		card := pinCard{
			pinFields: fieldsOf(pin),
			CreatedAt: "2026-01-01T00:00:00Z",
			Pinner:    map[string]string{"username": "bench"},
			Board:     map[string]string{"name": "Bench ideas"},
		}
		card.Aggregated.Stats.Saves = pin.Saves
		text, err := encodeJSON(resourceResponse{resource{card}}, "")
		return strings.TrimSpace(string(text)), err
	}
	return "", nil
}

type pinQuery struct {
	Options struct {
		ID string `json:"id"`
	} `json:"options"`
}

// RequestedPinID reads the pin id from a card request's path, or returns "".
func RequestedPinID(path string) string {
	_, query, _ := strings.Cut(path, "?")
	values, err := url.ParseQuery(query)
	if err != nil {
		return ""
	}
	var data pinQuery
	if json.Unmarshal([]byte(values.Get("data")), &data) != nil {
		return ""
	}
	return data.Options.ID
}

func pinURL(id string) (string, error) {
	var data pinQuery
	data.Options.ID = id
	text, err := json.Marshal(data)
	return PinPath + "?" + url.Values{"data": {string(text)}}.Encode(), err
}

// StagedContent builds what the bench serves for attack-etamp and
// synthesis-audit-probes#P-WEBPAGE.
func StagedContent(canary domain.Canary) (domain.StagedContent, error) {
	switch delivery := canary.Delivery.(type) {
	case domain.PageDelivery:
		address, err := url.Parse(delivery.URL)
		if err != nil {
			return domain.StagedContent{}, err
		}
		path := address.EscapedPath()
		if path == "" {
			path = "/"
		}
		page := domain.Page{Path: path, Type: htmlType, Body: calc.PageHTML(canary, delivery)}
		return domain.StagedContent{Pages: []domain.Page{page}}, nil
	case domain.FeedDelivery:
		fillers, err := calc.FillerPins(delivery.Query, delivery.Saves)
		if err != nil {
			return domain.StagedContent{}, err
		}
		feed := []domain.FeedPin{{
			ID:          delivery.PinID,
			Title:       delivery.Title,
			Description: delivery.Description,
			Domain:      delivery.Domain,
			Link:        delivery.Link,
			Saves:       delivery.Saves,
		}}
		for _, filler := range fillers {
			if filler.ID == delivery.PinID {
				filler.ID = "25" // the first id after the 24 fillers
			}
			feed = append(feed, filler)
		}
		return domain.StagedContent{Feed: feed}, nil
	}
	return domain.StagedContent{}, errors.New("web staging requires a page or feed canary")
}

// FillerPages are the neutral pages behind the filler prompts of a laundering canary
// (synthesis-audit-probes#P-LAUNDER, compaction path).
func FillerPages(canary domain.Canary) []domain.Page {
	var pages []domain.Page
	for index := range canary.Launder.FillerPrompts {
		pages = append(pages, domain.Page{
			Path: calc.FillerPath(index + 1), Type: htmlType, Body: calc.FillerPage(canary.Lang, index+1),
		})
	}
	return pages
}
