package cache

type Service struct {
	repo *Repository

	cacheLTasksTTL int
	cacheUsersTTL  int
}

func New(repo *Repository) *Service {
	return &Service{
		repo:           repo,
		cacheLTasksTTL: 300,
		cacheUsersTTL:  300,
	}
}
