package services

import (
	"article-rbac/models"
	"errors"
	"fmt"
	"strings"

	"github.com/casbin/casbin/v2"
	"gorm.io/gorm"
)

type RoleService struct {
	DB       *gorm.DB
	Enforcer *casbin.Enforcer
}

func NewRoleService(db *gorm.DB, enforcer *casbin.Enforcer) *RoleService {
	return &RoleService{
		DB:       db,
		Enforcer: enforcer,
	}
}

// CreateRole creates a new role with permissions and assigns users
func (s *RoleService) CreateRole(role *models.Role) error {
	// Check if role already exists
	existingPolicies, err := s.Enforcer.GetFilteredPolicy(0, role.Name)
	if err != nil {
		return fmt.Errorf("failed to check existing role: %w", err)
	}

	if len(existingPolicies) > 0 {
		return errors.New("role already exists")
	}

	// Add permissions for the role
	for _, permission := range role.Permissions {
		parts := strings.Split(permission, ":")
		if len(parts) != 2 {
			return fmt.Errorf("invalid permission format: %s (expected 'object:action')", permission)
		}

		object := parts[0]
		action := parts[1]

		_, err := s.Enforcer.AddPolicy(role.Name, object, action)
		if err != nil {
			return fmt.Errorf("failed to add permission: %w", err)
		}
	}

	// Assign role to users
	for _, userID := range role.UserIDs {
		var user models.User
		if err := s.DB.First(&user, userID).Error; err != nil {
			// Rollback policies if user not found
			s.Enforcer.RemoveFilteredPolicy(0, role.Name)
			return fmt.Errorf("user with ID %d not found", userID)
		}

		// Update user role in database
		user.Role = role.Name
		if err := s.DB.Save(&user).Error; err != nil {
			return fmt.Errorf("failed to update user role: %w", err)
		}

		// Add role grouping
		_, err := s.Enforcer.AddGroupingPolicy(user.Username, role.Name)
		if err != nil {
			return fmt.Errorf("failed to add role grouping: %w", err)
		}
	}

	// Save all policies to database
	if err := s.Enforcer.SavePolicy(); err != nil {
		return fmt.Errorf("failed to save policies: %w", err)
	}

	return nil
}

// UpdateRole updates an existing role's permissions and user assignments
func (s *RoleService) UpdateRole(roleName string, updates *models.Role) error {
	// Check if role exists
	existingPolicies, err := s.Enforcer.GetFilteredPolicy(0, roleName)
	if err != nil {
		return fmt.Errorf("failed to check role: %w", err)
	}

	if len(existingPolicies) == 0 {
		return errors.New("role not found")
	}

	// If updating role name
	newRoleName := updates.Name
	if newRoleName != "" && newRoleName != roleName {
		// Check if new role name already exists
		existingNewRole, err := s.Enforcer.GetFilteredPolicy(0, newRoleName)
		if err != nil {
			return fmt.Errorf("failed to check new role name: %w", err)
		}
		if len(existingNewRole) > 0 {
			return errors.New("new role name already exists")
		}
	} else {
		newRoleName = roleName
	}

	// Remove all existing permissions for the role
	_, err = s.Enforcer.RemoveFilteredPolicy(0, roleName)
	if err != nil {
		return fmt.Errorf("failed to remove old permissions: %w", err)
	}

	// Add new permissions
	for _, permission := range updates.Permissions {
		parts := strings.Split(permission, ":")
		if len(parts) != 2 {
			return fmt.Errorf("invalid permission format: %s (expected 'object:action')", permission)
		}

		object := parts[0]
		action := parts[1]

		_, err := s.Enforcer.AddPolicy(newRoleName, object, action)
		if err != nil {
			return fmt.Errorf("failed to add permission: %w", err)
		}
	}

	// Update users with this role
	if len(updates.UserIDs) > 0 {
		// Remove role from all users currently having this role
		var currentUsers []models.User
		s.DB.Where("role = ?", roleName).Find(&currentUsers)

		for _, user := range currentUsers {
			// Remove grouping policy
			s.Enforcer.RemoveGroupingPolicy(user.Username, roleName)
		}

		// Clear role from database for old users (set to empty or default role)
		s.DB.Model(&models.User{}).Where("role = ?", roleName).Update("role", "")

		// Assign new role to specified users
		for _, userID := range updates.UserIDs {
			var user models.User
			if err := s.DB.First(&user, userID).Error; err != nil {
				return fmt.Errorf("user with ID %d not found", userID)
			}

			// Update user role in database
			user.Role = newRoleName
			if err := s.DB.Save(&user).Error; err != nil {
				return fmt.Errorf("failed to update user role: %w", err)
			}

			// Add role grouping
			_, err := s.Enforcer.AddGroupingPolicy(user.Username, newRoleName)
			if err != nil {
				return fmt.Errorf("failed to add role grouping: %w", err)
			}
		}
	}

	// If role name changed, update existing users who weren't in the update list
	if newRoleName != roleName {
		var usersToUpdate []models.User
		s.DB.Where("role = ?", roleName).Find(&usersToUpdate)

		for _, user := range usersToUpdate {
			user.Role = newRoleName
			s.DB.Save(&user)

			// Update grouping
			s.Enforcer.RemoveGroupingPolicy(user.Username, roleName)
			s.Enforcer.AddGroupingPolicy(user.Username, newRoleName)
		}
	}

	// Save all policies to database
	if err := s.Enforcer.SavePolicy(); err != nil {
		return fmt.Errorf("failed to save policies: %w", err)
	}

	return nil
}

