package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"dift_userinfo_go/user-trip-history/config"
	httpadapter "dift_userinfo_go/user-trip-history/internal/adapter/http"
	natsconsumer "dift_userinfo_go/user-trip-history/internal/adapter/nats_consumer"
	repositoryadapter "dift_userinfo_go/user-trip-history/internal/adapter/repository"
	rewardadapter "dift_userinfo_go/user-trip-history/internal/adapter/reward_event"
	httpinfra "dift_userinfo_go/user-trip-history/internal/integration/http"
	natsinfra "dift_userinfo_go/user-trip-history/internal/integration/nats"
	dbinfra "dift_userinfo_go/user-trip-history/internal/integration/postgres"
	"dift_userinfo_go/user-trip-history/internal/route"
	"dift_userinfo_go/user-trip-history/internal/service"
	handlerlogic "dift_userinfo_go/user-trip-history/internal/service/handler_logic"
	eventing "dift_userinfo_go/user-trip-history/internal/servicecore/eventing"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.LoadConfig()

	db, err := dbinfra.NewPostgres(cfg.Postgres)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer dbinfra.CloseDB(db)

	natsConn, err := natsinfra.NewConnection(cfg.NATS.URL)
	if err != nil {
		log.Fatalf("failed to connect nats: %v", err)
	}
	defer natsConn.Close()

	tripRepo := repositoryadapter.NewTripHistoryPostgresRepository(db)
	rawPublisher := natsinfra.NewProducer(natsConn)
	natsPublisher, err := eventing.NewReliablePublisher(rawPublisher)
	if err != nil {
		log.Fatalf("init reliable publisher failed: %v", err)
	}
	rewardProducer := rewardadapter.NewRewardProducer(natsPublisher, cfg.NATS.RewardSubject)

	tripCommandService := service.NewTripHistoryCommandService(tripRepo, rewardProducer)
	tripQueryService := service.NewTripHistoryQueryService(tripRepo)

	handler := handlerlogic.NewTripEventHandler(tripCommandService)
	consumer := natsconsumer.NewTripEventConsumer(handler)
	subscriber := natsinfra.NewSubscriber(natsConn)
	reliableSubscriber, err := eventing.NewReliableSubscriber()
	if err != nil {
		log.Fatalf("init reliable subscriber failed: %v", err)
	}

	if err := subscriber.Subscribe(
		ctx,
		cfg.NATS.TripSubject,
		cfg.NATS.QueueGroup,
		reliableSubscriber.Wrap(ctx, cfg.NATS.TripSubject, consumer.Handle),
	); err != nil {
		log.Fatalf("subscribe failed: %v", err)
	}

	httpServer := httpinfra.New(
		":"+cfg.HTTP.Port,
		func(r *gin.Engine) {
			mw := httpadapter.NewMiddlewareSet("user-trip-history")
			r.Use(
				httpadapter.Recover(mw),
				httpadapter.AccessLog(mw),
				httpadapter.RateLimit(mw),
			)
			tripHandler := httpadapter.NewTripHistoryHandler(tripQueryService)
			route.RegisterTripHistoryRoutes(r, tripHandler)
		},
	)

	go func() {
		if err := httpServer.Start(); err != nil {
			log.Printf("http server stopped: %v", err)
		}
	}()

	<-ctx.Done()
	_ = httpServer.Shutdown(context.Background())
}
