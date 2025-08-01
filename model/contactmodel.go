package model

import (
	"fmt"

	"github.com/jinzhu/gorm"
)

var (
	contactID = 1
)

type Contact struct {
	gorm.Model
	ContactID      int              `gorm:"primaryKey;autoIncrement"`
	UserID         int              `gorm:"not null"`
	FName          string           `gorm:"size:100;not null"`
	LName          string           `gorm:"size:100;not null"`
	IsActive       bool             `gorm:"default:true"`
	ContactDetails []*ContactDetail `gorm:"foreignKey:ContactID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
}

func NewContact(fName, lName string) *Contact {
	c := &Contact{
		ContactID:      contactID,
		FName:          fName,
		LName:          lName,
		IsActive:       true,
		ContactDetails: []*ContactDetail{},
	}
	//contactID++
	fmt.Println("Created Contact:", fName, lName, "(ID:", c.ContactID, ")")
	return c
}

func (c *Contact) UpdateContact(param string, value interface{}) {
	if !c.IsActive {
		fmt.Println("Contact is inactive; update skipped.")
		return
	}
	switch param {
	case "FName":
		c.updateFirstName(value)
	case "LName":
		c.updateLastName(value)
	case "IsActive":
		c.updateIsActiveStatus(value)
	default:
		fmt.Println("Unknown parameter:", param)
	}
}

func (c *Contact) updateFirstName(value interface{}) {
	if str, ok := value.(string); ok && str != "" {
		c.FName = str
		fmt.Println("First name updated successfully.")
	} else {
		fmt.Println("updateFirstName: invalid string")
	}
}

func (c *Contact) updateLastName(value interface{}) {
	if str, ok := value.(string); ok && str != "" {
		c.LName = str
		fmt.Println("Last name updated successfully.")
	} else {
		fmt.Println("updateLastName: invalid string")
	}
}

func (c *Contact) updateIsActiveStatus(value interface{}) {
	if status, ok := value.(bool); ok {
		c.IsActive = status
		fmt.Println("IsActive status changed to:", status)
	} else {
		fmt.Println("updateIsActiveStatus: invalid bool")
	}
}

func (c *Contact) DeleteContact() {
	c.IsActive = false
	fmt.Println("Contact", c.FName, c.LName, "(ID:", c.ContactID, ") has been soft deleted (IsActive=false).")
}

func (c *Contact) CreateContactDetail(typeName, value string) *ContactDetail {
	if !c.IsActive {
		fmt.Println("Inactive contact.")
		return nil
	}
	detail := NewContactDetail(typeName, value)
	c.ContactDetails = append(c.ContactDetails, detail)
	fmt.Println("Contact detail added successfully:", typeName, "-", value)
	return detail
}

func (c *Contact) ReadAllContactDetails() {
	if len(c.ContactDetails) == 0 {
		fmt.Println("No contact details found.")
		return
	}
	for _, detail := range c.ContactDetails {
		fmt.Printf("ID: %d, Type: %s, Value: %s\n", detail.ContactDetailsID, detail.Type, detail.Value)
	}
}

func (c *Contact) ReadContactDetailByID(id int) *ContactDetail {
	for _, detail := range c.ContactDetails {
		if detail.ContactDetailsID == id {
			fmt.Printf("Found ContactDetail: ID=%d, Type=%s, Value=%s\n", detail.ContactDetailsID, detail.Type, detail.Value)
			return detail
		}
	}
	fmt.Println("Contact detail not found :", id)
	return nil
}

func (c *Contact) UpdateContactDetail(id int, param string, value interface{}) *ContactDetail {
	detail := c.ReadContactDetailByID(id)
	if detail != nil {
		detail.UpdateContact(param, value)
		return detail
	}
	return nil
}

func (c *Contact) DeleteContactDetail(id int) bool {
	index := -1
	for i, detail := range c.ContactDetails {
		if detail.ContactDetailsID == id {
			index = i
			break
		}
	}
	if index != -1 {
		c.ContactDetails = append(c.ContactDetails[:index], c.ContactDetails[index+1:]...)
		fmt.Println("ContactDetail ID", id, "has been deleted.")
		return true
	}
	fmt.Println("Contact detail not found for deletion:", id)
	return false
}
