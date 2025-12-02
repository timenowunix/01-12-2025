package dto

type CreateLinksRequest struct {
	Links []string `json:"links"`
}

type CreateLinksResponse struct {
	Links    map[string]string `json:"links"`
	LinksNum int               `json:"links_num"`
}

type ReportRequest struct {
	LinksList []int `json:"links_list"`
}
