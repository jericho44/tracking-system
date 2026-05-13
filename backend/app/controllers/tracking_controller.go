package controllers

import (
	"net/http"

	"golang_starter_kit_2025/app/helpers"
	"golang_starter_kit_2025/app/models"
	"golang_starter_kit_2025/app/services"

	"github.com/gin-gonic/gin"
)

type TrackingController struct {
	Service *services.TrackingService
}

func NewTrackingController(service *services.TrackingService) *TrackingController {
	return &TrackingController{Service: service}
}

func (c *TrackingController) GetDashboardStats(ctx *gin.Context) {
	stats, err := c.Service.GetDashboardStats()
	if err != nil {
		helpers.ResponseError(ctx, &helpers.ResponseParams[any]{
			Message: "Failed to get dashboard stats",
			Errors:  map[string]string{"error": err.Error()},
		}, http.StatusInternalServerError)
		return
	}
	helpers.ResponseSuccess(ctx, &helpers.ResponseParams[map[string]interface{}]{
		Message: "Dashboard stats retrieved",
		Item:    &stats,
	}, http.StatusOK)
}

func (c *TrackingController) GetActiveVehicles(ctx *gin.Context) {
	vehicles, err := c.Service.GetActiveVehicles()
	if err != nil {
		helpers.ResponseError(ctx, &helpers.ResponseParams[any]{
			Message: "Failed to get vehicles",
			Errors:  map[string]string{"error": err.Error()},
		}, http.StatusInternalServerError)
		return
	}
	helpers.ResponseSuccess(ctx, &helpers.ResponseParams[models.Vehicle]{
		Message: "Vehicles retrieved",
		Data:    &vehicles,
	}, http.StatusOK)
}

func (c *TrackingController) GetVehicleHistory(ctx *gin.Context) {
	uuid := ctx.Param("uuid")
	tracks, err := c.Service.GetVehicleHistory(uuid)
	if err != nil {
		helpers.ResponseError(ctx, &helpers.ResponseParams[any]{
			Message: "Failed to get vehicle history",
			Errors:  map[string]string{"error": err.Error()},
		}, http.StatusInternalServerError)
		return
	}
	helpers.ResponseSuccess(ctx, &helpers.ResponseParams[models.VehicleTrack]{
		Message: "Vehicle history retrieved",
		Data:    &tracks,
	}, http.StatusOK)
}
