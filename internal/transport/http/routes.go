package http

import (
	"tripura-gpf-backend/internal/auth"
	"tripura-gpf-backend/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RouterEngine struct {
	db *pgxpool.Pool
}

func NewRouterEngine(db *pgxpool.Pool) *RouterEngine {
	return &RouterEngine{db: db}
}

func (re *RouterEngine) SetupRoutes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// Repositories initialization
	subRepo := repository.NewSubscriberRepository(re.db)
	gpfRepo := repository.NewGPFRepository(re.db)

	// Handlers initialization
	gpfHandler := NewGPFHandler(gpfRepo)
	subHandler := NewSubscriberHandler(subRepo)

	api := r.Group("/api")

	// --- PUBLIC ENDPOINTS ---
	// Login does not need a JWT token to be accessed
	api.POST("/auth/subscriber/login", subHandler.HandleLogin)

	// --- SECURE ENDPOINTS ---
	// All routes inside this block are protected by the token verification middleware
	secureGroup := api.Group("/")
	secureGroup.Use(auth.SecureAuthMiddleware())
	{
		// Subscriber Core Profiling Boundary
		secureGroup.GET("/subscriber/:series_id/:account_no", re.makeHandleGetSubscriber(subRepo))

		// Modular GPF Scopes
		gpfGroup := secureGroup.Group("/gpf")
		{
			gpfGroup.GET("/statement/:series_id/:account_no", gpfHandler.HandleGetStatement)
			gpfGroup.GET("/subscriptions/:series_id/:account_no", gpfHandler.HandleGetSubscriptions)
			gpfGroup.GET("/missing-credits/:series_id/:account_no", gpfHandler.HandleGetMissingCredits)
		}
	}

	return r
}

// Inline controller mapping adapter retained for backwards compatibility
func (re *RouterEngine) makeHandleGetSubscriber(repo *repository.SubscriberRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		seriesID := c.Param("series_id")
		accountNo := c.Param("account_no")

		if seriesID == "" || accountNo == "" {
			c.JSON(400, gin.H{"error": "Malformatted payload parameter coordinates"})
			return
		}

		sub, err := repo.GetByAccount(c.Request.Context(), seriesID, accountNo)
		if err != nil {
			c.JSON(500, gin.H{"error": "An unexpected error occurred while executing record calculations"})
			return
		}

		if sub == nil {
			c.JSON(404, gin.H{"error": "No data found matching provided parameter indices"})
			return
		}

		c.JSON(200, sub)
	}
}
