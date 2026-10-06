package pages

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"hielkefellinger.nl/sprint_poker/app/views"
)

func Homepage() gin.HandlerFunc {
	return func(c *gin.Context) {
		err := render(c, http.StatusOK, views.Homepage(getNotifications(c)))
		if err != nil {
			return
		}
	}
}
