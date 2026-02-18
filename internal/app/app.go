package app

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"

	"golang.org/x/sync/errgroup"

	"testProjectGreenAPI/internal/api"
	"testProjectGreenAPI/internal/api/http"
	"testProjectGreenAPI/internal/app/config"
	"testProjectGreenAPI/internal/usecase"
)

type Server interface {
	Run(ctx context.Context) error
	Shutdown(ctx context.Context) error
	RegisterRoutes(
		instances map[string]string,
		greenAPIInteractor api.GreenAPIUsecases,
	)
}

func NewApp() *app {
	return &app{}
}

type app struct {
	stop context.CancelFunc
	cfg  *config.Config

	httpServer Server
}

func (a *app) Run(ctx context.Context) error {
	appCtx, appCancel := context.WithCancel(ctx)
	a.stop = appCancel
	defer appCancel()
	context.AfterFunc(appCtx, func() {
		a.GracefulShutdown(appCtx)
	})

	cfg, err := config.NewConfig()
	if err != nil {
		return fmt.Errorf("can't load config: %w", cfg)
	}
	a.cfg = cfg

	// Инициируем инстансы.
	//  В реальном проекте должно браться либо из хранилища, либо из интеграции.
	instances := map[string]string{
		"idInstance": "ApiTokenInstance",
	}
	greenAPIInteractor := usecase.NewGreenAPIInteractor()

	eg, egCtx := errgroup.WithContext(appCtx)
	eg.Go(func() (err error) {
		defer func() {
			if e := recover(); e != nil {
				err = fmt.Errorf("http api panic: %v\n%s", e, debug.Stack())
			}
		}()

		if err = a.startHTTPAPI(egCtx,
			instances,
			greenAPIInteractor,
		); err != nil {
			return fmt.Errorf("http api error: %w", err)
		}

		return nil
	})
	if err := eg.Wait(); err != nil {
		return fmt.Errorf("application error: %w", err)
	}

	return nil
}

func (a *app) GracefulShutdown(c context.Context) {
	ctx := context.WithoutCancel(c)
	if a.httpServer != nil {
		if err := a.httpServer.Shutdown(ctx); err != nil {
			log.Printf("can't shutdown http server: %w", err)
		}
	}
	a.stop()
}

func (a *app) startHTTPAPI(ctx context.Context,
	instances map[string]string,
	greenAPIInteractor api.GreenAPIUsecases,
) error {
	s := http.NewServer(fmt.Sprintf("%s:%d", a.cfg.HttpServer.Host, a.cfg.HttpServer.Port))
	s.RegisterRoutes(instances, greenAPIInteractor)
	a.httpServer = s
	return s.Run(ctx)
}
