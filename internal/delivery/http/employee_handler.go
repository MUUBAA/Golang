package http

import (
	"os"

	"encoding/xml"

	"github.com/burakorkmez/react_go_tutorial/config"
	"github.com/burakorkmez/react_go_tutorial/internal/domain"
	"github.com/burakorkmez/react_go_tutorial/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type EmployeeHandler struct {
	Usecase *usecase.EmployeeUsecase
}

// CreateEmployee godoc
// @Summary Create Employee
// @Description Create employee
// @Tags Employees
// @Accept json
// @Produce json
// @Param employee body domain.Employee true "Employee"
// @Success 200 {object} map[string]interface{}
// @Security BearerAuth
// @Router /employees [post]
func CreateEmployee(c *fiber.Ctx) error {

	employee := new(domain.Employee)

	if err := c.BodyParser(employee); err != nil {
		return err
	}

	query := "INSERT INTO dbo.Employees1 (Name,Email,Department,FileName) VALUES (@p1,@p2,@p3,@p4)"

	_, err := config.DB.Exec(query, employee.Name, employee.Email, employee.Department, "")

	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Employee created successfully",
	})
}


// GetEmployees godoc
// @Summary Get Employees
// @Tags Employees
// @Produce json
// @Success 200 {array} domain.Employee
// @Security BearerAuth
// @Router /employees [get]
func GetEmployees(c *fiber.Ctx) error {

	rows, err := config.DB.Query("SELECT Id,Name,Email,Department,IsActive FROM dbo.Employees1")

	if err != nil {
		return err
	}

	var employees []domain.Employee

	for rows.Next() {

		var emp domain.Employee

		rows.Scan(&emp.ID, &emp.Name, &emp.Email, &emp.Department, &emp.IsActive)

		employees = append(employees, emp)
	}

	return c.JSON(employees)
}


// UpdateEmployee godoc
// @Summary Update Employee
// @Description Update employee
// @Tags Employees
// @Accept json
// @Produce json
// @Param id path int true "Employee ID"
// @Param employee body domain.Employee true "Employee Data"
// @Success 200 {object} map[string]interface{}
// @Security BearerAuth
// @Router /employees/{id} [put]
func UpdateEmployee(c *fiber.Ctx) error {

	id := c.Params("id")

	employee := new(domain.Employee)

	if err := c.BodyParser(employee); err != nil {
		return err
	}

	query := "UPDATE dbo.Employees1 SET Name=@p1, Email=@p2, Department=@p3 WHERE Id=@p4"

	_, err := config.DB.Exec(query, employee.Name, employee.Email, employee.Department, id)

	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Employee updated",
	})
}


// DeleteEmployee godoc
// @Summary Delete Employee
// @Description Soft delete employee
// @Tags Employees
// @Param id path int true "Employee ID"
// @Success 200 {object} map[string]interface{}
// @Security BearerAuth
// @Router /employees/{id} [delete]
func DeleteEmployee(c *fiber.Ctx) error {

	id := c.Params("id")

	query := "UPDATE dbo.Employees1 SET IsActive=false WHERE Id=@p1"

	_, err := config.DB.Exec(query, id)

	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Employee deleted (inactive)",
	})
}


// UploadFile godoc
// @Summary Upload File
// @Description Upload file
// @Tags Files
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Upload File"
// @Success 200 {object} map[string]interface{}
// @Security BearerAuth
// @Router /upload [post]
func UploadFile(c *fiber.Ctx) error {

	file, err := c.FormFile("file")
	if err != nil {
		return err
	}

	os.MkdirAll("./uploads", os.ModePerm)

	err = c.SaveFile(file, "./uploads/"+file.Filename)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "File uploaded",
	})
}


// DownloadFile godoc
// @Summary Download File
// @Description Download file
// @Tags Files
// @Produce octet-stream
// @Param filename path string true "File name"
// @Success 200 {file} file
// @Security BearerAuth
// @Router /download/{filename} [get]
func DownloadFile(c *fiber.Ctx) error {

	filename := c.Params("filename")

	return c.Download("./uploads/" + filename)
}


// ViewFile godoc
// @Summary View File
// @Description View file
// @Tags Files
// @Produce octet-stream
// @Param filename path string true "File name"
// @Success 200 {file} file
// @Security BearerAuth
// @Router /view/{filename} [get]
func ViewFile(c *fiber.Ctx) error {

	filename := c.Params("filename")

	return c.SendFile("./uploads/" + filename)
}

// GetEmployeesXML godoc
// @Summary Get Employees XML
// @Description Get Employees in XML format
// @Tags Employees
// @Produce xml
// @Success 200 {string} string
// @Router /employees/xml [get]
// GetEmployeesXML godoc
// @Summary Get Employees XML
// @Tags Employees
// @Produce xml
// @Security BearerAuth
// @Router /employees/xml [get]
func (h *EmployeeHandler) GetEmployeesXML(c *fiber.Ctx) error {

	employees, err := h.Usecase.GetEmployeesXML()

	if err != nil {
		return err
	}

	xmlData := domain.Employees{
		Employees: employees,
	}

	output, err := xml.MarshalIndent(xmlData, "", "  ")

	if err != nil {
		return err
	}

	c.Set("Content-Type", "application/xml")
	return c.Send(output)
}