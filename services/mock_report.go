package services

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type MockReportService struct{}

func NewMockReportService() *MockReportService {
	return &MockReportService{}
}

type SalesSummary struct {
	ReportDate    string  `json:"report_date"`
	Region        string  `json:"region"`
	TotalStores   int     `json:"total_stores"`
	TotalSales    float64 `json:"total_sales"`
	AverageOrder  float64 `json:"average_order"`
	TotalOrders   int     `json:"total_orders"`
	TopStores     []Store `json:"top_stores"`
	CategorySales map[string]float64 `json:"category_sales"`
}

type Store struct {
	StoreID   string  `json:"store_id"`
	StoreName string  `json:"store_name"`
	Sales     float64 `json:"sales"`
}

func (s *MockReportService) GenerateDailySalesReport(region string, reportDate time.Time, subscriptionID uuid.UUID) (string, error) {
	summary := SalesSummary{
		ReportDate:   reportDate.Format("2006-01-02"),
		Region:       region,
		TotalStores:  15,
		TotalSales:   285670.50,
		AverageOrder: 45.80,
		TotalOrders:  6237,
		TopStores: []Store{
			{StoreID: "S001", StoreName: "北京王府井店", Sales: 32500.00},
			{StoreID: "S002", StoreName: "北京国贸店", Sales: 28900.00},
			{StoreID: "S003", StoreName: "上海陆家嘴店", Sales: 26800.00},
			{StoreID: "S004", StoreName: "广州天河店", Sales: 24500.00},
			{StoreID: "S005", StoreName: "深圳南山店", Sales: 22100.00},
		},
		CategorySales: map[string]float64{
			"中式正餐": 85600.50,
			"西式快餐": 72300.00,
			"饮品甜点": 68900.00,
			"特色小吃": 58870.00,
		},
	}

	if region != "全国" {
		summary.Region = region
		summary.TotalStores = 5
		summary.TotalSales = 125670.50
		summary.TotalOrders = 2745
	}

	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal report data: %w", err)
	}

	return string(data), nil
}
