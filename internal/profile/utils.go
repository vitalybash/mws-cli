package profile

import (
	"errors"
	"fmt"
	"strings"
)

var Actions = [...]string{"create", "delete", "get", "list", "help"}

func ValidateAction(arg string) (string, error) {
	for _, a := range Actions {
		if a == arg {
			return a, nil
		}
	}
	return "", errors.New("Операция " + arg + " несуществует.")
}

func FilterArgs(args []string) map[string]string {
	argMap := make(map[string]string)
	for _, arg := range args {
		if strings.HasPrefix(arg, "--") {
			arg, _ = strings.CutPrefix(arg, "--")
			key, value, _ := strings.Cut(arg, "=")
			argMap[key] = value
		}
	}
	return argMap
}

func PrintHelp() {
	helpText := `MWS CLI - утилита для управления профилями проектов.

Использование:
  mws <command> [flags]

Доступные команды:
  profile create   Создать новый профиль. Требует флаги --name, --user, --project.
  profile get      Показать данные профиля. Требует флаг --name.
  profile list     Вывести список всех существующих профилей.
  profile delete   Удалить указанный профиль. Требует флаг --name.
  help             Показать эту справку.

Примеры использования:
  ./mws profile create --name=test --user=example --project=new-project
  ./mws profile get --name=test
  ./mws profile list
  ./mws profile delete --name=test`

	fmt.Println(helpText)
}
