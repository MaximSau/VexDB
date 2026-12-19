package engine

import "sync"

type ContentType uint8
type MetricType uint8

// константные типы данных для декода из ячейки
const (
	ByteContentType ContentType = iota + 1
	StringContentType
	PhotoContentType
	JsonContentType
)

//тип метрик для поиска сходства между векторами
const (
	MetricTypeCosine MetricType = iota + 1
	MetricTypeL2
)

//структура вектора, срез чисел с плавающей точкой,как правило от -1 до 1, бывают искл.
type Vector []float32

//ВСЕ СТРУКТУРЫ ОТСОРТИРОВАННЫ В УБЫАЮЩЕМ ПОРЯДКЕ,ТК КОМПИЛЯТОРУ ЛЕГЧЕ РАБОТАТЬ С ТАКИМ ФОРМАТОМ!!!

// структура ячейки коллекции
type Record struct {
	ID          string         // id ячейки, НЕ ПУТАТЬ С ИНДЕКСОМ ЯЧЕЙКИ! поступает во время запроса на создание ячейки
	Vector      Vector         //вектор Collection.VectorSize-мерности, обычно соответствует данным, позволяет быстро искать совпадения, будет нормализован
	Content     []byte         //сами данные
	Meta        map[string]any // (опционально) метаданные для фильтрации
	ContentType ContentType    //тип данных (см выше)
}

// структура коллекции
type Collection struct {
	mu          sync.RWMutex       // мьютекс для избежания конфликтов записи и чтения
	records     map[string]*Record // мапа записей вида записей айди -> ключ
	recordSlice []*Record
	Name        string
	VectorSize  uint16     // мерность векторов для коллекции, в коллекцию можно добавлять данные только той мерности, которая указана в этом параметре
	MetricType  MetricType //тип метрики совпадения векторов
}

type Database struct {
	mu sync.RWMutex // мьютекс для избежания конфликтов записи и чтения

	collections map[string]*Collection //TODO: сделать мапу вместо слайса, чтобы хранить ключ -> коллекция

	Config *DatabaseConfig //  конфиг для бд с данными
}
