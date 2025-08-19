package postgres

import (
	"github.com/LoveKhatri/aegis/types/common"
	"github.com/LoveKhatri/aegis/types/models"
	"gorm.io/gorm"
)

// IsUserNameTaken checks if a username already exists in the database
func IsUserNameTaken(username string) bool {
	var exists bool
	Client.Raw("SELECT EXISTS(SELECT 1 FROM users WHERE user_name = ?) AS exists", username).Scan(&exists)
	return exists
}

// GetUserByEmail retrieves a user by email with specified options
func GetUserByEmail(email string, options *common.QueryOptions) (*models.User, error) {
	return getUserBy("email = ?", email, options)
}

// GetUserByUsername retrieves a user by username with specified options
func GetUserByUsername(username string, options *common.QueryOptions) (*models.User, error) {
	return getUserBy("user_name = ?", username, options)
}

// GetUserById retrieves a user by ID with specified options
func GetUserById(id uint, options *common.QueryOptions) (*models.User, error) {
	return getUserBy("id = ?", id, options)
}

// getUserBy is a helper function to fetch users with common logic
func getUserBy(query string, value interface{}, options *common.QueryOptions) (*models.User, error) {
	if options == nil {
		options = &common.QueryOptions{}
	}

	// Validate column names if specified
	if len(options.Select) > 0 {
		if err := validateColumns(options.Select, &models.User{}); err != nil {
			return nil, err
		}
	}
	if len(options.Exclude) > 0 {
		if err := validateColumns(options.Exclude, &models.User{}); err != nil {
			return nil, err
		}
	}

	// Validate associations if specified
	if len(options.Associations) > 0 {
		if err := validateAssociations(options.Associations, &models.User{}); err != nil {
			return nil, err
		}
	}

	db := Client

	// Create a new session to avoid query pollution
	tx := db.Session(&gorm.Session{})

	// Handle column selection/exclusion
	if len(options.Select) > 0 {
		// Ensure ID is always included
		hasID := false
		for _, col := range options.Select {
			if col == "id" {
				hasID = true
				break
			}
		}
		if !hasID {
			options.Select = append([]string{"id"}, options.Select...)
		}

		tx = tx.Select(options.Select)
	} else if len(options.Exclude) > 0 {
		// Ensure ID is not excluded
		excludeCols := make([]string, 0, len(options.Exclude))
		for _, col := range options.Exclude {
			if col != "id" {
				excludeCols = append(excludeCols, col)
			}
		}
		// Add default excluded fields
		excludeCols = append(excludeCols, "password", "login_attempts", "Accounts")
		tx = tx.Omit(excludeCols...)
	} else {
		// Default selection excludes sensitive fields and associations
		tx = tx.Omit("password", "login_attempts", "Accounts")
	}

	// Apply where condition
	tx = tx.Where(query, value)

	// Handle associations
	for _, assoc := range options.Associations {
		tx = tx.Preload(assoc)
	}

	// If WithAuth is true, override previous selection
	if options.WithAuth {
		tx = tx.Unscoped().Select("*")
	}

	var user models.User

	result := tx.First(&user)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}

	return &user, nil
}
