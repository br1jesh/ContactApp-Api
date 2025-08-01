package db

import (
	"log"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var DB *gorm.DB

func Init() {
	var err error
	DB, err = gorm.Open("mysql", "root:m@v@n1br1jesh@/ContactApp?charset=utf8&parseTime=True&loc=Local")
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

}
