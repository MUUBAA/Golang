package middleware

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func LoggerMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {

		start := time.Now()

		method := c.Method()
		path := c.OriginalURL()
		ip := c.IP()
		requestBody := string(c.Body())

		err := c.Next()

		status := c.Response().StatusCode()
		duration := time.Since(start)
		responseBody := string(c.Response().Body())

		curl := buildCurl(c)

		log.Println("====================================")
		log.Printf("Time      : %s", time.Now().Format(time.RFC3339))
		log.Printf("IP        : %s", ip)
		log.Printf("Method    : %s", method)
		log.Printf("Path      : %s", path)
		log.Printf("Status    : %d", status)
		log.Printf("Duration  : %v", duration)
		log.Printf("Request   : %s", requestBody)
		log.Printf("Response  : %s", responseBody)
		log.Printf("Curl      : %s", curl)
		log.Println("====================================")

		return err
	}
}

func buildCurl(c *fiber.Ctx) string {

	curl := fmt.Sprintf("curl -X '%s' '%s'", c.Method(), c.OriginalURL())

	headers := c.GetReqHeaders()

	for key, value := range headers {
		curl += fmt.Sprintf(" -H '%s: %s'", key, value)
	}

	body := string(c.Body())
	if len(body) > 0 {
		body = strings.ReplaceAll(body, "'", "\\'")
		curl += fmt.Sprintf(" -d '%s'", body)
	}

	return curl
}