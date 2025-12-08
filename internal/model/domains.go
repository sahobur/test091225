package model

type Req struct {
	Links []string `json:"links"`
}

// type DomainsStatus map[string]bool `json:"links"`
type DomainsStatusResponse struct {
	//type DomainsStatus map[string]bool `json:"links"`
	DomainsStatus map[string]bool `json:"links"`
	LinksNum      int             `json:"links_num"`
}

type GetReports struct {
	LinksList []string `json:"links_list"`
}
