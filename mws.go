package main

import (
	"log"
	"mws-cli/internal/profile"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		log.Fatal("Вы ввели неправильную команду.\nДля справки введите 'mws help'")
	}
	if args[0] == "help" {
		profile.PrintHelp()
		os.Exit(0)
	}
	if len(args) < 2 || args[0] != "profile" {
		log.Fatal("Вы ввели неправильную команду.\nДля справки введите 'mws help'")
	}
	action, err := profile.ValidateAction(args[1])
	if err != nil {
		log.Fatalf("%v\nДля справки введите 'mws help'", err)
	}

	argsMap := profile.FilterArgs(args[2:])

	_, err = os.ReadDir("profiles")
	if err != nil {
		err := os.Mkdir("profiles", 0777)
		if err != nil {
			log.Fatal(err)
		}
	}

	switch action {
	case "create":
		if argsMap["name"] == "" || argsMap["user"] == "" || argsMap["project"] == "" {
			log.Fatal("Для использования команды 'profile create'," +
				" нужно обязательно указать аргумент --name=example --user=example --project=example")
		}
		err := profile.CreateProfile(argsMap["name"], argsMap["user"], argsMap["project"])
		if err != nil {
			log.Fatal(err)
		}
	case "get":
		if argsMap["name"] == "" {
			log.Fatal("Для использования команды 'profile get', нужно обязательно указать аргумент --name=example")
		}
		err := profile.GetProfile(argsMap["name"])
		if err != nil {
			log.Fatal(err)
		}
	case "list":
		err := profile.ListProfile()
		if err != nil {
			log.Fatal(err)
		}
	case "delete":
		if argsMap["name"] == "" {
			log.Fatal("Для использования команды 'profile delete'," +
				" нужно обязательно указать аргумент --name=example")
		}
		err := profile.DeleteProfile(argsMap["name"])
		if err != nil {
			log.Fatal(err)
		}
	}
}
