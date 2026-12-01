package main

import (
	"context"

	booksv1alpha1 "toando.de/toando/apis/generated/book_service/v1alpha1"
	booksv1alpha1connect "toando.de/toando/apis/generated/book_service/v1alpha1/booksv1alpha1connect"
)

type Handler struct{}

// CreateApp implements [booksv1alpha1connect.BookServiceHandler].
func (a *Handler) CreateBook(context.Context, *booksv1alpha1.CreateBookRequest) (*booksv1alpha1.Book, error) {
	panic("unimplemented")
}

// DeleteApp implements [booksv1alpha1connect.BookServiceHandler].
func (a *Handler) DeleteBook(context.Context, *booksv1alpha1.DeleteBookRequest) (*booksv1alpha1.DeleteBookResponse, error) {
	panic("unimplemented")
}

// GetApp implements [booksv1alpha1connect.BookServiceHandler].
func (a *Handler) GetBook(context.Context, *booksv1alpha1.GetBookRequest) (*booksv1alpha1.Book, error) {
	panic("unimplemented")
}

// ListApps implements [booksv1alpha1connect.BookServiceHandler].
func (a *Handler) ListBooks(context.Context, *booksv1alpha1.ListBooksRequest) (*booksv1alpha1.ListBooksResponse, error) {
	panic("unimplemented")
}

var _ booksv1alpha1connect.BookServiceHandler = (*Handler)(nil)
