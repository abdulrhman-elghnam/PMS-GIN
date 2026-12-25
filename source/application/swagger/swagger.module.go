package swagger

import "github.com/gin-gonic/gin"

func Register(router *gin.Engine) {
	controller{}.mount(router)
}
