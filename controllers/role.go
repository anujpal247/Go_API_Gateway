package controllers

import (
	"AuthInGo/dto"
	"AuthInGo/services"
	"AuthInGo/utils"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type RoleController struct {
	roleService services.RoleService
}

func NewRoleController(roleService services.RoleService) *RoleController {
	return &RoleController{
		roleService: roleService,
	}
}

func (c *RoleController) CreateRole(w http.ResponseWriter, r *http.Request) {

	payload := r.Context().Value("payload").(dto.CreateRoleRequestDTO)
	role, err := c.roleService.CreateRole(&payload)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error creating role", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Role created successfully", role)
}

func (c *RoleController) GetRoleById(w http.ResponseWriter, r *http.Request) {
	roleId := chi.URLParam(r, "id") // Extract the role ID from the URL	params
	fmt.Println("roleId received: ", roleId)
	if roleId == "" {
		roleId = r.Context().Value("roleId").(string)
	}

	if roleId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Role Id is required", fmt.Errorf("role id missing"))
		return
	}

	fmt.Println("roleId from context or query: ", roleId)
	role, err := c.roleService.GetRoleById(roleId)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error fetching role", err)
		return
	}

	fmt.Println("Role fetched successfully: ", role)
	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Role fetched successfully", role)
}

func (c *RoleController) GetRoleByName(w http.ResponseWriter, r *http.Request) {
	roleName := r.URL.Query().Get("name")
	if roleName == "" {
		roleName = r.Context().Value("roleName").(string)
	}

	if roleName == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Role Name is required", fmt.Errorf("role name missing"))
		return
	}

	fmt.Println("roleName from context or query: ", roleName)
	role, err := c.roleService.GetRoleByName(roleName)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error fetching role", err)
		return
	}

	fmt.Println("Role fetched successfully: ", role)
	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Role fetched successfully", role)
}

func (c *RoleController) GetAllRole(w http.ResponseWriter, r *http.Request) {
	roles, err := c.roleService.GetAllRole()
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error fetching roles", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Roles fetched successfully", roles)
}

func (c *RoleController) DeleteRoleById(w http.ResponseWriter, r *http.Request) {
	roleId := chi.URLParam(r, "id") // Extract the role ID from the URL
	fmt.Println("roleId received: ", roleId)
	if roleId == "" {
		roleId = r.Context().Value("roleId").(string)
	}

	if roleId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Role Id is required", fmt.Errorf("role id missing"))
		return
	}

	fmt.Println("roleId from context or query: ", roleId)
	err := c.roleService.DeleteRoleById(roleId)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error deleting role", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Role deleted successfully", nil)
}

func (c *RoleController) UpdateRoleById(w http.ResponseWriter, r *http.Request) {
	roleId := chi.URLParam(r, "id") // Extract the role ID from the URL
	if roleId == "" {
		roleId = r.Context().Value("roleId").(string)
	}

	if roleId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Role Id is required", fmt.Errorf("role id missing"))
		return
	}

	payload := r.Context().Value("payload").(dto.UpdateRoleRequestDTO)
	role, err := c.roleService.UpdateRoleById(roleId, &payload)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error updating role", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Role updated successfully", role)
}
