package routes

import (
	"oms/controllers"

	"github.com/gin-gonic/gin"
	"github.com/omniful/go_commons/http"
)

func GetRouter (router *http.Server){
	order:=router.Group("/order")
	{	
		order.GET("/",func (c *gin.Context){
			c.JSON(200,gin.H{
				"message":"server running",
			})
		})
		order.GET("/view",controllers.ViewOrders)
		order.POST("/create",controllers.CreateOrder)
	}
}