package realtime

import (
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"

	"app/source/dependencies/exception"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/io"
	"app/source/dependencies/service"
	"app/source/language"
)

type controller struct {
	events       *io.Hub
	clientOrigin string
}

type ticket struct {
	Ticket    string `json:"ticket"`
	ExpiresIn int    `json:"expiresIn"`
}

func (c controller) mount(public, signedIn *gin.RouterGroup, guards guard.Guard) {
	signedIn.POST("/ws/tickets", guards.LimitByUser("ticket", 60, time.Minute), interceptor.Handle(http.StatusCreated, c.issueTicket))
	public.GET("/ws", c.connect)
}

func (c controller) issueTicket(ctx *gin.Context) (ticket, error) {
	code := c.events.IssueTicket(guard.Current[service.Session](ctx))
	return ticket{code, int(io.TicketLifetime.Seconds())}, nil
}

func (c controller) connect(ctx *gin.Context) {
	session, valid := c.events.RedeemTicket(ctx.Query("ticket"))
	if !valid {
		exception.Fail(ctx, exception.Unauthenticated(language.TicketExpired))
		return
	}
	socket, err := websocket.Accept(ctx.Writer, ctx.Request, &websocket.AcceptOptions{OriginPatterns: []string{c.clientOrigin}})
	if err != nil {
		ctx.Abort()
		return
	}
	c.events.Serve(socket, session)
}
