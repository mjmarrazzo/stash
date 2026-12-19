package httpapi

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/mjmarrazzo/stash/backend/internal/app"
	"github.com/mjmarrazzo/stash/backend/internal/domain"
)

type Config struct {
	AuthRequired      bool
	AuthSecret        string
	APIToken          string
	PublicURL         string
	MaxUploadBytes    int64
	ShareLinksEnabled bool
	StaticDir         string
}

type Server struct {
	svc *app.Service
	cfg Config
}

func NewServer(svc *app.Service, cfg Config) *echo.Echo {
	server := &Server{svc: svc, cfg: cfg}
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.HTTPErrorHandler = server.errorHandler
	e.Use(middleware.RequestID())
	e.Use(middleware.Recover())
	if cfg.MaxUploadBytes > 0 {
		e.Use(middleware.BodyLimit(fmt.Sprintf("%d", cfg.MaxUploadBytes+1024*1024)))
	}

	e.GET("/healthz", server.health)
	e.GET("/api/session", server.sessionStatus)
	e.POST("/api/session", server.createSession)
	e.DELETE("/api/session", server.deleteSession)
	e.GET("/s/:token", server.getSharedEntry)
	e.GET("/s/:token/content", server.getSharedContent)

	api := e.Group("/api", server.authMiddleware)
	api.POST("/entries/text", server.createTextEntry)
	api.POST("/entries/upload", server.createUploadEntry)
	api.GET("/entries", server.listEntries)
	api.GET("/entries/:id", server.getEntry)
	api.DELETE("/entries/:id", server.deleteEntry)
	api.POST("/entries/clear", server.clearEntries)
	api.GET("/entries/:id/content", server.getContent)
	api.GET("/entries/:id/thumbnail", server.getThumbnail)
	api.POST("/entries/:id/share", server.createShare)
	api.DELETE("/entries/:id/share", server.revokeShare)
	api.GET("/status", server.status)
	api.GET("/events", server.events)

	if cfg.StaticDir != "" {
		e.File("/", filepath.Join(cfg.StaticDir, "index.html"))
		e.Static("/_app", filepath.Join(cfg.StaticDir, "_app"))
		e.GET("/*", func(c echo.Context) error {
			return c.File(filepath.Join(cfg.StaticDir, "index.html"))
		})
	}
	return e
}

func (s *Server) health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) sessionStatus(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]any{
		"authRequired":  s.cfg.AuthRequired,
		"authenticated": s.isAuthenticated(c.Request()),
	})
}

func (s *Server) createSession(c echo.Context) error {
	var req struct {
		Secret string `json:"secret"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if s.cfg.AuthSecret == "" || subtle.ConstantTimeCompare([]byte(req.Secret), []byte(s.cfg.AuthSecret)) != 1 {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid secret")
	}
	http.SetCookie(c.Response(), &http.Cookie{
		Name:     "stash_session",
		Value:    sessionToken(s.cfg.AuthSecret),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int((30 * 24 * time.Hour).Seconds()),
	})
	return c.JSON(http.StatusOK, map[string]any{"authenticated": true})
}

func (s *Server) deleteSession(c echo.Context) error {
	http.SetCookie(c.Response(), &http.Cookie{
		Name:     "stash_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
	return c.NoContent(http.StatusNoContent)
}

func (s *Server) createTextEntry(c echo.Context) error {
	var req struct {
		Body      string `json:"body"`
		Retention string `json:"retention"`
		Share     bool   `json:"share"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	retention, err := parseRetention(req.Retention)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	entry, err := s.svc.CreateTextEntry(c.Request().Context(), app.CreateTextInput{
		Body:      req.Body,
		Retention: retention,
		Share:     req.Share,
		CreatedIP: c.RealIP(),
		UserAgent: c.Request().UserAgent(),
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, s.entryResponse(entry))
}

func (s *Server) createUploadEntry(c echo.Context) error {
	retention, err := parseRetention(c.FormValue("retention"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	share := c.FormValue("share") == "true"
	file, err := c.FormFile("file")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "file is required")
	}
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	body, err := io.ReadAll(io.LimitReader(src, s.cfg.MaxUploadBytes+1))
	if err != nil {
		return err
	}
	mimeType := file.Header.Get(echo.HeaderContentType)
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = http.DetectContentType(body)
	}
	entry, err := s.svc.CreateUploadEntry(c.Request().Context(), app.CreateUploadInput{
		Filename:  file.Filename,
		MIMEType:  mimeType,
		SizeBytes: int64(len(body)),
		Reader:    bytes.NewReader(body),
		Retention: retention,
		Share:     share,
		CreatedIP: c.RealIP(),
		UserAgent: c.Request().UserAgent(),
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, s.entryResponse(entry))
}

func (s *Server) listEntries(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))
	entries, err := s.svc.ListEntries(c.Request().Context(), app.ListEntriesQuery{
		Kind:   domain.EntryKind(c.QueryParam("type")),
		Query:  c.QueryParam("q"),
		Sort:   c.QueryParam("sort"),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		out = append(out, s.entryResponse(entry))
	}
	return c.JSON(http.StatusOK, map[string]any{"entries": out})
}

func (s *Server) getEntry(c echo.Context) error {
	entry, err := s.svc.GetEntry(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, s.entryResponse(entry))
}

func (s *Server) deleteEntry(c echo.Context) error {
	if err := s.svc.DeleteEntry(c.Request().Context(), c.Param("id")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (s *Server) clearEntries(c echo.Context) error {
	count, err := s.svc.ClearEntries(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"deleted": count})
}

func (s *Server) getContent(c echo.Context) error {
	content, err := s.svc.OpenContent(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}
	defer content.Reader.Close()
	return streamContent(c, content)
}

func (s *Server) getThumbnail(c echo.Context) error {
	content, err := s.svc.OpenThumbnail(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}
	defer content.Reader.Close()
	return streamContent(c, content)
}

func (s *Server) createShare(c echo.Context) error {
	token, err := s.svc.CreateShare(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]string{
		"token":    token,
		"shareUrl": s.absoluteURL("/s/" + token),
	})
}

func (s *Server) revokeShare(c echo.Context) error {
	if err := s.svc.RevokeShare(c.Request().Context(), c.Param("id")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (s *Server) getSharedEntry(c echo.Context) error {
	entry, err := s.svc.GetSharedEntry(c.Request().Context(), c.Param("token"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, s.entryResponse(entry))
}

func (s *Server) getSharedContent(c echo.Context) error {
	content, err := s.svc.OpenSharedContent(c.Request().Context(), c.Param("token"))
	if err != nil {
		return err
	}
	defer content.Reader.Close()
	return streamContent(c, content)
}

func (s *Server) status(c echo.Context) error {
	status, err := s.svc.Status(c.Request().Context())
	if err != nil {
		return err
	}
	presets := make([]string, 0, len(status.ConfiguredRetentionSet))
	for _, preset := range status.ConfiguredRetentionSet {
		presets = append(presets, preset.String())
	}
	return c.JSON(http.StatusOK, map[string]any{
		"activeEntries":         status.ActiveEntries,
		"maxUploadBytes":        status.MaxUploadBytes,
		"defaultRetention":      status.DefaultRetention.String(),
		"maxRetention":          status.MaxRetention.String(),
		"shareLinksEnabled":     status.ShareLinksEnabled,
		"lastCleanupRunAt":      status.LastCleanupRunAt,
		"lastCleanupDeleted":    status.LastCleanupDeleted,
		"thumbnailMaxDimension": status.ThumbnailMaxDimension,
		"retentionPresets":      presets,
	})
}

func (s *Server) authMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if !s.cfg.AuthRequired || s.isAuthenticated(c.Request()) {
			return next(c)
		}
		return echo.NewHTTPError(http.StatusUnauthorized, "authentication required")
	}
}

func (s *Server) isAuthenticated(r *http.Request) bool {
	if !s.cfg.AuthRequired {
		return true
	}
	if s.cfg.APIToken != "" {
		token := strings.TrimPrefix(r.Header.Get(echo.HeaderAuthorization), "Bearer ")
		if token != "" && subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.APIToken)) == 1 {
			return true
		}
	}
	cookie, err := r.Cookie("stash_session")
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(sessionToken(s.cfg.AuthSecret))) == 1
}

