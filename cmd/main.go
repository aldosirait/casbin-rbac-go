package main

import (
	"article-rbac/config"
	"article-rbac/handlers"
	"article-rbac/middleware"
	"article-rbac/services"
	"log"
	"os"

	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize Casbin adapter
	adapter, err := gormadapter.NewAdapterByDB(cfg.DB)
	if err != nil {
		log.Fatal("Failed to create Casbin adapter:", err)
	}

	// Initialize Casbin enforcer
	enforcer, err := casbin.NewEnforcer("rbac/model.conf", adapter)
	if err != nil {
		log.Fatal("Failed to create Casbin enforcer:", err)
	}

	// Load policy from database
	err = enforcer.LoadPolicy()
	if err != nil {
		log.Fatal("Failed to load policy:", err)
	}

	// Setup initial policies if database is empty
	policies, err := enforcer.GetPolicy()
	if err != nil {
		log.Fatal("Failed to get policies:", err)
	}

	if len(policies) == 0 {
		log.Println("⚙️  Setting up initial policies...")

		// Admin policies - full access
		enforcer.AddPolicy("admin", "articles", "create")
		enforcer.AddPolicy("admin", "articles", "read")
		enforcer.AddPolicy("admin", "articles", "update")
		enforcer.AddPolicy("admin", "articles", "delete")
		enforcer.AddPolicy("admin", "roles", "manage")
		enforcer.AddPolicy("admin", "*", "*")

		// Creator policies
		enforcer.AddPolicy("creator", "articles", "create")
		enforcer.AddPolicy("creator", "articles", "read")
		enforcer.AddPolicy("creator", "articles_own", "update")
		enforcer.AddPolicy("creator", "articles_own", "delete")

		// Viewer policies
		enforcer.AddPolicy("viewer", "articles", "read")

		// PENTING: Add role mappings dengan format (username, role)
		// Ini mapping username ke role, bukan role ke role!
		enforcer.AddGroupingPolicy("admin", "admin")      // username 'admin' has role 'admin'
		enforcer.AddGroupingPolicy("creator1", "creator") // username 'creator1' has role 'creator'
		enforcer.AddGroupingPolicy("creator2", "creator") // username 'creator2' has role 'creator'
		enforcer.AddGroupingPolicy("viewer1", "viewer")   // username 'viewer1' has role 'viewer'
		enforcer.AddGroupingPolicy("viewer2", "viewer")   // username 'viewer2' has role 'viewer'

		// Save policies to database
		err = enforcer.SavePolicy()
		if err != nil {
			log.Fatal("Failed to save policies:", err)
		}

		log.Println("✅ Initial policies setup completed!")
	}

	// Debug: Print all policies
	log.Println("\n=== Current Policies ===")
	allPolicies, err := enforcer.GetPolicy()
	if err != nil {
		log.Println("Error getting policies:", err)
	} else {
		for i, p := range allPolicies {
			log.Printf("Policy %d: %v\n", i+1, p)
		}
	}

	log.Println("\n=== Current Role Mappings ===")
	groupings, err := enforcer.GetGroupingPolicy()
	if err != nil {
		log.Println("Error getting grouping policies:", err)
	} else {
		for i, g := range groupings {
			log.Printf("Grouping %d: %v\n", i+1, g)
		}
	}

	// Test permissions
	log.Println("\n=== Testing Permissions ===")
	testCases := []struct {
		role   string
		object string
		action string
	}{
		{"admin", "articles", "create"},
		{"admin", "articles", "read"},
		{"admin", "articles", "update"},
		{"admin", "articles", "delete"},
		{"creator", "articles", "create"},
		{"creator", "articles", "read"},
		{"creator", "articles_own", "update"},
		{"creator", "articles_own", "delete"},
		{"creator", "articles", "update"}, // Should fail
		{"viewer", "articles", "read"},
		{"viewer", "articles", "create"}, // Should fail
	}

	for _, tc := range testCases {
		result, _ := enforcer.Enforce(tc.role, tc.object, tc.action)
		status := "✅ ALLOWED"
		if !result {
			status = "❌ DENIED"
		}
		log.Printf("%s: %s can %s on %s\n", status, tc.role, tc.action, tc.object)
	}
	log.Println("===========================\n")

	// Initialize services
	articleService := services.NewArticleService(cfg.DB, enforcer)
	roleService := services.NewRoleService(cfg.DB, enforcer)

	// Initialize handlers
	articleHandler := handlers.NewArticleHandler(articleService)
	roleHandler := handlers.NewRoleHandler(roleService)
	// Setup Gin router
	r := gin.Default()

	// Health check
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// API routes with authentication middleware
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware(cfg.DB, enforcer))
	{
		articles := api.Group("/articles")
		{
			articles.GET("", articleHandler.GetAllArticles)
			articles.GET("/:id", articleHandler.GetArticle)
			articles.POST("", middleware.CheckPermission("articles", "create"), articleHandler.CreateArticle)
			articles.PUT("/:id", articleHandler.UpdateArticle)
			articles.DELETE("/:id", articleHandler.DeleteArticle)
		}
	}
	roles := api.Group("/roles")
	roles.Use(middleware.CheckPermission("roles", "manage")) // Only admin can manage roles
	{
		roles.POST("", roleHandler.CreateRole)
		roles.GET("", roleHandler.GetAllRoles)
		roles.GET("/:name", roleHandler.GetRole)
		roles.PUT("/:name", roleHandler.UpdateRole)
		roles.DELETE("/:name", roleHandler.DeleteRole)
	}

	// Start server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Server running on port %s\n", port)
	log.Println("🔐 Use header 'X-User-ID' to authenticate (1=admin, 2-3=creator, 4-5=viewer)")
	r.Run(":" + port)
}
