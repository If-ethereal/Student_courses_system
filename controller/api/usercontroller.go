package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"os"
	"path/filepath"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
	"math/rand"
	"net/http"
	"postgresql/connect_database"
	"postgresql/redis"
	"strconv"
	"strings"
)

func GetLogin(c *gin.Context) {
	host := c.GetHeader("User-Agent")
	err := redis.UnloadUserName(host)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("请求头")
	fmt.Println(host)
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Login",
	})
}

func PostLogin(c *gin.Context, db *gorm.DB) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	usernam, _ := strconv.Atoi(username)
	if connect_database.CheckPassword(db, uint(usernam), password) {
		erra := redis.AddLoginUserNumbers(username)
		fmt.Println(erra)
		host := c.GetHeader("User-Agent")
		fmt.Println(host)
		err := redis.LoadUserName(host, username)
		if err != nil {
			fmt.Println(err)
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"success": true,
			"message": "登录成功",
		})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户名和密码有问题",
		})
	}

}
func GetHost(c *gin.Context, db *gorm.DB) {
	host := c.GetHeader("User-Agent")
	fmt.Println(host)
	username, err := redis.GetUserName(host)
	if err != nil {
		fmt.Println(err)
	}
	usernam, _ := strconv.Atoi(username)
	fmt.Println(username)
	var user []connect_database.User
	user, _ = connect_database.Find(db, uint(usernam), "", "")
	erra := db.Preload("Courses").Find(&user[0])
	fmt.Println(erra)
	fmt.Println("ohyes")
	//fmt.Println(user[0].Courses[0].Name)
	fmt.Println("ohno")
	var tempCourses string
	for _, course := range user[0].Courses {
		tempCourses = tempCourses + course.Name + " "
	}
	if tempCourses == "" {
		tempCourses = "未选择任何课程"
	}
	c.HTML(http.StatusOK, "host.html", gin.H{
		"username":    username,
		"name":        user[0].Name,
		"account":     user[0].Account,
		"create_time": user[0].CreatedAt,
		"update_time": user[0].UpdatedAt,
		"courses":     tempCourses, //[0].Name,
	})

}

func GetSelectCourse(c *gin.Context, db *gorm.DB) {
	var err error
	host := c.GetHeader("User-Agent")
	username, _ := redis.GetUserName(host)
	fmt.Println("redis又有了")
	fmt.Println(username)
	usernam, _ := strconv.Atoi(username)
	fmt.Println(username)
	var user []connect_database.User
	user, _ = connect_database.Find(db, uint(usernam), "", "")
	var courses []connect_database.Course
	courses, err = user[0].FindNoConnect(db)
	fmt.Println(err)
	c.HTML(http.StatusOK, "selectCourse.html", gin.H{
		"username": user[0].Name,
		"account":  user[0].Account,
		"courses":  courses, //[0].Name,
	})

}

func PostSelectCourse(c *gin.Context, db *gorm.DB) {
	var err error
	host := c.GetHeader("User-Agent")
	username, err := redis.GetUserName(host)
	usernam, _ := strconv.Atoi(username)
	fmt.Println("ohbu")
	fmt.Println(username)
	fmt.Println(usernam)
	var user []connect_database.User
	user, _ = connect_database.Find(db, uint(usernam), "", "")
	falcode := c.PostFormArray("selectedCourses")
	fmt.Println("falc")
	fmt.Println(falcode)
	for _, tempcour := range falcode {
		code, _ := strconv.Atoi(tempcour)
		_, err = connect_database.Course{Code: code}.ConnectStudent(db, user[0])
	}
	//code, err := strconv.Atoi(falcode)
	//fmt.Println(err)
	//_, err = connect_database.Course{Code: code}.ConnectStudent(db, user[0])
	//fmt.Println(err)
	if err != nil {
		c.JSON(200, gin.H{
			"success": false,
		})
	} else {
		c.JSON(200, gin.H{
			"success": true,
		})
	}
}

func CheckCache(c *gin.Context) {
	host := c.GetHeader("User-Agent")
	_, err := redis.GetUserName(host)
	if err != nil {
		fmt.Println(err)
		c.Redirect(http.StatusFound, "/prompt")
	}

}

