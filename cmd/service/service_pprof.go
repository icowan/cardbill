package service

import (
	"context"
	"net/http"
	"net/http/pprof"
	"os"

	"github.com/go-kit/log/level"
	"github.com/gorilla/mux"
	"github.com/oklog/oklog/pkg/group"
)

// initPprofHandler 初始化 pprof 处理器
func initPprofHandler(ctx context.Context, g *group.Group) {
	if !enablePprof {
		return
	}

	// pprof 处理器
	r := mux.NewRouter()
	r.HandleFunc("/debug/pprof/", pprof.Index)
	r.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	r.HandleFunc("/debug/pprof/profile", pprof.Profile)
	r.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	r.HandleFunc("/debug/pprof/trace", pprof.Trace)

	http.Handle("/debug/pprof/", r)

	g.Add(func() error {
		_ = level.Debug(logger).Log("transport", "HTTP", "addr", pprofAddr)
		return http.ListenAndServe(pprofAddr, nil)
	}, func(e error) {
		closeConnection(ctx)
		_ = level.Error(logger).Log("transport", "HTTP", "httpListener.Close", "http", "err", e)
		os.Exit(1)
	})
}
