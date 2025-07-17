package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"io"
	"os"
	"postgresql/connect_database"
	"postgresql/controller/api"
	"time"
)

func main() {
	dsn := "host=192.168.15.10 user=postgres password=postgres dbname=postgres port=25433 sslmode=disable TimeZone=Asia/Shanghai"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != os.Mkdir("./log", 0777) {
		fmt.Println(err)
	}
	logfile, err := os.Create(fmt.Sprintf("./log/gin_%s.log", time.Now().Format("20060102_150405")))
	defer logfile.Close()
	gin.DefaultWriter = io.MultiWriter(logfile, os.Stdout)
	if err != nil {
		fmt.Println("failed to connect database", err)
	}
	err1 := connect_database.Update(db, 812034, "z1", "曾七")
	fmt.Println(err1)
	router := gin.Default()
	router.LoadHTMLGlob("templates/*")
	router.GET("/login", api.GetLogin)
	router.POST("/login", func(c *gin.Context) { api.PostLogin(c, db) })
	router.GET("prompt", api.GetPrompt)
	UserGroup := router.Group("/user", func(c *gin.Context) {})
	{
		UserGroup.GET("/host", api.CheckCache, func(c *gin.Context) { api.GetHost(c, db) })
		UserGroup.GET("/selectCourse", api.CheckCache, func(c *gin.Context) { api.GetSelectCourse(c, db) })
		UserGroup.POST("/selectCourse", func(c *gin.Context) { api.PostSelectCourse(c, db) })
		UserGroup.GET("/administrator", api.CheckCache, func(c *gin.Context) { api.GetAdministrator(c, db) })
		UserGroup.POST("/administrator", func(c *gin.Context) { api.PostAdministrator(c, db) })
		UserGroup.DELETE("/administrator", func(c *gin.Context) { api.DeleteAdministrator(c, db) })
		UserGroup.GET("/administrator/add", api.GetAdministratorAdd)
		UserGroup.POST("/administrator/download", func(c *gin.Context) { api.PostAdministratorDownload(c, db) })
		UserGroup.POST("/administrator/add", func(c *gin.Context) { api.PostAdministratorAdd(c, db) })
		UserGroup.GET("/administrator/change", api.GetAdministratorChange)
		UserGroup.POST("/administrator/change", func(c *gin.Context) { api.PostAdministratorChange(c, db) })
		UserGroup.GET("/dropCourse", api.CheckCache, func(c *gin.Context) { api.GetDropCourse(c, db) })
		UserGroup.DELETE("/dropCourse", func(c *gin.Context) { api.DeleteDropCourse(c, db) })
		UserGroup.POST("/upload", api.UploadFile)
	}
	router.Run() // 监听并在 0.0.0.0:8080 上启动服务
}
