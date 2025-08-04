package main

import (
	"flag"
	"fmt"
	"github.com/spf13/viper"
	"go-gin-crud/pkg/redis"
	"go-gin-crud/routes"
	"log"
)
import _ "go-gin-crud/docs" // swag 文档初始化

func initConfig() {
	//viper.AddConfigPath("./conf") // 配置文件路径
	//viper.SetConfigName("app")    // 不含扩展名
	//viper.SetConfigType("yml")
	viper.SetConfigFile("conf/app.yml")

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatalf("读取配置文件失败: %v", err)
	}
}

func main() {
	//database.InitDB()
	initConfig()
	redis.InitRedis()
	port := flag.String("port", "8080", "server listen port")
	flag.Parse()
	r := routes.SetupRouter()
	addr := fmt.Sprintf(":%s", *port)
	r.Run(addr)
}
