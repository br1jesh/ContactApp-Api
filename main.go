package main

import (
	"contactapi/controller"
	"contactapi/db"
	middleware "contactapi/middleWare"

	"contactapi/model"
	"contactapi/utils"
	"fmt"
	"log"

	"net/http"
	"os"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

func main() {
	db.Init()
	defer db.DB.Close()
	db.DB.AutoMigrate(&model.User{}, &model.Register{}, &model.Contact{}, &model.ContactDetail{})

	controller.SetDatabase(db.DB)

	var existingUser model.User
	if err := db.DB.Where("user_id = ?", 1).First(&existingUser).Error; err != nil {
		admin1 := model.User{
			UserID:    1,
			FirstName: "Brijesh",
			LastName:  "Mavani",
			IsAdmin:   true,
			IsActive:  true,
		}
		if err := db.DB.Create(&admin1).Error; err != nil {
			fmt.Println(" Failed to create initial admin user:", err)
		} else {
			fmt.Println(" Initial Admin user created:", admin1)
		}
	} else {
		fmt.Println(" Admin already exists:", existingUser.FirstName)
	}

	var existingReg model.Register
	if err := db.DB.Where("user_id = ?", 1).First(&existingReg).Error; err != nil {
		hashedPass, err := utils.HashPassword("admin123")
		if err != nil {
			fmt.Println(" Failed to hash password:", err)
			return
		}

		admin := model.Register{
			UserID:   1,
			UserName: "Brijesh",
			Password: hashedPass,
			Email:    "brijesh@example.com",
		}

		if err := db.DB.Create(&admin).Error; err != nil {
			fmt.Println(" Failed to register initial admin:", err)
		} else {
			fmt.Println(" Initial admin registered with username:", admin.UserName)
		}
	}

	headersOk := handlers.AllowCredentials()
	originsOk := handlers.AllowedOrigins([]string{os.Getenv("ORIGIN_ALLOWED")})
	methodsOk := handlers.AllowedMethods([]string{"GET", "DELETE", "HEAD", "POST", "PUT", "OPTIONS"})

	router := mux.NewRouter().StrictSlash(true)

	router.HandleFunc("/login", controller.Login).Methods("POST")
	router.HandleFunc("/register", controller.Register).Methods("POST")

	adminRouter := router.PathPrefix("/admin").Subrouter()
	adminRouter.Use(middleware.MiddlewareAdmin)
	adminRouter.HandleFunc("/getUsers", controller.GetUsers).Methods("GET")
	adminRouter.HandleFunc("/getUser/{id}", controller.GetUserByID).Methods("GET")
	adminRouter.HandleFunc("/createUser", controller.CreateUser).Methods("POST")
	adminRouter.HandleFunc("/updateUserRole/{id}", controller.UpdateUserRoleByID).Methods("PUT")
	adminRouter.HandleFunc("/updateUser/{id}", controller.UpdateUserByID).Methods("PUT")
	adminRouter.HandleFunc("/deleteUser/{id}", controller.DeleteUserByID).Methods("DELETE")

	staffRouter := router.PathPrefix("/staff/{staffId}").Subrouter()
	staffRouter.Use(middleware.MiddlewareStaff)
	staffRouter.HandleFunc("/getContacts", controller.GetContacts).Methods("GET")
	staffRouter.HandleFunc("/getContact/{contactId}", controller.GetContactByID).Methods("GET")
	staffRouter.HandleFunc("/createContact", controller.CreateContact).Methods("POST")
	staffRouter.HandleFunc("/updateContact/{contactId}", controller.UpdateContactByID).Methods("PUT")
	staffRouter.HandleFunc("/deleteContact/{contactId}", controller.DeleteContactByID).Methods("DELETE")

	contactDetailRouter := router.PathPrefix("/staff/{staffId}/contact/{contactId}").Subrouter()
	contactDetailRouter.Use(middleware.MiddlewareStaff)

	contactDetailRouter.HandleFunc("/createContactDetail", controller.CreateContactDetail).Methods("POST")
	contactDetailRouter.HandleFunc("/getAllContactDetails", controller.GetAllContactDetails).Methods("GET")
	contactDetailRouter.HandleFunc("/getContactDetailById/{contactDetailId}", controller.GetContactDetailById).Methods("GET")
	contactDetailRouter.HandleFunc("/updateContactDetail/{contactDetailId}", controller.UpdateContactDetail).Methods("PUT")
	contactDetailRouter.HandleFunc("/deleteContactDetail/{contactDetailId}", controller.DeleteContactDetail).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":5002", handlers.CORS(originsOk, headersOk, methodsOk)(router)))
}
