package main

import (
	"flag"
	"fmt"
	"go-gin-crud/routes"
)
import _ "go-gin-crud/docs" // swag 文档初始化

func main() {
	//database.InitDB()
	port := flag.String("port", "8080", "server listen port")
	flag.Parse()
	r := routes.SetupRouter()
	addr := fmt.Sprintf(":%s", *port)
	r.Run(addr)
}
