package main

import (
	"fmt"
	"log"

	"github.com/blang/semver"
	"github.com/rhysd/go-github-selfupdate/selfupdate"
)

const version = "0.0.1"

func main() {

	// Message de lancement de l'application
	log.Println("Lancement de l'application version", version)

	v := semver.MustParse(version)
	latest, err := selfupdate.UpdateSelf(v, "username/reponame")

	// Print version github
	fmt.Printf("Version GitHub : %s\n", latest.Version)
	// Print version locale
	fmt.Printf("Version locale : %s\n", v)

	if err != nil {
		log.Println("Mise à jour échouée:", err)
		return
	}
	if latest.Version.Equals(v) {
		log.Println("Application à jour :", version)
	} else {
		log.Println("Mise à jour effectuée :", latest.Version)
		log.Println("Release note :\n", latest.ReleaseNotes)
	}

	// Attendre une entrée utilisateur pour fermer l'application
	log.Println("Appuyez sur Entrée pour fermer l'application...")
	var input string
	_, _ = fmt.Scanln(&input)
}
