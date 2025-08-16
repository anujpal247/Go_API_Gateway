package repositories

type UserRepository interface {
	CreateUser() error
}

type UserRepositoryImpl struct {
	// db *sql.DB
}

func NewUserRepositoryImpl() UserRepository {
	return &UserRepositoryImpl{
		// db: _db,
	}
}

func (r *UserRepositoryImpl) CreateUser() error {

	return nil
}
