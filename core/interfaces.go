package core

type Object interface {
	GetID() string
	Save(DBRepository) error
}

type ObjectRepository interface {
	Create(Object) error
}

type DBRepository interface {
	Insert(Object) error
}
