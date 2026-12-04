package main

import (
	_ "api_mid_yoplay/routers"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/filter/cors"
)

func main() {
	beego.InsertFilter("/*", beego.BeforeRouter, cors.Allow(&cors.Options{
    AllowOrigins: []string{
        "http://localhost:4200",
    },
    AllowMethods: []string{
        "GET",
        "POST",
        "PUT",
        "DELETE",
        "OPTIONS",
        "PATCH",
    },
    AllowHeaders: []string{
        "Origin",
        "Content-Type",
        "Authorization",
        "Accept",
    },
}))

beego.Run()
}

