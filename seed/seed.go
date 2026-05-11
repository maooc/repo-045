package seed

import (
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"mvp-bi-report/config"
	"mvp-bi-report/models"
)

func RunSeed() {
	seedUsers()
	seedTemplates()
	seedSubscriptions()
}

func hashPassword(password string) string {
	bytes, _ := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes)
}

func seedUsers() {
	var count int64
	config.DB.Model(&models.User{}).Count(&count)
	if count > 0 {
		fmt.Println("Users already seeded, skipping...")
		return
	}

	users := []models.User{
		{
			Username: "admin",
			Password: hashPassword("admin123"),
			Email:    "admin@restaurant.com",
			Role:     models.RoleAdmin,
			Region:   "总部",
		},
		{
			Username: "analyst1",
			Password: hashPassword("analyst123"),
			Email:    "analyst1@restaurant.com",
			Role:     models.RoleAnalyst,
			Region:   "数据部",
		},
		{
			Username: "analyst2",
			Password: hashPassword("analyst123"),
			Email:    "analyst2@restaurant.com",
			Role:     models.RoleAnalyst,
			Region:   "数据部",
		},
		{
			Username: "manager_north",
			Password: hashPassword("manager123"),
			Email:    "manager.north@restaurant.com",
			Role:     models.RoleManager,
			Region:   "华北区",
		},
		{
			Username: "manager_east",
			Password: hashPassword("manager123"),
			Email:    "manager.east@restaurant.com",
			Role:     models.RoleManager,
			Region:   "华东区",
		},
		{
			Username: "manager_south",
			Password: hashPassword("manager123"),
			Email:    "manager.south@restaurant.com",
			Role:     models.RoleManager,
			Region:   "华南区",
		},
	}

	for _, user := range users {
		if err := config.DB.Create(&user).Error; err != nil {
			log.Printf("Failed to create user %s: %v", user.Username, err)
		}
	}

	fmt.Println("Users seeded successfully")
}

func seedTemplates() {
	var count int64
	config.DB.Model(&models.ReportTemplate{}).Count(&count)
	if count > 0 {
		fmt.Println("Templates already seeded, skipping...")
		return
	}

	templates := []models.ReportTemplate{
		{
			Name:        "每日销售日报",
			Description: "全国各区域每日销售汇总报表，包含销售额、订单数、客单价等核心指标",
			Type:        "daily_sales",
			Config:      `{"metrics": ["total_sales", "total_orders", "average_order"], "dimensions": ["region", "store"]}`,
		},
		{
			Name:        "门店销售排行",
			Description: "各门店销售业绩排行榜，用于区域经理了解门店运营情况",
			Type:        "store_ranking",
			Config:      `{"metrics": ["sales", "orders"], "sort_by": "sales", "limit": 10}`,
		},
		{
			Name:        "品类销售分析",
			Description: "各品类销售占比分析报告，帮助了解产品结构",
			Type:        "category_analysis",
			Config:      `{"metrics": ["sales_amount", "sales_ratio"], "group_by": "category"}`,
		},
	}

	for _, tpl := range templates {
		if err := config.DB.Create(&tpl).Error; err != nil {
			log.Printf("Failed to create template %s: %v", tpl.Name, err)
		}
	}

	fmt.Println("Templates seeded successfully")
}

func seedSubscriptions() {
	var count int64
	config.DB.Model(&models.ReportSubscription{}).Count(&count)
	if count > 0 {
		fmt.Println("Subscriptions already seeded, skipping...")
		return
	}

	var analyst models.User
	if err := config.DB.Where("username = ?", "analyst1").First(&analyst).Error; err != nil {
		log.Printf("Failed to find analyst: %v", err)
		return
	}

	var template models.ReportTemplate
	if err := config.DB.Where("type = ?", "daily_sales").First(&template).Error; err != nil {
		log.Printf("Failed to find template: %v", err)
		return
	}

	var managers []models.User
	if err := config.DB.Where("role = ?", models.RoleManager).Find(&managers).Error; err != nil {
		log.Printf("Failed to find managers: %v", err)
		return
	}

	for _, manager := range managers {
		subscription := models.ReportSubscription{
			UserID:         analyst.ID,
			TemplateID:     template.ID,
			ManagerID:      manager.ID,
			Name:           manager.Region + "每日销售日报",
			Status:         models.StatusActive,
			CronExpression: "0 8 * * *",
			ReportType:     "daily_sales",
			EmailSubject:   "【" + manager.Region + "】销售日报",
			Parameters:     `{"region": "` + manager.Region + `"}`,
		}

		if err := config.DB.Create(&subscription).Error; err != nil {
			log.Printf("Failed to create subscription for %s: %v", manager.Region, err)
		}
	}

	fmt.Println("Subscriptions seeded successfully")
}
