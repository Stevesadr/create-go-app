package main

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

var dirs = []string{
	"cmd",
	"tests/integration",
	"tests/unit",
	"services",
	"scripts",
	"pkg",
	"logs/log.log",
	"docs",
	"docker",
	"data/db",
	"data/cache",
	"data/models",
	"constants",
	"config",
	"common",
	"api/handler",
	"api/helper",
	"api/middleware",
	"api/validations",
	"api/routers",
}

var files = []string{
	"cmd/main.go",
	"api/api.go",
	"config/config.go",
	"config/config-development.yml",
	"docker/docker-compose.yml",
}
//go:embed template/*
var templateFS embed.FS

func main(){
	if len(os.Args) < 2{
		fmt.Println("Usage: create-go-app <project-name>")
		os.Exit(1)
	}
	projectName := os.Args[1]

	for _, dir:= range dirs{
		path := filepath.Join(projectName, dir)
		os.MkdirAll(path, 0755)

		gitkeep, _:= os.Create(filepath.Join(path, ".gitkeep"))
		gitkeep.Close()
	}

	for _, file:= range files{
		path := filepath.Join(projectName, file)
		os.MkdirAll(filepath.Dir(path), 0755)
		f, _:= os.Create(path)

		switch file{
		case "cmd/main.go":
			f.WriteString(`package main
				
import "fmt"

func main(){
	fmt.Println("` + projectName + ` running... ")
}
				
			`)
			defer f.Close()
		}
	}

	err := createFileFromTemplate(projectName, "template/docker-compose.yml", "docker/docker-compose.yml")
	if err != nil {
		fmt.Println("error creating docker compose", err)
	}

	err = createFileFromTemplate(projectName, "template/config/config.go", "config/config.go")
	if err != nil {
		fmt.Println("error creating config file", err)
	}

	err = createFileFromTemplate(projectName, "template/config/config-development.yml", "config/config-development.yml")
	if err != nil {
		fmt.Println("error creating config development file", err)
	}


	cmd := exec.Command("go", "mod", "init", "github.com/stevesadr/" + projectName)
	cmd.Dir = projectName
	cmd.Run()

	fmt.Printf("✅ Project %s created!\n", projectName)
}

func createFileFromTemplate(projectName, src, dst string) error{
	data, err := templateFS.ReadFile(src)
	if err != nil{
		return err
	}

	fullDis := filepath.Join(projectName, dst)
	err = os.MkdirAll(filepath.Dir(fullDis), 0755)
	if err != nil{
		return err
	}

	return os.WriteFile(fullDis, data, 0644)
}