func (s *Server) entryResponse(entry app.Entry) map[string]any {
	out := map[string]any{
		"id":           entry.ID,
		"type":         string(entry.Kind),
		"title":        entry.Title,
		"body":         nullable(entry.Body),
		"url":          nullable(entry.URL),
		"filename":     nullable(entry.Filename),
		"mimeType":     entry.MIMEType,
		"sizeBytes":    entry.SizeBytes,
		"createdAt":    entry.CreatedAt,
		"expiresAt":    entry.ExpiresAt,
		"shareEnabled": entry.ShareEnabled,
		"contentUrl":   "/api/entries/" + entry.ID + "/content",
	}
	if entry.ThumbnailKey != "" {
		out["thumbnailUrl"] = "/api/entries/" + entry.ID + "/thumbnail"
	} else {
		out["thumbnailUrl"] = nil
	}
	return out
}

func (s *Server) absoluteURL(urlPath string) string {
	base := strings.TrimRight(s.cfg.PublicURL, "/")
	if base == "" {
		return urlPath
	}
	return base + urlPath
}

func (s *Server) errorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}
	code := http.StatusInternalServerError
	message := "internal server error"
	errorCode := "internal_error"

	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		code = httpErr.Code
		message = fmt.Sprint(httpErr.Message)
		errorCode = http.StatusText(code)
	}
	switch {
	case errors.Is(err, app.ErrNotFound):
		code = http.StatusNotFound
		message = "not found"
		errorCode = "not_found"
	case errors.Is(err, domain.ErrUploadTooLarge):
		code = http.StatusRequestEntityTooLarge
		message = "upload exceeds configured limit"
		errorCode = "upload_too_large"
	case errors.Is(err, domain.ErrInvalidRetention), errors.Is(err, app.ErrInvalidInput):
		code = http.StatusBadRequest
		message = err.Error()
		errorCode = "invalid_request"
	case errors.Is(err, app.ErrShareLinksDisabled):
		code = http.StatusForbidden
		message = "share links are disabled"
		errorCode = "share_links_disabled"
	}

	_ = c.JSON(code, map[string]any{"error": map[string]any{"code": errorCode, "message": message}})
}

func parseRetention(input string) (time.Duration, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return 0, nil
	}
	return time.ParseDuration(input)
}

func streamContent(c echo.Context, content app.ContentResult) error {
	if content.MIMEType != "" {
		c.Response().Header().Set(echo.HeaderContentType, content.MIMEType)
	}
	if content.Filename != "" && !strings.HasPrefix(content.MIMEType, "image/") {
		c.Response().Header().Set(echo.HeaderContentDisposition, fmt.Sprintf(`attachment; filename="%s"`, sanitizeFilename(content.Filename)))
	}
	return c.Stream(http.StatusOK, content.MIMEType, content.Reader)
}

func sanitizeFilename(filename string) string {
	filename = path.Base(filename)
	filename = strings.ReplaceAll(filename, `"`, "")
	if filename == "." || filename == "/" || filename == "" {
		return "download"
	}
	return filename
}

func sessionToken(secret string) string {
	sum := sha256.Sum256([]byte("stash-session:" + secret))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}