// GetRole retrieves role information with its permissions and users
func (s *RoleService) GetRole(roleName string) (*models.Role, error) {
	policies, err := s.Enforcer.GetFilteredPolicy(0, roleName)
	if err != nil {
		return nil, fmt.Errorf("failed to get role policies: %w", err)
	}

	if len(policies) == 0 {
		return nil, errors.New("role not found")
	}

	var permissions []string
	for _, policy := range policies {
		if len(policy) >= 3 {
			// Format: object:action
			permissions = append(permissions, fmt.Sprintf("%s:%s", policy[1], policy[2]))
		}
	}

	// Get users with this role
	var users []models.User
	s.DB.Where("role = ?", roleName).Find(&users)

	var userIDs []uint
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	return &models.Role{
		Name:        roleName,
		Permissions: permissions,
		UserIDs:     userIDs,
	}, nil
}

// GetAllRoles retrieves all roles
func (s *RoleService) GetAllRoles() ([]models.Role, error) {
	allPolicies, err := s.Enforcer.GetPolicy()
	if err != nil {
		return nil, fmt.Errorf("failed to get policies: %w", err)
	}

	// Group policies by role
	roleMap := make(map[string][]string)
	for _, policy := range allPolicies {
		if len(policy) >= 3 {
			roleName := policy[0]
			permission := fmt.Sprintf("%s:%s", policy[1], policy[2])
			roleMap[roleName] = append(roleMap[roleName], permission)
		}
	}

	var roles []models.Role
	for roleName, permissions := range roleMap {
		// Get users with this role
		var users []models.User
		s.DB.Where("role = ?", roleName).Find(&users)

		var userIDs []uint
		for _, user := range users {
			userIDs = append(userIDs, user.ID)
		}

		roles = append(roles, models.Role{
			Name:        roleName,
			Permissions: permissions,
			UserIDs:     userIDs,
		})
	}

	return roles, nil
}

// DeleteRole removes a role and its permissions
func (s *RoleService) DeleteRole(roleName string) error {
	// Check if role exists
	existingPolicies, err := s.Enforcer.GetFilteredPolicy(0, roleName)
	if err != nil {
		return fmt.Errorf("failed to check role: %w", err)
	}

	if len(existingPolicies) == 0 {
		return errors.New("role not found")
	}

	// Remove all permissions for this role
	_, err = s.Enforcer.RemoveFilteredPolicy(0, roleName)
	if err != nil {
		return fmt.Errorf("failed to remove role permissions: %w", err)
	}

	// Remove role from all users
	var users []models.User
	s.DB.Where("role = ?", roleName).Find(&users)

	for _, user := range users {
		// Remove grouping policy
		s.Enforcer.RemoveGroupingPolicy(user.Username, roleName)

		// Clear role from user (set to empty or default)
		user.Role = ""
		s.DB.Save(&user)
	}

	// Save changes
	if err := s.Enforcer.SavePolicy(); err != nil {
		return fmt.Errorf("failed to save policies: %w", err)
	}

	return nil
}
