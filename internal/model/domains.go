package model

type Req struct {
	Links []string `json:"links"`
}

type DomainsStatus map[string]bool
type DomainsStatusResponse struct {
	DomainsStatus `json:"domains"`
	LinksNum      int `json:"links_num"`
}
