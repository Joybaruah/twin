package core

type ObjectImpl struct {
	db DBRepository
}

func NewObjectRepository(db DBRepository) *ObjectImpl {
	return &ObjectImpl{db: db}
}

func (m *ObjectImpl) Create(obj Object) error {
	err := obj.Save(m.db)
	if err != nil {
		return err
	}
	return nil
}
