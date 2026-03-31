package entity

// Answer represents LLM generated answer
// swagger:model Answer
type Answer struct {
    Answer string `json:"answer"`
}

// DataResponse wraps any data in "data" field
// swagger:model DataResponse
type DataResponse struct {
    Data interface{} `json:"data"`
}
