package domain

// Voucher represents a UniFi hotspot voucher.
type Voucher struct {
	ID         string `json:"_id"         table:"id"`
	Code       string `json:"code"        table:"code"`
	Quota      int    `json:"quota"       table:"quota"`
	Duration   int    `json:"duration"    table:"duration"`
	CreateTime int64  `json:"create_time" table:"created"`
	Note       string `json:"note"        table:"note"`
}
