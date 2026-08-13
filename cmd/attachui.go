package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/jrcalgo/AgentContract/internal/adapter"
	"github.com/jrcalgo/AgentContract/internal/kvstore"
)

type attachUI struct {
	w      io.Writer
	tty    bool
	on     bool
	net    string
	netID  string
	role   string
	res    adapter.Resolution
	wtRoot string
}

func newAttachUI(w io.Writer, on bool, networkName, networkID, role, worktrees string, res adapter.Resolution) *attachUI {
	f, ok := w.(*os.File)
	tty := false
	if ok {
		tty = isTTY(f)
	}
	return &attachUI{
		w: w, tty: tty, on: on,
		net: networkName, netID: networkID, role: role, res: res, wtRoot: worktrees,
	}
}

func isTTY(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func (u *attachUI) Waiting(ctx context.Context, store *kvstore.Store) {
	if !u.on {
		return
	}
	if u.tty {
		fmt.Fprint(u.w, "\x1b[H\x1b[2J")
	}
	height := int64(0)
	claims := 0
	if store != nil {
		if h, _, err := store.GetHead(ctx); err == nil && h != nil {
			height = h.Height
		}
		if list, err := store.ListClaims(ctx); err == nil {
			claims = len(list)
		}
	}
	model := "(cli default)"
	if u.res.Model != "" {
		model = fmt.Sprintf("%s (%s)", u.res.Model, u.res.ModelSource)
	}
	idShort := u.netID
	if len(idShort) > 18 {
		idShort = idShort[:18] + "..."
	}
	fmt.Fprintln(u.w, "ACN role agent -- attached (display only)")
	fmt.Fprintf(u.w, "network   %s (%s)      role   %s\n", u.net, idShort, u.role)
	fmt.Fprintf(u.w, "adapter   %s                      model  %s\n", u.res.Name, model)
	fmt.Fprintf(u.w, "head      height=%d                            claims %d\n", height, claims)
	fmt.Fprintf(u.w, "worktrees %s\n\n", u.wtRoot)
	fmt.Fprintln(u.w, "waiting for intent.goal ... poll 60s   [Ctrl+C to stop]")
}

func (u *attachUI) SessionStart(goalID, scope string) {
	if !u.on {
		return
	}
	model := "(cli default)"
	if u.res.Model != "" {
		model = u.res.Model
	}
	fmt.Fprintf(u.w, "\n--- agent session: goal %s  scope %s  model %s ---\n", goalID, scope, model)
}

func (u *attachUI) SessionEnd(exitCode, filesChanged int, dur time.Duration, err error) {
	if !u.on {
		return
	}
	msg := fmt.Sprintf("--- session ended: exit %d  files changed %d  duration %s ---",
		exitCode, filesChanged, dur.Round(time.Second))
	if err != nil {
		msg = fmt.Sprintf("--- session ended: error %s ---", strings.TrimSpace(err.Error()))
	}
	fmt.Fprintln(u.w, msg)
	fmt.Fprintln(u.w)
}
