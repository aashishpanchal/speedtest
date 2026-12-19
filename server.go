package main

import (
	"encoding/json/v2"
	"fmt"
	"log"
	"net/http"
	"speedtest/hub"
	"time"

	"github.com/labstack/echo/v5"
)

// How often an idle connection gets a keep-alive comment.
const keepAliveEvery = 25 * time.Second

// serve sets up the routes and runs until the server fails.
func serve(addr string) error {
	// One hub for the whole server, so every tab sees the same test.
	a := api{hub: hub.New()}
	// POST starts a test; GET keeps a connection open for live updates.
	e := echo.New()
	e.POST("/api/speedtest", a.start)
	e.POST("/api/reset", a.reset)
	e.GET("/api/events", a.events)
	// The built React app. During development Vite serves it instead.
	e.Static("/", "web/dist")
	// Our own http.Server, with Echo as its router.
	server := &http.Server{
		Addr: addr,
		// Stops other websites from starting a test through a visitor's browser.
		Handler:           http.NewCrossOriginProtection().Handler(e),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Speedtest web server on http://%s", addr)
	return server.ListenAndServe()
}

// api connects the HTTP routes to the hub.
type api struct{ hub *hub.Hub }

// start asks for a test. 202 Accepted: the result arrives later through
// /api/events.
func (a api) start(c *echo.Context) error {
	a.hub.StartTest()
	return c.NoContent(http.StatusAccepted)
}

// reset clears the last result. It is refused while a test is running.
func (a api) reset(c *echo.Context) error {
	if !a.hub.Reset() {
		return c.NoContent(http.StatusConflict)
	}
	return c.NoContent(http.StatusNoContent)
}

// events streams the state to one tab as Server-Sent Events.
func (a api) events(c *echo.Context) error {
	// These headers tell the browser to expect a never-ending stream.
	w := c.Response()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	flusher := http.NewResponseController(w)
	// Count this tab: system metrics are collected only while someone watches.
	a.hub.Join()
	defer a.hub.Leave()

	states := a.hub.Watch()
	defer states.Close() // also stops the goroutine behind Chan
	updates := states.Chan()
	// Proxies may cut a connection that stays silent between tests.
	keepAlive := time.NewTicker(keepAliveEvery)
	defer keepAlive.Stop()
	for {
		select {
		case <-c.Request().Context().Done():
			return nil // the tab has gone
		case <-keepAlive.C:
			// A line starting with ":" is a comment, which browsers ignore.
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return nil
			}
		case s, ok := <-updates:
			if !ok {
				return nil
			}
			data, err := json.Marshal(s)
			if err != nil {
				return err
			}
			// SSE format: "data: <json>" followed by an empty line.
			if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
				return nil
			}
		}
		// Send now instead of waiting for the buffer to fill.
		if err := flusher.Flush(); err != nil {
			return nil
		}
	}
}
