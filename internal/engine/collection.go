package engine

import (
	"context"
	"errors"
	"maps"
	"slices"
)

func NewCollection(name string, vectorSize uint16, metricType MetricType) (*Collection, error) {
	if name == "" {
		return nil, errors.New("name must be not empty")
	}
	if vectorSize == 0 {
		return nil, errors.New("vector size must be not zero")
	}

	records := make([]*Record, 0, 1000)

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

func (c *Collection) CreateRecord(ctx context.Context, rec *Record) error {
	if rec == nil {
		return errors.New("record pointer must be not nil")
	}
	if rec.ID == "" {
		return errors.New("ID must be not empty")
	}
	if len(rec.Vector) != int(c.VectorSize) {
		return errors.New("vector size must be the same as collection vector size")
	}

	c.mu.Lock()

	//TODO: проверка на существование айди в коллекции (именно в этом месте!!!)

	c.records = append(c.records, rec.DeepCopy())
	defer c.mu.Unlock()
	return nil
}

//TODO: комменты написать
