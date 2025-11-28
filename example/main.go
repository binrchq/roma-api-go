package main

import (
	"fmt"
	"log"

	roma "binrc.com/roma/roma-api-go"
)

func main() {
	// 创建客户端
	client := roma.NewRomaApiClient(roma.RomaApiClientOptions{
		APIKey: "your-api-key",
		Host:   "localhost",
		Port:   6999,
		TLS:    false,
	})

	// 创建 Linux 资源
	linuxConfig := &roma.LinuxConfig{
		Hostname:    "test-server",
		Port:        22,
		IPv4Pub:     "192.168.1.100",
		PortActual:  22,
		IPv4Priv:    "10.0.0.100",
		Username:    "root",
		Password:    "password123",
		Description: "测试服务器",
	}

	if err := client.CreateLinux(linuxConfig, "ops", nil); err != nil {
		log.Printf("创建 Linux 资源失败: %v", err)
	} else {
		fmt.Println("创建 Linux 资源成功")
	}

	// 获取所有 Linux 资源
	linuxs, err := client.GetLinuxs()
	if err != nil {
		log.Printf("获取 Linux 资源列表失败: %v", err)
	} else {
		fmt.Printf("找到 %d 个 Linux 资源\n", len(linuxs))
		for _, linux := range linuxs {
			fmt.Printf("  ID: %d, Hostname: %s\n", linux.ID, linux.Hostname)
		}
	}

	// 获取单个 Linux 资源
	if len(linuxs) > 0 {
		linux, err := client.GetLinux(linuxs[0].ID)
		if err != nil {
			log.Printf("获取 Linux 资源失败: %v", err)
		} else {
			fmt.Printf("获取到 Linux 资源: %s\n", linux.Hostname)
		}
	}

	// 更新 Linux 资源
	if len(linuxs) > 0 {
		linuxConfig.ID = linuxs[0].ID
		linuxConfig.Description = "更新后的描述"
		if err := client.UpdateLinux(linuxConfig, "ops", nil); err != nil {
			log.Printf("更新 Linux 资源失败: %v", err)
		} else {
			fmt.Println("更新 Linux 资源成功")
		}
	}

	// 删除 Linux 资源
	if len(linuxs) > 0 {
		if err := client.DelLinux(linuxs[0].ID); err != nil {
			log.Printf("删除 Linux 资源失败: %v", err)
		} else {
			fmt.Println("删除 Linux 资源成功")
		}
	}

	// 创建用户
	userReq := &roma.CreateUserRequest{
		Username: "testuser",
		Name:     "测试用户",
		Nickname: "test",
		Password: "password123",
		Email:    "test@example.com",
		RoleIDs:  []uint64{1},
	}

	user, err := client.CreateUser(userReq)
	if err != nil {
		log.Printf("创建用户失败: %v", err)
	} else {
		fmt.Printf("创建用户成功: %s\n", user.Username)
	}

	// 获取所有用户
	users, err := client.GetUsers()
	if err != nil {
		log.Printf("获取用户列表失败: %v", err)
	} else {
		fmt.Printf("找到 %d 个用户\n", len(users))
		for _, u := range users {
			fmt.Printf("  ID: %d, Username: %s\n", u.ID, u.Username)
		}
	}
}
