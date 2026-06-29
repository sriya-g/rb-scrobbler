package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jeselnik/rb-scrobbler/internal/logFile"
	"github.com/jeselnik/rb-scrobbler/internal/track"
	"github.com/twoscott/gobble-fm/session"
)

const SECONDS_IN_HOUR = 3600

func main() {
	logPath := flag.String("f", "", "Path to .scrobbler.log")
	offset := flag.Float64("o", 0,
		"Time difference from UTC (format +10 or -10.5)")
	nonInteractive := flag.String("n", "",
		`Non Interactive Mode:
Automatically ("keep", "delete" or "delete-on-success") at end of program`)
	auth := flag.Bool("auth", false, "First Time Authentication")
	colours := flag.Bool("c", true,
		"Terminal Colours")
	batch := flag.Bool("batch", true, "Batch Scrobbling")
	service := flag.String("service", "lastfm", "Scrobbling service to use ('lastfm', 'listenbrainz', or 'both')")
	flag.Parse()

	if *service != "lastfm" && *service != "listenbrainz" && *service != "both" {
		fmt.Println("Invalid service specified. Choose from 'lastfm', 'listenbrainz', or 'both'.")
		os.Exit(1)
	}

	fm := session.NewClient(API_KEY, API_SECRET)
	fm.UserAgent = "rb-scrobbler (https://github.com/jeselnik/rb-scrobbler)"

	/* First time Authentication */
	if *auth {
		if *service == "lastfm" || *service == "both" {
			/* https://www.last.fm/api/desktopauth */

			/* Create folder to store session key */
			configDir, err := getConfigDir()
			if err != nil {
				log.Fatal(err)
			}

			err = os.Mkdir(configDir, 0700)
			if err != nil && !errors.Is(err, os.ErrExist) {
				log.Fatal(err)
			}

			/* "Step 2" */
			token, err := fm.Auth.Token()
			if err != nil {
				log.Fatal(err)
			}

			/* Step 3 */
			authURL := fm.AuthTokenURL(token)
			fmt.Printf("Go to %q, allow access and press ENTER\n", authURL)
			reader := bufio.NewReader(os.Stdin)
			reader.ReadString('\n')

			/* "Step 4" */
			loginErr := fm.TokenLogin(token)
			if loginErr != nil {
				log.Fatal(loginErr)
			}

			sessionKey := fm.SessionKey
			/* Save session key in $CONFIG/rb-scrobbler */
			keyPath, err := getKeyFilePath()
			if err != nil {
				log.Fatal(err)
			}

			err = os.WriteFile(keyPath, []byte(sessionKey), 0600)
			if err != nil {
				log.Fatal(err)
			}

			fmt.Println("Last.fm user successfully authenticated.")
		}

		if *service == "listenbrainz" || *service == "both" {
			configDir, err := getConfigDir()
			if err != nil {
				log.Fatal(err)
			}

			err = os.Mkdir(configDir, 0700)
			if err != nil && !errors.Is(err, os.ErrExist) {
				log.Fatal(err)
			}

			fmt.Println("Please retrieve your User Token from https://listenbrainz.org/settings/")
			fmt.Print("Enter your ListenBrainz User Token: ")
			reader := bufio.NewReader(os.Stdin)
			token, err := reader.ReadString('\n')
			if err != nil {
				log.Fatal(err)
			}
			token = strings.TrimSpace(token)
			if token == "" {
				log.Fatal("Token cannot be empty")
			}

			keyPath, err := getListenBrainzKeyFilePath()
			if err != nil {
				log.Fatal(err)
			}

			err = os.WriteFile(keyPath, []byte(token), 0600)
			if err != nil {
				log.Fatal(err)
			}

			fmt.Println("ListenBrainz token successfully saved.")
		}

		if *logPath == "" {
			os.Exit(0)
		}
	}

	if *logPath == "" {
		fmt.Println("File (-f) cannot be empty!")
		os.Exit(1)
	}

	/* When given a file, start executing here */
	offsetSec := *offset * SECONDS_IN_HOUR

	tracks, err := logFile.ImportLog(logPath, offsetSec, colours)
	if err != nil {
		log.Fatal(err)
	}

	success := 0
	fail := 0
	total := len(tracks)

	if *service == "lastfm" || *service == "both" {
		/* Login here, after tracks have been parsed and are ready to send */
		sessionKey, err := getSavedKey()
		if err != nil {
			log.Fatal(err)
		}
		fm.SetSessionKey(sessionKey)

		if *service == "both" {
			fmt.Println("Scrobbling to Last.fm...")
		}
		lSuccess, lFail := track.Scrobble(fm, tracks, colours, batch)
		success += lSuccess
		fail += lFail
	}

	if *service == "listenbrainz" || *service == "both" {
		lbToken, err := getListenBrainzKey()
		if err != nil {
			log.Fatal(err)
		}

		if *service == "both" {
			fmt.Println("Scrobbling to ListenBrainz...")
		}
		lbSuccess, lbFail := track.ScrobbleListenBrainz(lbToken, tracks, colours, batch)
		success += lbSuccess
		fail += lbFail
	}

	if *service == "both" {
		total *= 2
	}

	fmt.Printf("\nFinished: %d tracks scrobbled, %d failed, %d total\n",
		success, fail, total)

	/* Handling of file (manual/non interactive delete/keep) */
	os.Exit(logFile.HandleFile(nonInteractive, logPath, fail))
}

