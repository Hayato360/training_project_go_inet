package routes

import (
	c "training_project/controllers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
)

func Setup(app *fiber.App) {
	api := app.Group("/api")
	{
		middleware := basicauth.New(basicauth.Config{
			Users: map[string]string{
				"testgo": "23012023",
			},
		})
		v1 := api.Group("/v1")
		{
			user := v1.Group("/user")
			{
				user.Post("/", middleware, c.AddUser)
				user.Post("/bulk", middleware, c.BulkAddUsers)
				user.Get("/", c.GetUsers)
				user.Get("/search", middleware, c.SearchUsers)
				user.Get("/generations", middleware, c.UserProcessed)
				user.Get("/:id", middleware, c.GetUser)
				user.Put("/:id", middleware, c.UpdateUser)
				user.Delete("/:id", middleware, c.DeleteUser)
			}
		}
	}
}
