package domain

import "encoding/xml"

type Employee struct {
	ID         int    `json:"id" xml:"Id"`
	Name       string `json:"name" xml:"Name"`
	Email      string `json:"email" xml:"Email"`
	Department string `json:"department" xml:"Department"`
	IsActive   bool   `json:"isActive" xml:"IsActive"`
	Documents  []Document `xml:"Documents>Document"`
}

type Document struct {
	ID       int    `xml:"Id"`
	FileName string `xml:"FileName"`
}

type Employees struct {
	XMLName   xml.Name   `xml:"Employees"`
	Employees []Employee `xml:"Employee"`
}