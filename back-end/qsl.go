package main

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jinzhu/gorm"

	"github.com/chengshusss/sql-log/back-end/db"
	"github.com/chengshusss/sql-log/back-end/model"
)

// GetQSLRecords returns all QSL records for the authenticated user
func GetQSLRecords(c *fiber.Ctx) error {
	// Get user ID from context
	userID := c.Locals("user_id").(uint)

	// Fetch QSL records
	var records []model.QSLRecord
	if err := db.GetDB().Where("user_id = ?", userID).Find(&records).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch records"})
	}

	return c.Status(fiber.StatusOK).JSON(records)
}

// CreateQSLRecord creates a new QSL record for the authenticated user
func CreateQSLRecord(c *fiber.Ctx) error {
	// Get user ID from context
	userID := c.Locals("user_id").(uint)

	// Parse request body
	type CreateRequest struct {
		CallSign    string    `json:"call_sign"`
		Date        time.Time `json:"date"`
		Frequency   float64   `json:"frequency"`
		Mode        string    `json:"mode"`
		RSTSent     string    `json:"rst_sent"`
		RSTReceived string    `json:"rst_received"`
		Notes       string    `json:"notes"`
	}

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Create new QSL record
	record := model.QSLRecord{
		UserID:      userID,
		CallSign:    req.CallSign,
		Date:        req.Date,
		Frequency:   req.Frequency,
		Mode:        req.Mode,
		RSTSent:     req.RSTSent,
		RSTReceived: req.RSTReceived,
		Notes:       req.Notes,
	}

	if err := db.GetDB().Create(&record).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create record"})
	}

	return c.Status(fiber.StatusCreated).JSON(record)
}

// UpdateQSLRecord updates an existing QSL record
func UpdateQSLRecord(c *fiber.Ctx) error {
	// Get user ID from context
	userID := c.Locals("user_id").(uint)

	// Parse record ID
	id := c.Params("id")

	// Find existing QSL record
	var record model.QSLRecord
	if err := db.GetDB().Where("id = ? AND user_id = ?", id, userID).First(&record).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Record not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch record"})
	}

	// Parse request body
	type UpdateRequest struct {
		CallSign    string    `json:"call_sign"`
		Date        time.Time `json:"date"`
		Frequency   float64   `json:"frequency"`
		Mode        string    `json:"mode"`
		RSTSent     string    `json:"rst_sent"`
		RSTReceived string    `json:"rst_received"`
		Notes       string    `json:"notes"`
	}

	var req UpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Update record
	db.GetDB().Model(&record).Updates(model.QSLRecord{
		CallSign:    req.CallSign,
		Date:        req.Date,
		Frequency:   req.Frequency,
		Mode:        req.Mode,
		RSTSent:     req.RSTSent,
		RSTReceived: req.RSTReceived,
		Notes:       req.Notes,
	})

	return c.Status(fiber.StatusOK).JSON(record)
}

// DeleteQSLRecord deletes an existing QSL record
func DeleteQSLRecord(c *fiber.Ctx) error {
	// Get user ID from context
	userID := c.Locals("user_id").(uint)

	// Parse record ID
	id := c.Params("id")

	// Delete QSL record
	if err := db.GetDB().Where("id = ? AND user_id = ?", id, userID).Delete(&model.QSLRecord{}).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete record"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Record deleted successfully"})
}
