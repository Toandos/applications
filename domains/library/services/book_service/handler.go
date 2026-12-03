package main

import (
	"context"

	generated "toando.de/library-sdk/generated"
	generatedconnect "toando.de/library-sdk/generated/generatedconnect"
)

type Handler struct{}

// CreateApp implements [booksv1alpha1connect.BookServiceHandler].
func (a *Handler) CreateBook(context.Context, *generated.CreateBookRequest) (*generated.Book, error) {
	panic("unimplemented")
}

// DeleteApp implements [booksv1alpha1connect.BookServiceHandler].
func (a *Handler) DeleteBook(context.Context, *generated.DeleteBookRequest) (*generated.DeleteBookResponse, error) {
	panic("unimplemented")
}

// GetApp implements [booksv1alpha1connect.BookServiceHandler].
func (a *Handler) GetBook(context.Context, *generated.GetBookRequest) (*generated.Book, error) {
	panic("unimplemented")
}

// ListApps implements [booksv1alpha1connect.BookServiceHandler].
func (a *Handler) ListBooks(context.Context, *generated.ListBooksRequest) (*generated.ListBooksResponse, error) {
	panic("unimplemented")
}

var _ generatedconnect.BookServiceHandler = (*Handler)(nil)
