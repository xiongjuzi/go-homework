package main

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type User struct {
	gorm.Model
	Name    string
	Age     int
	Address string
	PostNum int    `gorm:"default:0"`
	Status  string `gorm:"size:16;not null"`  // 订单状态，普通索引，非空（PENDING/PAID/CANCELLED）
	Posts   []Post `gorm:"foreignkey:UserId"` // 用户的帖子
}

// 文章。帖子
type Post struct {
	gorm.Model
	Title    string
	Content  string
	UserId   uint      `gorm:"index;not null"`
	Status   string    `gorm:"size:16;not null"`  // 帖子状态，普通索引，非空（PENDING/PAID/CANCELLED/uncomment）
	Comments []Comment `gorm:"foreignkey:PostId"` // 帖子的评论
}

// 评论
type Comment struct {
	gorm.Model
	Content string
	PostId  uint `gorm:"index;not null"`
}

// 在文章创建时自动更新用户的文章数量统计字段
func (a *Post) AfterCreate(tx *gorm.DB) error {
	//更新用户文章数量统计
	tx.Model(&User{}).Where("id = ?", a.UserId).Update("post_num", gorm.Expr("post_num + ?", 1))
	return nil
}

// 在评论删除时检查文章的评论数量，如果评论数量为0，则更新文章的评论状态为“无评论
func (comm *Comment) AfterDelete(tx *gorm.DB) error {
	tx.Model(&Post{}).Where("id = ?", comm.PostId).Update("status", "uncomment")
	return nil
}

func initmysqlData() *gorm.DB {
	dns := "root:123456@tcp(localhost:3307)/test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dns), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil || db == nil {
		panic(err)
		panic("failed to connect database")

	}
	return db
}
func main() {
	db := initmysqlData()
	// 迁移 schema
	if err := db.AutoMigrate(&User{}, &Post{}, &Comment{}); err != nil {
		panic(err)
	}

	/*u := User{
		Name:    "Alice",
		Address: "alice@example.com",
		// Has Many: Orders association (nested with Has Many OrderItems)
		Posts: []Post{
			{
				Title:   "ORDER-20241001-001",
				Content: "PAID",
				// Has Many: OrderItems within Order
				Comments: []Comment{
					{Content: "This is comment 1 for post 1"},
					{Content: "This is comment 2 for post 1"},
				},
			},
			{
				Title:   "ORDER-20241002-002",
				Content: "PENDING",
				Comments: []Comment{
					{Content: "This is comment 1 for post 2"},
					{Content: "This is comment 2 for post 2"},
				},
			},
		},
	}*/

	/*if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&u).Error; err != nil {
		//t.Fatalf("create alice: %v", err)
	}*/

	/*var result User
	// Preload Profile: Load the user's profile (Has One)
	// Preload Orders: Load all orders for the user (Has Many)
	if err := db.Preload("Posts").Preload("Posts.Comments").
		First(&result, "id = ?", 10).Error; err != nil {
	}

	fmt.Printf("%v\n", result)
	db.Preload("Comments").Joins("Posts").
		First(&result, "id = ?", 10)*/
	/*	var post01 Post
		// select post_id , count(*) from comments  group by post_id  order by count(*) desc limit 10
		//select * from posts p where p.id = post_id

		// 子查询：评论数最多的 post_id
		subQuery := db.Table("comments").
			Select("post_id").
			Group("post_id").
			Order("count(*) DESC").
			Limit(1)

		// 外层：posts WHERE id = (子查询)
		err := db.Where("id = (?)", subQuery).First(&post01).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				fmt.Println("没有评论或没有匹配的 post")
				return
			}
			panic(err)
		}*/

}
