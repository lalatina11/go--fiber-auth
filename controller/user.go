package controller

import (
	"fiber-pg/db/models"
	"fiber-pg/lib"

	"github.com/badoux/checkmail"
	"github.com/gofiber/fiber/v2"

	db2 "fiber-pg/db"
	AuthServices "fiber-pg/services/AuthServices"
)

func RegisterUser(c *fiber.Ctx) error {
	var user models.User

	if err := c.BodyParser(&user); err != nil {
		return c.Status(400).JSON(&lib.JSONResponse{Error: true, Data: nil, Message: "Please Provide body!"})
	}

	if user.Username == "" || len(user.Username) < 3 {
		return c.Status(400).JSON(&lib.JSONResponse{Error: true, Data: nil, Message: "Username are required at least 3 character!"})
	}

	if user.Email == "" {
		return c.Status(400).JSON(&lib.JSONResponse{Error: true, Data: nil, Message: "Please Provide the email!"})
	}

	if err := checkmail.ValidateFormat(user.Email); err != nil {
		return c.Status(400).JSON(&lib.JSONResponse{Error: true, Data: nil, Message: "Please Provide the valid email!"})
	}

	if user.Password == "" || len(user.Password) < 8 {
		return c.Status(400).JSON(&lib.JSONResponse{Error: true, Data: nil, Message: "Password are required at least 8 character!"})
	}

	db := db2.DB()

	err := db.Where("username = ?", user.Username).First(&user).Error

	if err == nil {
		return c.Status(400).JSON(&lib.JSONResponse{Error: true, Data: nil, Message: "username already taken!"})
	}

	err = db.Where("email = ?", user.Email).First(&user).Error

	if err == nil {
		return c.Status(400).JSON(&lib.JSONResponse{Error: true, Data: nil, Message: "email already taken!"})
	}
	hashedPassword, err := AuthServices.HashPassword(user.Password)
	if err != nil {
		return c.Status(400).JSON(&lib.JSONResponse{Error: true, Data: nil, Message: "Failed to hashing password!"})
	}
	user.Password = hashedPassword
	err = db.Create(&user).Error
	if err != nil {
		return c.Status(400).JSON(&lib.JSONResponse{Error: true, Data: nil, Message: err.Error()})
	}

	generateToken := AuthServices.GenerateToken(user.ID)

	if generateToken.Error != nil && generateToken.Token == "" {
		return c.Status(400).JSON(&lib.JSONResponse{Error: true, Data: nil, Message: "Failed to create token"})
	}

	cookie := AuthServices.GenerateCookieUserToken(generateToken.Token)

	c.Cookie(cookie)

	// cookie = c.Cookies()
	return c.Status(200).JSON(&lib.JSONResponse{
		Error: false,
		Data: &lib.AuthResultData{
			User:  user,
			Token: generateToken.Token,
		},
		Message: "Success to register user!",
	})
}

func LoginUser(c *fiber.Ctx) error {
	var body struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(&lib.JSONResponse{
			Error:   true,
			Data:    nil,
			Message: "Please Provide a body",
		})
	}
	if body.Identifier == "" || body.Password == "" {
		return c.Status(400).JSON(&lib.JSONResponse{
			Error:   true,
			Data:    nil,
			Message: "Identifier and Password are Required",
		})
	}
	var user models.User
	db := db2.DB()
	err := db.Where("username = ?", body.Identifier).Or("email = ?", body.Identifier).First(&user).Error
	if err != nil {
		return c.Status(400).JSON(lib.JSONResponse{
			Error:   true,
			Data:    nil,
			Message: "Identifier and Password are Required",
		})
	}

	err = AuthServices.SyncPassword(user.Password, body.Password)
	if err != nil {
		return c.Status(400).JSON(lib.JSONResponse{
			Error:   true,
			Data:    nil,
			Message: "Invalid Password",
		})
	}
	generateToken := AuthServices.GenerateToken(user.ID)
	if generateToken.Error != nil {
		return c.Status(400).JSON(lib.JSONResponse{
			Error:   true,
			Data:    nil,
			Message: "Failed to generate the token",
		})
	}

	cookie := AuthServices.GenerateCookieUserToken(generateToken.Token)
	c.Cookie(cookie)

	return c.Status(200).JSON(&lib.JSONResponse{Error: false, Data: &lib.AuthResultData{
		User:  user,
		Token: generateToken.Token,
	}, Message: "Success to login"})
}

func GetCurrentUser(c *fiber.Ctx) error {
	token := c.Cookies("user_token", "")
	if token == "" {
		return c.Status(400).JSON(lib.JSONResponse{
			Error:   true,
			Data:    nil,
			Message: "Failed to get the cookie token",
		})
	}
	userID, err := AuthServices.ParseToken(token)
	if err != nil {
		return c.Status(400).JSON(lib.JSONResponse{
			Error:   true,
			Data:    nil,
			Message: err.Error(),
		})
	}
	var user models.User
	db := db2.DB()
	err = db.Where("id = ?", userID).First(&user).Error
	if err != nil {
		return c.Status(400).JSON(lib.JSONResponse{
			Error:   true,
			Data:    nil,
			Message: err.Error(),
		})
	}
	return c.Status(200).JSON(lib.JSONResponse{
		Error:   false,
		Data:    user,
		Message: "Success to get user data",
	})
}
