package main

import (
	"context"

	generated "toando.de/hosting-sdk/generated"
	generatedconnect "toando.de/hosting-sdk/generated/generatedconnect"
)

type Handler struct{}

// CreateApp implements [generatedconnect.AppServiceHandler].
func (a *Handler) CreateApp(context.Context, *generated.CreateAppRequest) (*generated.App, error) {
	panic("unimplemented")
}

// DeleteApp implements [generatedconnect.AppServiceHandler].
func (a *Handler) DeleteApp(context.Context, *generated.DeleteAppRequest) (*generated.DeleteAppResponse, error) {
	panic("unimplemented")
}

// GetApp implements [generatedconnect.AppServiceHandler].
func (a *Handler) GetApp(context.Context, *generated.GetAppRequest) (*generated.App, error) {
	panic("unimplemented")
}

// ListApps implements [generatedconnect.AppServiceHandler].
func (a *Handler) ListApps(context.Context, *generated.ListAppsRequest) (*generated.ListAppsResponse, error) {
	panic("unimplemented")
}

var _ generatedconnect.AppServiceHandler = (*Handler)(nil)
