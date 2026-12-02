package app

import (
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/Spelunkern/Shaiya-GX/internal/authwire"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
)

// showLoginError reports a failed login in the native message box.
func (a *App) showLoginError(text string) {
	if a.accountMessage == nil {
		a.login.Message = text
		return
	}
	a.login.Message = ""
	a.accountMessage.OpenFull(text, false, a.font)
}

// loginMessage explains why the account could not log in. The 0xA102 codes are
// those of server/internal/db.LoginDecision.
func (a *App) loginMessage(err error) string {
	var rejected session.LoginError
	if errors.As(err, &rejected) {
		switch rejected.Code {
		case 1, 3:
			return a.tr(12386)
		case 2:
			return a.tr(12387)
		case 4, 5:
			return a.tr(12388)
		case 6, 7, 8, 10, 11, 12, 13, 14:
			return a.tr(12389)
		case 9:
			return a.tr(12390)
		case authwire.ResultStorageError:
			return a.tr(12391)
		case authwire.ResultRateLimited:
			return a.tr(12392)
		}
		return a.msg.Format(12277, map[string]string{"v": fmt.Sprint(rejected.Code)})
	}
	if errors.Is(err, authwire.ErrCredentials) {
		return a.tr(12393)
	}
	var op *net.OpError
	if errors.As(err, &op) && op.Op == "dial" {
		return a.tr(12394)
	}
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		return a.tr(12395)
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || op != nil {
		return a.tr(12396)
	}
	return a.tr(12397)
}

// worldMessage explains why the selected server could not be entered.
func (a *App) worldMessage(err error) string {
	var refused session.ServerError
	if errors.As(err, &refused) {
		// GX Login only refuses a selection over the client version.
		if refused.Status == 1 {
			return a.tr(12398)
		}
	}
	return a.tr(12007)
}
