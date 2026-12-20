package main

import "github.com/mateothegreat/chefanna-rest/server"

// @title ChefAnna REST API
// @version 1.0
// @description Content API for ChefAnna.co: recipes, academy courses and lessons, and blog posts.
// @host localhost:8888
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Bearer <token>
func main() {
	server.Start(0)
}
