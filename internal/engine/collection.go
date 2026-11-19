package engine

import "errors"

func NewCollection(name string, vectorSize uint16, metricType MetricType) (*Collection, error) {
	if name == "" {
		return nil, errors.New("name must be not empty")
	}
	if vectorSize == 0 {
		return nil, errors.New("vector size must be not zero")
	}

	records := make([]Record, 0, 1000)

	return &Collection{
		Records:    records,
		Name:       name,
		VectorSize: vectorSize,
		MetricType: metricType,
	}, nil
}

//TODO: комменты написать
