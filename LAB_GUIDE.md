# Пошаговое выполнение лабораторной работы: CI для Go Calculator

Инструкция рассчитана на GitHub и Windows PowerShell, но Git-команды также подходят для Git Bash и терминала VS Code.

## 1. Создать репозиторий на GitHub

1. Откройте https://github.com и войдите в аккаунт.
2. Нажмите **New repository**.
3. Название: `go-calculator`.
4. Описание: `Простой калькулятор сложения на Go с CI GitHub Actions`.
5. Выберите Public (для публичного учебного репозитория) или Private.
6. На первом этапе не добавляйте README, `.gitignore` и лицензию: они уже есть в подготовленном проекте.
7. Нажмите **Create repository**.

## 2. Отправить исходный проект в main

1. Распакуйте архив `go-calculator.zip`.
2. Откройте папку `go-calculator` в VS Code.
3. Откройте встроенный терминал VS Code (**Terminal → New Terminal**).
4. Выполните команды ниже. Вместо `USERNAME` укажите свой логин GitHub:

```bash
git init -b main
git add .
git commit -m "feat: add Go calculator"
git remote add origin https://github.com/USERNAME/go-calculator.git
git push -u origin main
```

Если Git сообщает, что имя и email не настроены, задайте их:

```bash
git config --global user.name "Ваше имя"
git config --global user.email "your-email@example.com"
```

После настройки повторите `git commit` и `git push`.

## 3. Проверить локальный запуск и тесты

Из корневой папки проекта выполните:

```bash
go version
go run .
go test -v -race ./...
go vet ./...
go build ./...
```

Все команды должны завершиться без ошибок. В проекте используется модуль `example.com/go-calculator`, а основной файл импортирует пакет как `example.com/go-calculator/calculator`. Не меняйте только одну из этих строк: путь импорта должен соответствовать строке `module` в `go.mod`.

## 4. Проверить GitHub Actions на main

1. Откройте репозиторий на GitHub.
2. Перейдите во вкладку **Actions**.
3. Откройте запуск **Go CI** с последним коммитом.
4. Проверьте задачи **Tests and build** и **Generate documentation**.
5. Внутри задачи **Tests and build** откройте логи шагов форматирования, `go vet`, тестов и сборки.
6. Внизу успешного запуска найдите **Artifacts** и скачайте `api-documentation`. Внутри находится автоматически сгенерированный `API.md`.

Зелёная галочка означает успешное завершение. Красный крест означает ошибку: откройте неудачный шаг и изучите текст лога.

## 5. Создать ветку development и внести новую функцию

Создадим функцию вычитания как новое развитие калькулятора. Основная ветка `main` пока останется с исходной версией сложения.

```bash
git switch -c development
```

Создайте файл `calculator/subtract.go`:

```go
package calculator

// Subtract возвращает разность двух чисел.
func Subtract(a, b float64) float64 {
    return a - b
}
```

Создайте файл `calculator/subtract_test.go`:

```go
package calculator

import "testing"

func TestSubtract(t *testing.T) {
    tests := []struct {
        name string
        a, b float64
        want float64
    }{
        {name: "положительные числа", a: 9, b: 4, want: 5},
        {name: "отрицательный результат", a: 3, b: 8, want: -5},
        {name: "отрицательные числа", a: -5, b: -2, want: -3},
    }

    for _, test := range tests {
        t.Run(test.name, func(t *testing.T) {
            if got := Subtract(test.a, test.b); got != test.want {
                t.Errorf("Subtract(%v, %v) = %v; ожидается %v", test.a, test.b, got, test.want)
            }
        })
    }
}
```

Затем проверьте и отправьте изменения:

```bash
gofmt -w calculator
go test -v -race ./...
git add .
git commit -m "feat: add subtraction and tests"
git push -u origin development
```

После `push` откройте **Actions** и убедитесь, что CI запустился именно для ветки `development` и завершился успешно.

## 6. Создать Pull Request из development в main

