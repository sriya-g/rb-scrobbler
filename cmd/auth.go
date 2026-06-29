/* This set of functions deals with getting and saving the
session key in a cross OS manner */

package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

func getConfigDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "rb-scrobbler"), nil
}

func getKeyFilePath() (string, error) {
	configDir, err := getConfigDir()
	return filepath.Join(configDir, "rb-scrobbler.key"), err
}

func getListenBrainzKeyFilePath() (string, error) {
	configDir, err := getConfigDir()
	return filepath.Join(configDir, "listenbrainz.key"), err
}

/* Open saved key from disk */
func getSavedKey() (string, error) {
	keyPath, err := getKeyFilePath()
	if err != nil {
		return "", err
	}

	keyFile, err := os.Open(keyPath)
	if err != nil {
		return "", err
	}
	defer keyFile.Close()

	keyInBytes, err := io.ReadAll(keyFile)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(keyInBytes)), nil
}

/* Open saved ListenBrainz key from disk */
func getListenBrainzKey() (string, error) {
	keyPath, err := getListenBrainzKeyFilePath()
	if err != nil {
		return "", err
	}

	keyFile, err := os.Open(keyPath)
	if err != nil {
		return "", err
	}
	defer keyFile.Close()

	keyInBytes, err := io.ReadAll(keyFile)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(keyInBytes)), nil
}

