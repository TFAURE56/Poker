package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// Version actuelle de l'application
const appVersion = "0.0.1"

// Infos du dépôt GitHub
const (
	owner     = "TFAURE56"
	repo      = "poker-app"
	assetName = "PokerApp.exe" // le nom exact du fichier dans la release
)

// Structure correspondant à la réponse de l’API GitHub
type Release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// Récupère la dernière release depuis GitHub
func getLatestRelease() (*Release, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", owner, repo)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de la requête : %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("réponse inattendue de l’API GitHub : %d", resp.StatusCode)
	}

	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("erreur de décodage JSON : %v", err)
	}

	return &release, nil
}

// Télécharge le fichier depuis une URL donnée
func downloadFile(url, filename string) error {
	fmt.Println("Téléchargement de la mise à jour...")
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("erreur téléchargement : %d", resp.StatusCode)
	}

	out, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return err
	}

	fmt.Println("Mise à jour téléchargée :", filename)
	return nil
}

func main() {
	fmt.Println("=== Vérification de mise à jour ===")
	fmt.Println("Version actuelle :", appVersion)

	release, err := getLatestRelease()
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}

	if release.TagName != appVersion {
		fmt.Printf("Nouvelle version trouvée : %s\n", release.TagName)
		var downloadURL string
		for _, asset := range release.Assets {
			if asset.Name == assetName {
				downloadURL = asset.BrowserDownloadURL
				break
			}
		}

		if downloadURL == "" {
			fmt.Println("⚠️ Aucun fichier de mise à jour trouvé dans la release.")
			return
		}

		if err := downloadFile(downloadURL, assetName); err != nil {
			fmt.Println("Erreur de téléchargement :", err)
			return
		}

		fmt.Println("✅ Mise à jour terminée. Relancez l'application.")
	} else {
		fmt.Println("✅ L'application est à jour.")
	}

	// Attendre une entrée utilisateur avant de quitter
	fmt.Println("Appuyez sur Entrée pour quitter...")
	fmt.Scanln()
}
