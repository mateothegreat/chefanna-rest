package users

import (
	"fmt"

	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/rbac"
	types "github.com/mateothegreat/chefanna-types"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/bcrypt"
)

var UsersCmd = &cobra.Command{
	Use:   "users",
	Short: "Manage users",
}

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new user",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		password, _ := cmd.Flags().GetString("password")
		fullName, _ := cmd.Flags().GetString("full-name")
		roles, _ := cmd.Flags().GetStringSlice("role")

		if len(roles) == 0 {
			roles = []string{rbac.DefaultRole}
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}

		user := types.User{
			Email:    email,
			FullName: fullName,
			Password: string(hash),
		}

		// Let's just create user and assign roles
		tx := database.DB.Begin()
		if err := tx.Create(&user).Error; err != nil {
			tx.Rollback()
			// check for duplicate email
			return fmt.Errorf("create user: %w", err)
		}

		var userRoles []types.UserRole
		for _, r := range roles {
			var role types.Role
			if err := tx.Where("name = ?", r).First(&role).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("unknown role: %s", r)
			}
			userRoles = append(userRoles, types.UserRole{UserID: user.ID, RoleID: role.ID})
		}

		if err := tx.Create(&userRoles).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("assign roles: %w", err)
		}

		if err := tx.Commit().Error; err != nil {
			return err
		}

		fmt.Printf("Created user %s with ID %s and roles %v\n", email, user.ID, roles)
		return nil
	},
}

func init() {
	addCmd.Flags().String("email", "", "User's email")
	addCmd.Flags().String("password", "", "User's password")
	addCmd.Flags().String("full-name", "", "User's full name")
	addCmd.Flags().StringSlice("role", nil, "Roles to assign (can be repeated or comma-separated)")

	addCmd.MarkFlagRequired("email")
	addCmd.MarkFlagRequired("password")

	UsersCmd.AddCommand(addCmd)
}
