package handlers

import (
	"errors"
	"net/http"

	"github.com/amritraaz909/url-shortener-linkanalytics/store"
	"github.com/amritraaz909/url-shortener-linkanalytics/types"
	"github.com/gin-gonic/gin"
)

// URLHandler decodes/encodes HTTP for the shorten+redirect endpoints and
// delegates all business logic to store.CoreOperations.
type URLHandler struct {
	Core    store.CoreOperations
	BaseURL string
}

func NewURLHandler(core store.CoreOperations, baseURL string) *URLHandler {
	return &URLHandler{Core: core, BaseURL: baseURL}
}

// Shorten handles POST /shorten. Returns 201 for a newly created mapping
// (auto-generated or custom alias), 200 when an existing auto-generated
// mapping is reused for an already-shortened URL (idempotent path).
func (h *URLHandler) Shorten(c *gin.Context) {
	var req types.ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body must be valid JSON with a \"url\" field"})
		return
	}

	mapping, created, err := h.Core.Shorten(c.Request.Context(), req)
	if err != nil {
		writeCoreError(c, err)
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, types.ShortenResponse{
		Code:        mapping.Code,
		ShortURL:    h.BaseURL + "/" + mapping.Code,
		OriginalURL: mapping.OriginalURL,
	})
}

// Redirect handles GET /{code} with a 301 to the original URL, or 404 if the
// code is unknown.
func (h *URLHandler) Redirect(c *gin.Context) {
	code := c.Param("code")

	mapping, err := h.Core.Resolve(c.Request.Context(), code)
	if err != nil {
		writeCoreError(c, err)
		return
	}

	c.Redirect(http.StatusMovedPermanently, mapping.OriginalURL)
}

func writeCoreError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, store.ErrInvalidURL):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid url: must be an absolute http(s) URL"})
	case errors.Is(err, store.ErrInvalidAlias):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid alias: use 3-32 characters of letters, digits, - or _"})
	case errors.Is(err, store.ErrAliasTaken):
		c.JSON(http.StatusConflict, gin.H{"error": "alias already in use"})
	case errors.Is(err, store.ErrCodeNotFound):
		c.Status(http.StatusNotFound)
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
