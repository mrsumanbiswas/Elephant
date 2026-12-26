package routes

import (
	"github.com/commandlinecoding/elephant/server/controllers"
	"github.com/commandlinecoding/elephant/server/middlewares"
	"github.com/go-chi/chi/v5"
)

func E2EERoute(router chi.Router) {
	router.Use(middlewares.AuthGuard)

	router.Post("/keys", controllers.HandleUploadE2EEKeys)
	router.Put("/features", controllers.HandleSetDeviceFeatures)
	router.Get("/bundle/{userId}", controllers.HandleGetPrekeyBundle)
	router.Get("/bundles/{userId}", controllers.HandleGetPrekeyBundles)

	router.Post("/verify", controllers.HandleSetVerification)
	router.Get("/verify/{userId}", controllers.HandleGetVerificationStatus)

	// Each attempt checks a password.
	resetLimiter := middlewares.NewRateLimiter(1.0/5, 10).WithMessage("Too many attempts. Please wait a moment and try again.")
	router.With(resetLimiter.Limit).Post("/reset", controllers.HandleResetKeys)
}
