package model

import (
	"fmt"

	"github.com/jinzhu/gorm"
)

type User struct {
	gorm.Model
	UserID    int        `gorm:"primaryKey;autoIncrement"`
	FirstName string     `gorm:"size:100;not null"`
	LastName  string     `gorm:"size:100;not null"`
	IsAdmin   bool       `gorm:"default:false"`
	IsActive  bool       `gorm:"default:true"`
	Contacts  []*Contact `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
}

var (
	users  []*User
	userId = 2
)

func newUser(firstName, lastName string, isAdmin bool) *User {
	u := &User{
		UserID:    userId,
		FirstName: firstName,
		LastName:  lastName,
		IsAdmin:   isAdmin,
		IsActive:  true,
		Contacts:  []*Contact{},
	}
	users = append(users, u)
	userId++
	fmt.Printf("Created User: %s %s | IsAdmin: %v | ID: %d\n", firstName, lastName, isAdmin, u.UserID)
	return u
}

func NewAdmin(firstName, lastName string) *User {
	return newUser(firstName, lastName, true)
}

func (u *User) NewStaff(firstName, lastName string) *User {
	if !u.checkIsAdminAndIsActive() {
		return nil
	}
	return newUser(firstName, lastName, false)
}

func (u *User) checkIsAdminAndIsActive() bool {
	if !u.IsAdmin {
		fmt.Println("Only Admin can perform this operation.")
		return false
	}
	if !u.IsActive {
		fmt.Println("Inactive Admin cannot perform this operation.")
		return false
	}
	return true
}

func (u *User) checkIsStaffAndIsActive() bool {
	if u.IsAdmin {
		fmt.Println("Only Staff can perform this operation.")
		return false
	}
	if !u.IsActive {
		fmt.Println("Inactive Staff cannot perform this operation.")
		return false
	}
	return true
}

func (u *User) GetUserById(id int) *User {
	if !u.checkIsAdminAndIsActive() {
		return nil
	}
	for _, usr := range users {
		if usr.UserID == id && usr.IsActive {
			fmt.Println("Fetched User ID:", id)
			return usr
		}
	}
	fmt.Println("User not found with ID:", id)
	return nil
}

func (u *User) GetAllUsers() []*User {
	if !u.checkIsAdminAndIsActive() {
		return nil
	}
	return users
}

func GetUsersList() []*User {
	return users
}

func (u *User) UpdateFirstName(target *User, firstName string) {
	if !u.checkIsAdminAndIsActive() {
		fmt.Println("Unauthorized: Only Admin can update first name")
		return
	}
	target.FirstName = firstName
	fmt.Println("Updated FirstName for User ID:", target.UserID)
}

func (u *User) UpdateLastName(target *User, lastName string) {
	if !u.checkIsAdminAndIsActive() {
		return
	}
	target.LastName = lastName
	fmt.Println("Updated LastName for User ID:", target.UserID)
}

func (u *User) UpdateIsAdmin(target *User, isAdmin bool) {
	if !u.checkIsAdminAndIsActive() {
		fmt.Println("Unauthorized: Only Admin can update role")
		return
	}
	target.IsAdmin = isAdmin
	fmt.Println("Updated IsAdmin for User ID:", target.UserID, "to", isAdmin)
}

func (u *User) UpdateIsActive(target *User, isActive bool) {
	if !u.checkIsAdminAndIsActive() {
		return
	}
	target.IsActive = isActive
	fmt.Println("Updated IsActive for User ID:", target.UserID, "to", isActive)
}

func (u *User) UpdateUser(target *User, firstName, lastName *string, isAdmin, isActive *bool) {
	if !u.checkIsAdminAndIsActive() {
		return
	}
	if firstName != nil {
		u.UpdateFirstName(target, *firstName)
	}
	if lastName != nil {
		u.UpdateLastName(target, *lastName)
	}
	if isAdmin != nil {
		u.UpdateIsAdmin(target, *isAdmin)
	}
	if isActive != nil {
		u.UpdateIsActive(target, *isActive)
	}
}

func (u *User) DeleteUser(target *User) {
	if !u.checkIsAdminAndIsActive() {
		return
	}
	target.IsActive = false
	fmt.Println("Deleted user ID:", target.UserID)
}

func (u *User) CreateContact(fName, lName string) *Contact {
	if !u.checkIsStaffAndIsActive() {
		return nil
	}
	cID := len(u.Contacts) + 1
	newContact := NewContact(fName, lName)
	u.Contacts = append(u.Contacts, newContact)
	fmt.Println("Created contact", fName, lName, "ID:", cID)
	return newContact

}

func (u *User) GetContactById(contactId int) *Contact {
	if !u.checkIsStaffAndIsActive() {
		return nil
	}
	for _, c := range u.Contacts {
		if c.ContactID == contactId && c.IsActive {
			fmt.Println("Found contact ID:", contactId)
			return c
		}
	}
	fmt.Println("Contact not found with ID:", contactId)
	return nil
}

func (u *User) GetAllContacts() []*Contact {
	if !u.checkIsStaffAndIsActive() {
		return nil
	}
	return u.Contacts
}

func (u *User) UpdateContact(contactId int, param string, value interface{}) {
	c := u.GetContactById(contactId)
	if c != nil {
		c.UpdateContact(param, value)
	}
}

func (u *User) DeleteContact(contactId int) {
	c := u.GetContactById(contactId)
	if c != nil {
		c.DeleteContact()
	}
}

func (u *User) CreateContactDetail(contactId int, ctype, cvalue string) *ContactDetail {
	c := u.GetContactById(contactId)
	if c != nil {
		return c.CreateContactDetail(ctype, cvalue)
	}
	return nil
}

func (u *User) UpdateContactDetail(contactId, detailId int, param string, value interface{}) *ContactDetail {
	c := u.GetContactById(contactId)
	if c != nil {
		return c.UpdateContactDetail(detailId, param, value)
	}
	return nil
}

func (u *User) DeleteContactDetail(contactId, detailId int) bool {
	c := u.GetContactById(contactId)
	if c != nil {
		return c.DeleteContactDetail(detailId)
	}
	return false
}

func (u *User) GetAllContactDetails(contactId int) []*ContactDetail {
	c := u.GetContactById(contactId)
	if c != nil {
		return c.ContactDetails
	}
	return nil
}

func (u *User) GetContactDetailById(contactId, detailId int) *ContactDetail {
	c := u.GetContactById(contactId)
	if c != nil {
		for _, detail := range c.ContactDetails {
			if detail.ContactDetailsID == detailId {
				return detail
			}
		}
	}
	return nil
}

func (u *User) IsStaff() bool {
	return !u.IsAdmin
}
