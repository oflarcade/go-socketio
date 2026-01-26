package middleware

import (
	"bytes"
	"log"
	"mime/multipart"
	"net/http/httputil"
	"strings"

	"github.com/gin-gonic/gin"
)

func HttpRequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestBytes, err := httputil.DumpRequest(c.Request, true)
		if err != nil {
			log.Println(err)
			c.Next()
			return
		}
		contentTypeHeader := c.ContentType()
		if contentTypeHeader != "" && strings.HasPrefix(contentTypeHeader, "multipart/form-data") {
			boundary := strings.Split(c.Request.Header["Content-Type"][0], "; ")[1]
			data := bytes.NewReader(requestBytes)
			reader, err := multipart.NewReader(data, boundary[len("boundary="):]).ReadForm(100 << 20)
			if err != nil {
				log.Println(err)
			} else {
				log.Println(reader.Value)
				for name, file := range reader.File {
					log.Printf("%s: [%s]", name, file[0].Filename)
				}
			}
		} else {
			log.Println(string(requestBytes))
		}
		c.Next()
	}
}
