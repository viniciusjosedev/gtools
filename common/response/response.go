package response

import "github.com/gin-gonic/gin"

func Wrap(cx *gin.Context, code int, data any, err error) {
	if err != nil {
		cx.JSON(code, gin.H{"success": "false", "error": err.Error()})
		return
	}

	if code == 201 {
		cx.Status(code)
		cx.Done()
		return
	}

	if data == nil {
		cx.JSON(code, gin.H{"success": "true"})
		return
	}

	cx.JSON(code, gin.H{"success": "true", "data": data})
}
