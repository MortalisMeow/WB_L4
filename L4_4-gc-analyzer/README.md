# GC Analyzer

HTTP-сервис для мониторинга сборщика мусора и памяти Go.

## Запуск

make run

Или:
go build -o gc-analyzer
./gc-analyzer -port 8080

## Эндпоинты

### Human-readable статистика
curl http://localhost:8080/

### Prometheus метрики
curl http://localhost:8080/metrics

### Изменить GC percent
curl -X POST http://localhost:8080/gc/percent?value=50

### Запустить GC принудительно
curl -X POST http://localhost:8080/gc/now

## Демо-сервер для генерации нагрузки

go run demo/main.go

curl http://localhost:8081/load
curl http://localhost:8081/load-heavy

## Метрики Prometheus

- go_gc_count — количество сборок мусора
- go_gc_pause_total_seconds — общее время пауз GC
- go_gc_last_time_seconds — время последней сборки
- go_memory_alloc_bytes — выделенная память
- go_memory_total_alloc_bytes — всего выделено (кумулятивно)
- go_memory_total_free_bytes — всего освобождено
- go_memory_heap_objects — количество объектов в куче
- go_gc_analyzer_uptime_seconds — аптайм сервиса

## Пример использования с Prometheus

Добавить в prometheus.yml:

scrape_configs:
- job_name: 'gc-analyzer'
  static_configs:
    - targets: ['localhost:8080']