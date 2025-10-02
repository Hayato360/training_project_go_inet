package controllers

import (
	"training_project/database"
	m "training_project/models"

	"github.com/gofiber/fiber/v2"
)

func AddUser(c *fiber.Ctx) error {
	db := database.DBConn
	var user m.User

	if err := c.BodyParser(&user); err != nil {
		return c.Status(503).SendString(err.Error())
	}

	if err := db.Create(&user).Error; err != nil {
		return c.Status(503).SendString(err.Error())
	}

	return c.Status(201).JSON(user)
}

func GetUsers(c *fiber.Ctx) error {
	db := database.DBConn
	var users []m.User
	if err := db.Find(&users).Error; err != nil {
		return c.Status(503).SendString(err.Error())
	}
	return c.Status(200).JSON(users)
}

func SearchUsers(c *fiber.Ctx) error {
	db := database.DBConn
	var users []m.User
	
	// รับค่า search จาก query parameter
	searchTerm := c.Query("search")
	
	if searchTerm == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Search parameter is required",
		})
	}
	
	// ค้นหาในฟิลด์ employee_id, name, lastname
	// ใช้ OR condition เพื่อค้นหาในทั้ง 3 ฟิลด์
	if err := db.Where("employee_id = ? OR name LIKE ? OR lastname LIKE ?", 
		searchTerm, "%"+searchTerm+"%", "%"+searchTerm+"%").Find(&users).Error; err != nil {
		return c.Status(503).SendString(err.Error())
	}
	
	return c.Status(200).JSON(fiber.Map{
		"search_term": searchTerm,
		"count":       len(users),
		"data":        users,
	})
}

func GetUser(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DBConn
	var user m.User
	if err := db.First(&user, id).Error; err != nil {
		return c.Status(503).SendString(err.Error())
	}
	return c.Status(200).JSON(user)
}

func UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DBConn
	var user m.User
	if err := db.First(&user, id).Error; err != nil {
		return c.Status(503).SendString(err.Error())
	}
	if err := c.BodyParser(&user); err != nil {
		return c.Status(503).SendString(err.Error())
	}

	db.Where("id = ?", id).Updates(&user)
	return c.Status(200).JSON(user)
}

func DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DBConn
	var user m.User
	if err := db.First(&user, id).Error; err != nil {
		return c.Status(503).SendString(err.Error())
	}
	if err := db.Delete(&user).Error; err != nil {
		return c.Status(503).SendString(err.Error())
	}
	return c.Status(200).JSON(user)
}

func BulkAddUsers(c *fiber.Ctx) error {
	db := database.DBConn
	var users []m.User

	if err := c.BodyParser(&users); err != nil {
		return c.Status(503).SendString(err.Error())
	}

	if len(users) == 0 {
		return c.Status(400).JSON(fiber.Map{
			"error": "No users provided",
		})
	}

	// Use CreateInBatches for better performance with large datasets
	if err := db.CreateInBatches(&users, 100).Error; err != nil {
		return c.Status(503).SendString(err.Error())
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "Users created successfully",
		"count":   len(users),
		"users":   users,
	})
}

func UserProcessed(c *fiber.Ctx) error {
	db := database.DBConn
	var users []m.User

	db.Find(&users)

	var dataResult []m.UserRes
	sumGenZ := 0
	sumGenY := 0
	sumGenX := 0
	sumBabyBoomer := 0
	sumGI := 0
	sumUnknown := 0

	for _, u := range users {
		genStr := ""
		if u.Age < 24 && u.Age >= 0 {
			genStr = "Gen Z"
			sumGenZ++
		} else if u.Age >= 24 && u.Age <= 41 {
			genStr = "Gen Y"
			sumGenY++
		} else if u.Age >= 42 && u.Age <= 56 {
			genStr = "Gen X"
			sumGenX++
		} else if u.Age >= 57 && u.Age <= 75 {
			genStr = "Baby Boomer"
			sumBabyBoomer++
		} else if u.Age > 75 {
			genStr = "G.I. Generation"
			sumGI++
		} else {
			genStr = "No generation provided"
			sumUnknown++
		}

		r := m.UserRes{
			Employee_id: u.Employee_id,
			Name:        u.Name,
			Lastname:    u.Lastname,
			Age:         u.Age,
			Generation:  genStr,
		}
		dataResult = append(dataResult, r)
	}

	return c.Status(200).JSON(fiber.Map{
		"count":      len(users),
		"data":       dataResult,
		"sum_z":      sumGenZ,
		"sum_y":      sumGenY,
		"sum_x":      sumGenX,
		"sum_boomer": sumBabyBoomer,
		"sum_gi":     sumGI,
		"unknown":    sumUnknown,
	})
}
