package dto

// ResponseData wraps any data in "data" field
// swagger:model ResponseData
type ResponseData struct {
	Data interface{} `json:"data"`
}
