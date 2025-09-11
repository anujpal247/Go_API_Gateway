package controllers

import (
	"AuthInGo/dto"
	"AuthInGo/services"
	"AuthInGo/utils"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type PermissionController struct {
	permissionService services.PermissionService
}

func NewPermissionController(permissionService services.PermissionService) *PermissionController {
	return &PermissionController{
		permissionService: permissionService,
	}
}

func (p *PermissionController) GetAllPermission(w http.ResponseWriter, r *http.Request) {
	permissions, err := p.permissionService.GetAllPermission()
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error fetching permissions", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Permissions fetched successfully", permissions)
}

func (p *PermissionController) GetPermissionById(w http.ResponseWriter, r *http.Request) {
	permissionId := chi.URLParam(r, "id") // Extract the permission ID from the UR

	fmt.Println("permissionId received: ", permissionId)

	if permissionId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Permission Id is required", fmt.Errorf("permission id missing"))
		return
	}

	fmt.Println("permissionId from context or query: ", permissionId)
	permission, err := p.permissionService.GetPermissionById(permissionId)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error fetching permission", err)
		return
	}

	fmt.Println("Permission fetched successfully: ", permission)
	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Permission fetched successfully", permission)
}

func (p *PermissionController) GetPermissionByName(w http.ResponseWriter, r *http.Request) {
	permissionName := r.URL.Query().Get("name")
	if permissionName == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Permission Name is required", fmt.Errorf("permission name missing"))
		return
	}

	fmt.Println("permissionName from context or query: ", permissionName)
	permission, err := p.permissionService.GetPermissionByName(permissionName)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error fetching permission", err)
		return
	}

	fmt.Println("Permission fetched successfully: ", permission)
	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Permission fetched successfully", permission)
}

func (p *PermissionController) DeletePermissionById(w http.ResponseWriter, r *http.Request) {
	permissionId := chi.URLParam(r, "id") // Extract the permission ID from the UR
	if permissionId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Permission Id is required", fmt.Errorf("permission id missing"))
		return
	}

	fmt.Println("permissionId from context or query: ", permissionId)
	err := p.permissionService.DeletePermissionById(permissionId)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error deleting permission", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Permission deleted successfully", nil)
}

func (p *PermissionController) CreatePermission(w http.ResponseWriter, r *http.Request) {
	payload := r.Context().Value("payload").(dto.CreatePermissionRequestDTO)
	permission, err := p.permissionService.CreatePermission(&payload)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error creating permission", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Permission created successfully", permission)
}

func (p *PermissionController) UpdatePermission(w http.ResponseWriter, r *http.Request) {
	permissionId := chi.URLParam(r, "id") // Extract the permission ID from the URL
	if permissionId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Permission Id is required", fmt.Errorf("permission id missing"))
		return
	}

	payload := r.Context().Value("payload").(dto.UpdatePermissionRequestDTO)
	permission, err := p.permissionService.UpdatePermission(permissionId, &payload)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Error updating permission", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Permission updated successfully", permission)
}
