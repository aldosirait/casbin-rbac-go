package handlers

import (
	"article-rbac/models"
	"article-rbac/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	Service *services.RoleService
}

func NewRoleHandler(service *services.RoleService) *RoleHandler {
	return &RoleHandler{Service: service}
}

// CreateRole godoc
// @Summary Create a new role
// @Description Create a new role with permissions and assign to users
// @Tags roles
// @Accept json
// @Produce json
// @Param role body models.Role true "Role information"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /roles [post]
func (h *RoleHandler) CreateRole(c *gin.Context) {
	var role models.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.CreateRole(&role); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Role created successfully",
		"data":    role,
	})
}

// UpdateRole godoc
// @Summary Update an existing role
// @Description Update role permissions and user assignments
// @Tags roles
// @Accept json
// @Produce json
// @Param name path string true "Role name"
// @Param role body models.Role true "Updated role information"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /roles/{name} [put]
func (h *RoleHandler) UpdateRole(c *gin.Context) {
	roleName := c.Param("name")

	var updates models.Role
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.UpdateRole(roleName, &updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Role updated successfully",
		"data":    updates,
	})
}

// GetRole godoc
// @Summary Get role details
// @Description Get role with its permissions and assigned users
// @Tags roles
// @Produce json
// @Param name path string true "Role name"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /roles/{name} [get]
func (h *RoleHandler) GetRole(c *gin.Context) {
	roleName := c.Param("name")

	role, err := h.Service.GetRole(roleName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": role})
}

// GetAllRoles godoc
// @Summary Get all roles
// @Description Get all roles with their permissions and assigned users
// @Tags roles
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /roles [get]
func (h *RoleHandler) GetAllRoles(c *gin.Context) {
	roles, err := h.Service.GetAllRoles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": roles})
}

// DeleteRole godoc
// @Summary Delete a role
// @Description Delete a role and remove it from all users
// @Tags roles
// @Produce json
// @Param name path string true "Role name"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /roles/{name} [delete]
func (h *RoleHandler) DeleteRole(c *gin.Context) {
	roleName := c.Param("name")

	if err := h.Service.DeleteRole(roleName); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role deleted successfully"})
}
