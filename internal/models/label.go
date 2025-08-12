package models

type LabelUpdate struct {
	UUID  string `json:"uuid"`
	Label string `json:"label"`
}

// type SearchResult struct {
// 	Images []ImageGridElement `json:"images"`
// 	Count  int                `json:"count"`
// }

type ImageGridElement struct {
	UUID          string `json:"uuid"`
	Url           string `json:"url"`
	Zone          string `json:"zone"`
	Split         string `json:"split"`
	Supercategory string `json:"supercategory"`
}

type SearchQuery struct {
	Zones           []string `json:"zones"`
	Splits          []string `json:"splits"`
	Supercategories []string `json:"supercategories"`
	Offset          int      `json:"offset"`
}