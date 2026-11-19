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
type vector []float32

//ВСЕ СТРУКТУРЫ ОТСОРТИРОВАННЫ В УБЫАЮЩЕМ ПОРЯДКЕ,ТК КОМПИЛЯТОРУ ЛЕГЧЕ РАБОТАТЬ С ТАКИМ ФОРМАТОМ!!!

// структура ячейки коллекции
type Record struct {
	Vector      vector         //вектор Collection.VectorSize-мерности, обычно соответствует данным, позволяет быстро искать совпадения, будет нормализован
	Content     []byte         //сами данные
	Meta        map[string]any // (опционально) метаданные для фильтрации
	Id          string         // id ячейки, НЕ ПУТАТЬ С ИНДЕКСОМ ЯЧЕЙКИ! поступает во время запроса на создание ячейки
	ContentType uint8          //тип данных (см выше)
}

// структура коллекции
type Collection struct {
	Mu         sync.RWMutex // мьютекс для избежания конфликтов записи и чтения
	Records    []Record     // слайс записей
	Name       string
	VectorSize uint16     // мерность векторов для коллекции, в коллекцию можно добавлять данные только той мерности, которая указана в этом параметре
	MetricType MetricType //тип метрики совпадения векторов
}

type Database struct {
	Collections []Collection
	Config      *DatabaseConfig //  конфиг для бд с данными
}
