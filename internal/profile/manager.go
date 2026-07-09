package profile

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func CreateProfile(name string, user string, project string) error {
	file, err := os.Create(filepath.Join("profiles", name+".yaml"))
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write([]byte("user: " + user + "\nproject: " + project))
	if err != nil {
		return err
	}
	return nil
}

func GetProfile(name string) error {
	data, err := os.ReadFile(filepath.Join("profiles", name+".yaml"))
	if err != nil {
		log.Fatal("Профиля с таким именем несуществует.")
	}

	var profile Config
	err = yaml.Unmarshal(data, &profile)
	if err != nil {
		return err
	}
	fmt.Printf("profile: %s\nuser: %s\nproject: %s\n", name, profile.User, profile.Project)
	return nil
}

func ListProfile() error {
	profiles, err := os.ReadDir("profiles")
	if err != nil {
		return err
	}
	fmt.Println("[LIST]")
	for _, profile := range profiles {
		profile, found := strings.CutSuffix(profile.Name(), ".yaml")
		if found {
			fmt.Println("- " + profile)
		}
	}

	return nil
}

func DeleteProfile(name string) error {
	err := os.Remove(filepath.Join("profiles", name+".yaml"))
	if err != nil {
		log.Fatal("Профиля с таким именем несуществует.")
	}
	return nil
}