func GetAdministrator(c *gin.Context, db *gorm.DB) {

	host := c.GetHeader("User-Agent")
	fmt.Println(host)
	username := "950342"
	accountsstr := c.Query("account")
	account := strings.Split(strings.Trim(accountsstr, "[]"), ",")
	//usernam, _ := strconv.Atoi(username)
	fmt.Println(username)
	var user []connect_database.User
	if accountsstr == "[]" {
		user, _ = connect_database.Find(db, 114514, "", "")
	} else if accountsstr == "" {
		user, _ = connect_database.Find(db, 0, "", "")
	} else {
		user, _ = connect_database.Findmore(db, account)
	}

	fmt.Println(user)
	c.HTML(http.StatusOK, "administrator.html", gin.H{
		"users":        user,
		"LoginNumbers": redis.GetLoginUserNumbers(),
	})

}

func PostAdministrator(c *gin.Context, db *gorm.DB) {
	//username := c.PostForm("username")
	name := c.PostForm("name")
	var user []connect_database.User
	user, _ = connect_database.Find(db, 0, "", name)
	var accounts []uint
	var accountsstr string
	// 1. 初始化切片（假设user是已知的切片）
	accounts = make([]uint, len(user))
	// 2. 收集所有账户号并生成带引号的字符串
	quotedAccounts := make([]string, len(user))
	for i, tempuser := range user {
		accounts[i] = tempuser.Account
		quotedAccounts[i] = `"` + strconv.FormatUint(uint64(tempuser.Account), 10) + `"`
	}
	// 3. 组合成最终的JSON数组格式字符串
	accountsstr = "[" + strings.Join(quotedAccounts, ",") + "]"

	fmt.Println(user)
	c.JSON(200, gin.H{
		"success":  true,
		"Accounts": accountsstr,
	})
}

func PostAdministratorDownload(c *gin.Context, db *gorm.DB) {
	fmt.Println("ohno")
	accountsstr := c.PostForm("Accounts")
	fmt.Println(accountsstr)
	accounts := strings.Split(strings.Trim(accountsstr, "[]"), ",")
	fmt.Println("ohyeah")
	fmt.Println(accounts)
	var user []connect_database.User
	user, err := connect_database.Findmore(db, accounts)
	fmt.Println("传输成功")
	f := excelize.NewFile()
	// 2. 直接写入数据（无样式）
	for i, user := range user {
		// 表头（仅第一次写入）
		if i == 0 {
			f.SetCellValue("Sheet1", "A1", "用户名")
			f.SetCellValue("Sheet1", "B1", "姓名")
			f.SetCellValue("Sheet1", "C1", "密码")
			f.SetCellValue("Sheet1", "D1", "账号ID")
			f.SetCellValue("Sheet1", "E1", "创建时间")
			f.SetCellValue("Sheet1", "F1", "更新时间")
		}

		// 数据行
		f.SetCellValue("Sheet1", fmt.Sprintf("A%d", i+2), user.Account)
		f.SetCellValue("Sheet1", fmt.Sprintf("B%d", i+2), user.Name)
		f.SetCellValue("Sheet1", fmt.Sprintf("C%d", i+2), user.Password)
		f.SetCellValue("Sheet1", fmt.Sprintf("D%d", i+2), user.ID)
		f.SetCellValue("Sheet1", fmt.Sprintf("E%d", i+2), user.CreatedAt)
		f.SetCellValue("Sheet1", fmt.Sprintf("F%d", i+2), user.UpdatedAt)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		c.String(500, "创建缓冲流失败: "+err.Error())
		return
	}

	savePath := filepath.Join("SaveFile", fmt.Sprintf("用户选取数据_%s.xlsx", time.Now().Format("20060102_150405")))

	if err := os.WriteFile(savePath, buf.Bytes(), 0644); err != nil {
		fmt.Printf("保存文件到本地失败: %v\n", err)
		// 不返回错误，继续提供下载
	} else {
		fmt.Printf("文件已保存到本地: %s\n", savePath)
	}

	c.Header("Content-Disposition", "attachment; filename=user_data.xlsx")
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Data(200, "application/octet-stream", buf.Bytes())
}

