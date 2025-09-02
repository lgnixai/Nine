package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"context"

	"github.com/llamacto/llama-gin-kit/app/rss"
	"github.com/llamacto/llama-gin-kit/config"
	"github.com/llamacto/llama-gin-kit/pkg/database"
	"github.com/llamacto/llama-gin-kit/pkg/storage"
)

func main() {
	toolName := flag.String("tool", "", "Tool to run (generate-url, check-file, seed-rss, fetch-rss)")
	flag.Parse()

	switch *toolName {
	case "generate-url":
		GeneratePresignedURL()
	case "check-file":
		CheckR2File()
	case "seed-rss":
		SeedRSS()
	case "fetch-rss":
		FetchRSS()
	default:
		fmt.Printf("Unknown tool: %s\n", *toolName)
		fmt.Println("Available tools: generate-url, check-file, seed-rss, fetch-rss")
		os.Exit(1)
	}
}

// GeneratePresignedURL 生成预签名URL
func GeneratePresignedURL() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	r2Client := storage.NewR2Client(cfg)
	url, err := r2Client.GeneratePresignedURL("test.txt", "text/plain")
	if err != nil {
		log.Fatalf("Failed to generate presigned URL: %v", err)
	}

	fmt.Printf("Presigned URL: %s\n", url)
}

// CheckR2File 检查R2文件是否存在
func CheckR2File() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	r2Client := storage.NewR2Client(cfg)
	exists, err := r2Client.FileExists("test.txt")
	if err != nil {
		log.Fatalf("Failed to check file: %v", err)
	}

	fmt.Printf("File exists: %v\n", exists)
}

// SeedRSS 将一批常用华人 RSS 订阅源写入数据库
func SeedRSS() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.InitDB(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to init db: %v", err)
	}

	repo := rss.NewRepository(db)

	feeds := []rss.Feed{
		{Name: "阮一峰的网络日志", URL: "https://www.ruanyifeng.com/blog/atom.xml", SiteURL: "https://www.ruanyifeng.com/blog/", Description: "技术与互联网笔记"},
		{Name: "少数派", URL: "https://sspai.com/feed", SiteURL: "https://sspai.com", Description: "高效工作与品质生活"},
		{Name: "V2EX 最热", URL: "https://www.v2ex.com/index.xml", SiteURL: "https://www.v2ex.com", Description: "创意工作者社区"},
		{Name: "湾区日报", URL: "https://wanqu.co/feed/", SiteURL: "https://wanqu.co", Description: "科技商业精选"},
		{Name: "酷壳 – CoolShell", URL: "https://coolshell.cn/feed", SiteURL: "https://coolshell.cn", Description: "陈皓的技术博客"},
		{Name: "Phodal", URL: "https://www.phodal.com/blog/atom.xml", SiteURL: "https://www.phodal.com", Description: "软件与设计"},
		{Name: "ReadHub", URL: "https://readhub.cn/rss", SiteURL: "https://readhub.cn", Description: "科技资讯聚合"},
		{Name: "InfoQ 中文", URL: "https://www.infoq.cn/feed", SiteURL: "https://www.infoq.cn", Description: "面向架构师的高质量内容"},
	}

	inserted := 0
	for _, f := range feeds {
		if err := repo.CreateFeed(&f); err != nil {
			log.Printf("skip %s: %v", f.URL, err)
			continue
		}
		inserted++
	}

	log.Printf("Seeded %d RSS feeds", inserted)
}

// FetchRSS 抓取所有启用的订阅源
func FetchRSS() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.InitDB(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to init db: %v", err)
	}

	repo := rss.NewRepository(db)
	svc := rss.NewService(repo)
	res, err := svc.FetchAll(context.Background())
	if err != nil {
		log.Fatalf("Fetch error: %v", err)
	}
	fmt.Printf("Fetch result: %+v\n", res)
}
