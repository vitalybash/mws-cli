# MWS CLI

Консольная утилита для управления профилями проектов. Профиль хранит связку `user` + `project` и сохраняется в виде YAML-файла в локальной папке `profiles`.

## Возможности

- **create** - создать новый профиль
- **get** - показать данные профиля
- **list** - вывести список всех существующих профилей
- **delete** - удалить профиль
- **help** - показать справку по командам

## Установка

Требуется установленный Go (1.26+).

`linux`
```bash
git clone https://github.com/vitalybash/mws-cli.git
cd mws-cli
go build -o mws .
```
`Windows`
```PowerShell
git clone https://github.com/vitalybash/mws-cli.git
cd mws-cli
go build -o mws.exe .
```

После сборки в текущей директории появится исполняемый файл `mws`.

## Использование

Общий формат команды:

```bash
mws <command> [flags]
```

При первом запуске любой команды `profile *` автоматически создаётся папка `profiles/`, в которой хранятся файлы профилей.

### profile create

Создаёт новый профиль. Обязательные флаги: `--name`, `--user`, `--project`.

```bash
./mws profile create --name=test --user=example --project=new-project
```

### profile get

Выводит данные указанного профиля. Обязательный флаг: `--name`.

```bash
./mws profile get --name=test
```

Пример вывода:

```
profile: test
user: example
project: new-project
```

### profile list

Выводит список имён всех сохранённых профилей.

```bash
./mws profile list
```

### profile delete

Удаляет указанный профиль. Обязательный флаг: `--name`.

```bash
./mws profile delete --name=test
```

### help

Показывает справку по всем командам.

```bash
./mws help
```

## Формат хранения профиля

Каждый профиль сохраняется как отдельный YAML-файл `profiles/<name>.yaml`:

```yaml
user: example
project: new-project
```

## Обработка ошибок

- При неизвестной команде или отсутствии обязательных флагов утилита выводит сообщение об ошибке и подсказку `Для справки введите 'mws help'`.
- При попытке получить или удалить несуществующий профиль возвращается ошибка чтения/удаления файла.


