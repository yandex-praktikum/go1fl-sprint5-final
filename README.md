# Модуль фитнес-трекера

Модуль принимает данные о тренировках и прогулках, рассчитывает дистанцию, среднюю скорость и потраченные калории.

## Требования

Go 1.24.1+

## Сборка и запуск локально

```bash
go mod tidy

go build ./...

go run ./cmd/tracker

go build -o bin/tracker ./cmd/tracker
./bin/tracker
```

## Cтатический анализ и линтер

```bash
go vet ./...
gofmt -l .
gofmt -d .
gofmt -w .
gofmt -l .
```

## Тестирование проекта

Рядом с файлами, которые вы будете редактировать, находятся файлы с суффиксом _test.go. В них содержатся юнит-тесты, проверяющие корректность вашей реализации. Эти тесты автоматически запускаются на GitHub. Чтобы работа была зачтена, ваш код должен успешно проходить все тесты. Обратите внимание: изменять содержимое тестов запрещено.

Вы можете запускать тесты локально, выполнив следующие команды в корневой директории репозитория:

```bash
go mod tidy
go test -v ./...
go test -cover ./...
go test -v ./internal/trainings
go test -v ./internal/trainings -run 'TestSpentCaloriesSuite/TestParseTraining'
go test -v ./internal/daysteps -run 'TestDayStepsSuite/TestParsePackage'
```
