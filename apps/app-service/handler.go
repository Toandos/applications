package main

import (
	"context"

	hostingv1alpha1 "toando.de/toando/apis/generated/app_service/v1alpha1"
	hostingv1alpha1connect "toando.de/toando/apis/generated/app_service/v1alpha1/hostingv1alpha1connect"
)

type Handler struct{}

// CreateApp implements [hostingv1alpha1connect.AppServiceHandler].
func (a *Handler) CreateApp(context.Context, *hostingv1alpha1.CreateAppRequest) (*hostingv1alpha1.App, error) {
	panic("unimplemented")
}

// DeleteApp implements [hostingv1alpha1connect.AppServiceHandler].
func (a *Handler) DeleteApp(context.Context, *hostingv1alpha1.DeleteAppRequest) (*hostingv1alpha1.DeleteAppResponse, error) {
	panic("unimplemented")
}

// GetApp implements [hostingv1alpha1connect.AppServiceHandler].
func (a *Handler) GetApp(context.Context, *hostingv1alpha1.GetAppRequest) (*hostingv1alpha1.App, error) {
	panic("unimplemented")
}

// ListApps implements [hostingv1alpha1connect.AppServiceHandler].
func (a *Handler) ListApps(context.Context, *hostingv1alpha1.ListAppsRequest) (*hostingv1alpha1.ListAppsResponse, error) {
	panic("unimplemented")
}

var _ hostingv1alpha1connect.AppServiceHandler = (*Handler)(nil)
