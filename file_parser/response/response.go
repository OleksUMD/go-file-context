package response

type ParserResponse struct {
	FilePath string   `json:"filepath"`
	Lines    [][4]int `json:"lines"`
}
