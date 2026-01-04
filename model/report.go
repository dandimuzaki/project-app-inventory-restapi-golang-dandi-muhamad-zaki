package model

type Report struct {
	TotalItem    int     `json:"total_item"`
	TotalStock   int     `json:"total_stock"`
	TotalSold    int     `json:"total_sold"`
	TotalRevenue float64 `json:"total_revenue"`
}