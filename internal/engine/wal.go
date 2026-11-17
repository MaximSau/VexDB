package engine

import "iter"

type OperationType uint8

// типы операций для wal
const (
	CreateData OperationType = iota + 1
	DeleteData
	UpdateData
)

// структура для итератора, в нее подставляется левая часть из функции, нужно для удобного итератора
type Entry struct {
	Collection string
	Operation  OperationType
	Data       []byte
}

// интерфейс вал (журнал записей на диске)
type WAL interface {
	Write(collectionName string, operation OperationType, data []byte) error
	Entries() iter.Seq2[Entry, error] //сама функция-итератор, первое подставляемое значение-структура entry, второе-ошибка
	Close() error
}

//TODO: сделать всю логику из интерфейса и раскомментировать
