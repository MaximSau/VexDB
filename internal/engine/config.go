package engine

type WALMode uint8

// режим записи данных на диск, по умолчанию 0, при асинке есть риск потерять данные за секунду до отключения сервака с бд
const (
	asyncWALMode WALMode = iota + 1
	syncWALMode
)

type DatabaseConfig struct {
	Name    string
	Port    uint32
	WALMode WALMode
}
