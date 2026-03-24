package handlers

import (
	"encoding/json"
	"net/http"

	"auth-system/config"
	"auth-system/models"
	"auth-system/utils"
)

func Register(w http.ResponseWriter, r *http.Request) {

	var user models.User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		utils.ErrorResponse(w, 400, "Invalid request")
		return
	}

	hashedPassword, _ := utils.HashPassword(user.Password)

	err = config.DB.QueryRow(
		"INSERT INTO users (name,email,password) VALUES ($1,$2,$3) RETURNING id",
		user.Name,
		user.Email,
		hashedPassword,
	).Scan(&user.ID)

	if err != nil {
		utils.ErrorResponse(w, 500, err.Error())
		return
	}

	utils.JSONResponse(w, 201, map[string]string{
		"message": "User registered successfully",
	})
}

func Login(w http.ResponseWriter, r *http.Request) {

	var req models.User

	json.NewDecoder(r.Body).Decode(&req)

	var user models.User

	err := config.DB.QueryRow(
		"SELECT id,name,email,password FROM users WHERE email=$1",
		req.Email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Password)

	if err != nil {
		utils.ErrorResponse(w, 401, "Invalid email")
		return
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		utils.ErrorResponse(w, 401, "Invalid password")
		return
	}

	token, _ := utils.GenerateToken(user.Email)

	utils.JSONResponse(w, 200, map[string]string{
		"token": token,
	})
}

func Profile(w http.ResponseWriter, r *http.Request) {

	utils.JSONResponse(w, 200, map[string]string{
		"message": "Protected profile route",
	})
}