1. Откройте вкладку **Pull requests**.
2. Нажмите **New pull request**.
3. В поле **base** выберите `main`, в поле **compare** — `development`.
4. Убедитесь, что отображаются два новых файла: `subtract.go` и `subtract_test.go`.
5. Нажмите **Create pull request**.
6. Дождитесь окончания проверок GitHub Actions. В PR должна отображаться успешная проверка **Tests and build**.

## 7. Включить обязательную проверку и автоматическое слияние

Чтобы GitHub разрешил автоматическое слияние только после CI, настройте защиту `main`.

1. В репозитории откройте **Settings → General**.
2. Найдите раздел **Pull Requests** и включите **Allow auto-merge**.
3. В **Settings → Rules → Rulesets** (или **Settings → Branches**, в зависимости от интерфейса) создайте правило для ветки `main`.
4. Включите требование **Require a pull request before merging** и **Require status checks to pass**.
5. В списке проверок выберите проверку **Tests and build**. Если она ещё не отображается, сначала дождитесь хотя бы одного завершённого запуска CI, затем вернитесь к настройке.
6. Сохраните правило.
7. Вернитесь в Pull Request. В меню слияния нажмите **Enable auto-merge** и подтвердите.

GitHub сольёт PR автоматически, когда обязательные проверки и остальные заданные требования будут выполнены. Если автоматическое слияние недоступно для выбранного типа репозитория или тарифа, дождитесь зелёных проверок и выполните **Merge pull request** вручную — проверка CI всё равно будет продемонстрирована.

## 8. Создать ветку release и подготовить версию

После успешного слияния обновите `main` и создайте ветку выпуска:

```bash
git switch main
git pull origin main
git switch -c release
```

Создайте в корне файл `VERSION` со строкой:

```text
1.0.0
```

Отправьте ветку:

```bash
git add VERSION
git commit -m "chore: prepare release 1.0.0"
git push -u origin release
```

Проверьте во вкладке **Actions**, что CI запустился для `release` и прошёл успешно.

## 9. Создать и отправить тег версии

После успешной проверки создайте аннотированный тег и отправьте его на GitHub:

```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

Вкладка **Actions** покажет запуск CI по тегу. Для оформления релиза можно открыть **Releases → Draft a new release**, выбрать тег `v1.0.0`, добавить описание и нажать **Publish release**.

## 10. Проверить автоматическую генерацию документации

1. Внесите изменение в комментарий функции, например в `calculator/add.go`.
2. Сохраните файл, сделайте коммит и отправьте его в текущую рабочую ветку.
3. Дождитесь запуска workflow **Go CI**.
4. Откройте задачу **Generate documentation** и убедитесь, что шаг `Сгенерировать API-документацию` завершился успешно.
5. Скачайте артефакт **api-documentation** внизу страницы запуска и откройте `API.md`.

В репозитории лежат исходные файлы документации (`docs/README.md` и `docs/API.md`). Workflow заново генерирует актуальный `API.md` при каждом запуске и прикладывает свежую копию к запуску как артефакт. Генерация артефакта сама по себе не создаёт commit в репозитории.

## 11. Что показать в отчёте

Сделайте скриншоты следующих результатов:

1. Главная страница GitHub-репозитория с названием и описанием.
2. Структура файлов проекта, особенно `.github/workflows/main.yml`.
3. Вкладка **Actions** с успешным запуском CI для `main`.
4. Логи успешных шагов `go vet`, `go test -v -race ./...` и `go build ./...`.
5. Ветка `development` и коммиты с новой функцией вычитания.
6. Успешный запуск CI для `development`.
7. Pull Request из `development` в `main` с пройденными проверками и результатом слияния.
8. Ветка `release`, файл `VERSION` и успешный запуск CI.
9. Тег `v1.0.0` или опубликованный GitHub Release.
10. Задача **Generate documentation** и скачанный артефакт `api-documentation`.

## 12. Завершение работы

Убедитесь, что в `main` присутствует функция вычитания после слияния, тесты проходят, ветка `release` отправлена, тег `v1.0.0` опубликован, а документация доступна в репозитории и в артефактах CI. В отчёте кратко опишите настройку workflow и приложите скриншоты.
