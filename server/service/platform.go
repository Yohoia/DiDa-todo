package service

import (
	"net"
	"os"

	"github.com/gin-gonic/gin"
)

func vercelIP(c *gin.Context) string {
	if os.Getenv("VERCEL") != "1" {
		return ""
	}
	ip := c.GetHeader("X-Vercel-Forwarded-For")
	if net.ParseIP(ip) == nil {
		return ""
	}
	return ip
}
