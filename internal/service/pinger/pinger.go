package pinger

import "context"

type Repository interface {
	Ping(ctx context.Context) error
}

type UseCase struct {
	repo Repository
}

func New(r Repository) *UseCase {
	return &UseCase{repo: r}
}

func (uc *UseCase) Ping(ctx context.Context) error {
	if uc.repo == nil {
		return nil
	}

	return uc.repo.Ping(ctx)
}
