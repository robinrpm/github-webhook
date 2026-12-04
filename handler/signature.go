
package handler

import (
    "bytes"
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
    "io"
    "net/http"

    "github.com/gin-gonic/gin"
)

func VerifyGitHubSignature(secret string) gin.HandlerFunc {
    return func(c *gin.Context) {

        body, err := io.ReadAll(c.Request.Body)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": "Unable to read request body",
            })
            c.Abort()
            return
        }

        c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

        signature := c.GetHeader("X-Hub-Signature-256")

        if !isValidSignature(body, signature, secret) {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid GitHub webhook signature",
            })
            c.Abort()
            return
        }

        c.Next()
    }
}

func isValidSignature(body []byte, signature string, secret string) bool {

    if signature == "" || secret == "" {
        return false
    }

    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write(body)

    expectedSignature := "sha256=" + hex.EncodeToString(mac.Sum(nil))

    return hmac.Equal(
        []byte(expectedSignature),
        []byte(signature),
    )
}