func DeleteAdministrator(c *gin.Context, db *gorm.DB) {
	accountsstr := c.PostForm("Accounts")
	accounts := strings.Split(strings.Trim(accountsstr, "[]"), ",")
	fmt.Println(accounts)
	var user []connect_database.User
	err := connect_database.Delete(db, accounts)
	fmt.Println(user)
	fmt.Println(err)
	c.JSON(200, gin.H{
		"success": true,
	})
}

func GetAdministratorAdd(c *gin.Context) {
	c.HTML(http.StatusOK, "add.html", gin.H{
		"title": "add",
	})
}

func PostAdministratorAdd(c *gin.Context, db *gorm.DB) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	account := uint(rand.Intn(900000) + 100000)
	_, err := connect_database.Add(db, account, password, username)
	if err == nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "添加成功",
			"account": account,
		})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "姓名和密码有问题",
		})
	}
}

func GetAdministratorChange(c *gin.Context) {
	c.HTML(http.StatusOK, "change.html", gin.H{
		"title":       "change",
		"accountsstr": c.Query("account"),
	})
}

func PostAdministratorChange(c *gin.Context, db *gorm.DB) {
	accountsstr := c.Query("account")
	//fmt.Println(accountsstr)
	accountStr := strings.Trim(accountsstr, `[]"`)
	accounts := []string{accountStr}
	//fmt.Println(accounts)
	username := c.PostForm("username")
	password := c.PostForm("password")
	account, _ := strconv.Atoi(accounts[0])
	println("abc")
	println(accountsstr)
	println(accounts)
	println(account)
	err := connect_database.Update(db, uint(account), password, username)
	if err == nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "更新成功",
		})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "姓名和密码有问题",
		})
	}
}

func GetPrompt(c *gin.Context) {
	c.HTML(http.StatusOK, "prompt.html", gin.H{})
}

func GetDropCourse(c *gin.Context, db *gorm.DB) {
	var err error
	host := c.GetHeader("User-Agent")
	username, err := redis.GetUserName(host)
	if err != nil {
		fmt.Println(err)
		c.Redirect(http.StatusFound, "/prompt")
	}
	usernam, _ := strconv.Atoi(username)
	fmt.Println(username)
	var user []connect_database.User
	user, _ = connect_database.Find(db, uint(usernam), "", "")
	fmt.Println(user)
	_, err = user[0].FindOwn(db)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(err)
	c.HTML(http.StatusOK, "dropClass.html", gin.H{
		"username": user[0].Name,
		"account":  user[0].Account,
		"courses":  user[0].Courses, //[0].Name,
	})

}

func DeleteDropCourse(c *gin.Context, db *gorm.DB) {
	var err error
	host := c.GetHeader("User-Agent")
	username, err := redis.GetUserName(host)
	if err != nil {
		fmt.Println(err)
	}
	usernam, _ := strconv.Atoi(username)
	fmt.Println("ohbu")
	fmt.Println(username)
	fmt.Println(usernam)
	var user []connect_database.User
	user, _ = connect_database.Find(db, uint(usernam), "", "")
	falcode := c.PostFormArray("selectedCourses")
	fmt.Println("falc")
	fmt.Println(falcode)
	for _, tempcour := range falcode {
		code, _ := strconv.Atoi(tempcour)
		_, err = connect_database.Course{Code: code}.DeleteConnect(db, user[0])
	}
	//code, err := strconv.Atoi(falcode)
	//fmt.Println(err)
	//_, err = connect_database.Course{Code: code}.ConnectStudent(db, user[0])
	//fmt.Println(err)
	if err != nil {
		c.JSON(200, gin.H{
			"success": false,
		})
	} else {
		c.JSON(200, gin.H{
			"success": true,
		})
	}
}

func UploadFile(c *gin.Context) {
	File, err := c.FormFile("f1")
	if err != nil {
		c.JSON(200, gin.H{
			"success": false,
		})
		return
	}
	dst := fmt.Sprintf("./SaveFile/%s", File.Filename)
	err = c.SaveUploadedFile(File, dst)
	c.JSON(200, gin.H{
		"success": true,
	})
	return
}

func sendExcelFile(c *gin.Context, filePath string) {
	// 设置响应头（与 Flask send_file 参数对应）
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(filePath)))
	c.Header("Content-Transfer-Encoding", "binary")

	// 等效于 as_attachment=True
	c.File(filePath) // 自动处理文件流和关闭
}
