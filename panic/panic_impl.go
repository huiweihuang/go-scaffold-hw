package panic

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strings"

	"github.com/huiweihuang/go-libs-hw/panicap"
	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/gin-gonic/gin"
)

func GetPanicMiddleware(c *gin.Context) {
	defer func() {
		if err := recover(); err != nil {
			// Check for a broken connection, as it is not really a
			// condition that warrants a panic stack trace.
			var brokenPipe bool
			if ne, ok := err.(*net.OpError); ok {
				if se, ok := ne.Err.(*os.SyscallError); ok {
					if strings.Contains(strings.ToLower(se.Error()), "broken pipe") || strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
						brokenPipe = true
					}
				}
			}

			debug.PrintStack()

			log.WithGin(c).WithField("panic", fmt.Sprintf("%v", err)).Error(panicap.StackMessage(1))

			// If the connection is dead, we can't write a status to it.
			if brokenPipe {
				c.Error(err.(error)) // nolint: errcheck
				c.Abort()
			} else {
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}
	}()
	c.Next()
}
