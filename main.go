package main

import (
	"os"

	"github.com/beego/beego/v2/server/web"
)

type MainController struct {
	web.Controller
}

func (c *MainController) Get() {
	c.Ctx.Output.Body([]byte("Hello from Adios Beego"))
}

type HealthController struct {
	web.Controller
}

func (c *HealthController) Get() {
	c.Data["json"] = map[string]bool{"ok": true}
	_ = c.ServeJSON()
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	web.Router("/", &MainController{})
	web.Router("/healthz", &HealthController{})
	web.Run(":" + port)
}
