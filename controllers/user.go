package controllers

import (
	"AuthInGo/dto"
	"AuthInGo/services"
	"AuthInGo/utils"
	"fmt"
	"net/http"
)

type UserController struct {
	userService services.UserService
}

func NewUserController(_userService services.UserService) *UserController {
	return &UserController{
		userService: _userService,
	}
}

func (u *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	payload := r.Context().Value("payload").(dto.CreateUserRequestDTO)
	user, err := u.userService.CreateUser(&payload)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error creating user", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "User created successfully", user)
}

func (u *UserController) LoginUser(w http.ResponseWriter, r *http.Request) {
	payload := r.Context().Value("payload").(dto.LoginUserRequestDTO)

	token, err := u.userService.LoginUser(&payload)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error logging in user", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "User logged in successfully", token)
}

func (u *UserController) GetUserById(w http.ResponseWriter, r *http.Request) {
	userId := r.URL.Query().Get("id")
	if userId == "" {
		userId = r.Context().Value("userId").(string)
	}

	fmt.Println("userId from context or query: ", userId)

	if userId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "User Id is required", fmt.Errorf("user id missing"))
		return
	}

	user, err := u.userService.GetUserById(userId)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error fetching user", err)
		return
	}

	fmt.Println("User fetched successfully: ", user)
	utils.WriteJsonSuccessResponse(w, http.StatusOK, "User fetched successfully", user)
}

func (u *UserController) GetAllUser(w http.ResponseWriter, r *http.Request) {
	users, err := u.userService.GetAllUser()
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error fetching users", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Users fetched successfully", users)
}

func (u *UserController) DeleteUserById(w http.ResponseWriter, r *http.Request) {
	userId := r.URL.Query().Get("id")
	if userId == "" {
		userId = r.Context().Value("userId").(string)
	}

	if userId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "User Id is required", fmt.Errorf("user id missing"))
		return
	}

	fmt.Println("userId from context or query: ", userId)
	err := u.userService.DeleteUserById(userId)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error deleting user", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "User deleted successfully", nil)
}
