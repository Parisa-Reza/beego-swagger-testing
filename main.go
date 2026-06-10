package main

import (
	_ "swaggerTesting/routers"

	beego "github.com/beego/beego/v2/server/web"
)

// @APIVersion 1.0.0
// @Title Swagger Testing API
// @Description This is a simple Beego API parsing data from a local CSV file.
// @Contact api-admin@example.com
func main() {
	if beego.BConfig.RunMode == "dev" {
		beego.BConfig.WebConfig.DirectoryIndex = true
		beego.BConfig.WebConfig.StaticDir["/swagger"] = "swagger"
	}
	beego.Run()
}

