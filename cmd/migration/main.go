package main

import (
	"fmt"
	"log"

	"github.com/Wexyuan/rapid-go/internal/model"
	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	"github.com/Wexyuan/rapid-go/pkg/infra/db"
	"github.com/Wexyuan/rapid-go/pkg/infra/logger"
	"github.com/Wexyuan/rapid-go/pkg/util/password"
	"gorm.io/gorm"
)

func main() {
	// 初始化配置
	newConfig, err := config.NewConfig()
	if err != nil {
		log.Fatalf("初始化配置失败: %v", err)
	}

	// 初始化日志
	newLogger, err := logger.NewLogger(newConfig)
	if err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}

	// 初始化数据库
	newDB, err := db.NewDB(newConfig, newLogger)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	// 执行迁移
	if err := runMigrations(newDB); err != nil {
		log.Fatalf("执行数据库迁移失败: %v", err)
	}

	// 初始化用户
	if err := initUsers(newDB); err != nil {
		log.Fatalf("初始化用户失败: %v", err)
	}

	fmt.Println("数据库迁移和用户初始化完成!")
}

// runMigrations 执行数据库迁移
func runMigrations(db *db.DB) error {
	fmt.Println("开始执行数据库迁移...")

	// 自动迁移所有模型
	err := db.AutoMigrate(
		&model.User{},
	)

	if err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	fmt.Println("数据库迁移完成!")
	return nil
}

// initUsers 初始化管理员和测试用户
func initUsers(db *db.DB) error {
	fmt.Println("开始初始化用户...")

	// 检查管理员用户是否已存在
	var adminUser model.User
	result := db.Where("email = ?", "admin@rapid-go.com").First(&adminUser)

	switch result.Error {
	case nil:
		fmt.Println("管理员用户已存在，跳过创建")
	case gorm.ErrRecordNotFound:
		// 创建管理员用户
		adminPassword, err := password.HashPassword("admin123456")
		if err != nil {
			return fmt.Errorf("生成管理员密码哈希失败: %w", err)
		}

		adminUser = model.User{
			Email:    "admin@rapid-go.com",
			Password: adminPassword,
			NickName: "系统管理员",
			Status:   model.UserStatusNormal,
			Role:     model.UserRoleAdmin,
		}

		if err := db.Create(&adminUser).Error; err != nil {
			return fmt.Errorf("创建管理员用户失败: %w", err)
		}

		fmt.Println("管理员用户创建成功 (邮箱: admin@rapid-go.com, 密码: admin123456)")
	default:
		return fmt.Errorf("查询管理员用户失败: %w", result.Error)
	}

	// 检查测试用户是否已存在
	var testUser model.User
	result = db.Where("email = ?", "user@rapid-go.com").First(&testUser)

	switch result.Error {
	case nil:
		fmt.Println("测试用户已存在，跳过创建")
	case gorm.ErrRecordNotFound:
		// 创建测试用户
		testPassword, err := password.HashPassword("123456")
		if err != nil {
			return fmt.Errorf("生成测试用户密码哈希失败: %w", err)
		}

		testUser = model.User{
			Email:    "user@rapid-go.com",
			Password: testPassword,
			NickName: "测试用户",
			Status:   model.UserStatusNormal,
			Role:     model.UserRoleUser,
		}

		if err := db.Create(&testUser).Error; err != nil {
			return fmt.Errorf("创建测试用户失败: %w", err)
		}

		fmt.Println("测试用户创建成功 (邮箱: user@rapid-go.com, 密码: 123456)")
	default:
		return fmt.Errorf("查询测试用户失败: %w", result.Error)
	}

	fmt.Println("\n=== 用户信息 ===")
	fmt.Printf("管理员邮箱: %s\n", adminUser.Email)
	fmt.Printf("管理员密码: admin123456\n")
	fmt.Printf("\n测试用户邮箱: %s\n", testUser.Email)
	fmt.Printf("测试密码: 123456\n")

	fmt.Println("\n用户初始化完成!")
	return nil
}
