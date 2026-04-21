package dto

// DataResponse wraps any data in "data" field
// swagger:model DataResponse
type DataResponse struct {
	Data interface{} `json:"data"`
}
