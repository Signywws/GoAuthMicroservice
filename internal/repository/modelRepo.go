package repository

type Repository interface {
	Get(login, password string) (string, error)
	Refresh(login, password string) (string, error)
}
