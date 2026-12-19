package httpapi

import (
	"io"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

func (s *Server) events(c echo.Context) error {
	res := c.Response()
	res.Header().Set("Content-Type", "text/event-stream")
	res.Header().Set("Cache-Control", "no-store, no-transform")
	res.Header().Set("X-Accel-Buffering", "no")
	controller := http.NewResponseController(res.Writer)
	send := func(event string) error {
		if _, err := io.WriteString(res, "data: "+event+"\n\n"); err != nil {
			return err
		}
		return controller.Flush()
	}

	// Subscribe before the initial flush so a write during the client's
	// catch-up request cannot fall between snapshots.
	changed := s.svc.Changes()
	if err := send("ready"); err != nil {
		return err
	}
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-c.Request().Context().Done():
			return nil
		case <-changed:
			changed = s.svc.Changes()
			if err := send("changed"); err != nil {
				return err
			}
		case <-heartbeat.C:
			if err := send("ping"); err != nil {
				return err
			}
		}
	}
}
