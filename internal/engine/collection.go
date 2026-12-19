package engine

import (
	"context"
	"errors"
	"maps"
	"slices"
)

// создание новой коллекции
func NewCollection(name string, vectorSize uint16, metricType MetricType) (*Collection, error) {
	if name == "" {
		return nil, errors.New("name must not be empty")
	}
	if vectorSize == 0 {
		return nil, errors.New("vector size must not be zero")
	}

	records := make(map[string]*Record)

	return &Collection{
		records:    records,
		Name:       name,
		VectorSize: vectorSize,
		MetricType: metricType,
	}, nil
}

// функция для глубокого копирования записей для их безопасности
func (rec *Record) DeepCopy() *Record {
	if rec == nil {
		return nil
	}
	clone := *rec
	clone.Content = slices.Clone(rec.Content)
	clone.Meta = maps.Clone(rec.Meta)
	clone.Vector = slices.Clone(rec.Vector)
	return &clone
}

// функция создания записи в коллекции
func (c *Collection) CreateRecord(ctx context.Context, rec *Record) error {
	if rec == nil {
		return errors.New("record pointer must not be nil")
	}
	if rec.ID == "" {
		return errors.New("ID must not be empty")
	}
	if len(rec.Vector) != int(c.VectorSize) {
		return errors.New("vector size must be the same as collection vector size")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}

	//глубокое копирование данных записи
	recClone := rec.DeepCopy()

	c.mu.Lock()
	defer c.mu.Unlock()

	//проверка на существование айди в коллекции
	if _, ok := c.records[recClone.ID]; ok {
		return errors.New("record ID must be unique")
	}

	//запись клона записи(ячейки) в мапе и слайсе
	c.records[recClone.ID] = recClone
	c.recordSlice = append(c.recordSlice, recClone)

	return nil
}

// TODO сделать страховку на уровне коллекции от пустых указателей
func (c *Collection) DeleteRecord(ctx context.Context, recID string) error {
	if recID == "" {
		return errors.New("ID must not be empty")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	//дублируем проверку отмены контекста
	if ctx.Err() != nil {
		return ctx.Err()
	}

	//проверка на существование айди в коллекции
	if _, ok := c.records[recID]; !ok {
		return errors.New("record does not exist")
	}

	//удаление  записи(ячейки) в мапе
	delete(c.records, recID)

	//удаление  записи(ячейки) в слайсе
	for ind, rec := range c.recordSlice {
		if rec.ID == recID {
			c.recordSlice = slices.Delete(c.recordSlice, ind, ind+1)
			break
		}
	}

	return nil
}

// функция редакта записей
func (c *Collection) EditRecord(ctx context.Context, rec *Record) error {
	if rec == nil {
		return errors.New("record pointer must not be nil")
	}
	if rec.ID == "" {
		return errors.New("ID must not be empty")
	}
	if len(rec.Vector) != int(c.VectorSize) {
		return errors.New("vector size must be the same as collection vector size")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}

	//глубокое копирование данных записи
	recClone := rec.DeepCopy()

	c.mu.Lock()
	defer c.mu.Unlock()

	//дублируем проверку отмены контекста
	if ctx.Err() != nil {
		return ctx.Err()
	}

	//проверка на существование айди в коллекции
	if _, ok := c.records[rec.ID]; !ok {
		return errors.New("record does not exist")
	}

	//запись клона записи(ячейки) в мапе
	c.records[rec.ID] = recClone
	//добавление записи(ячейки) в слайсе
	for ind, elem := range c.recordSlice {
		if elem.ID == rec.ID {
			c.recordSlice[ind] = recClone
			break
		}
	}

	return nil
}

//TODO: комменты написать
