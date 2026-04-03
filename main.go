package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"

	"github.com/goteleport-interview/fs4/api"
)

const listenPort = 8080
const certFile = "cert-key/teleport-server.crt"
const keyFile = "cert-key/teleport-server.key"

//go:embed web/dist
var assets embed.FS

func main() {
	webassets, err := fs.Sub(assets, "web/dist")
	if err != nil {
		log.Fatalln("could not embed webassets", err)
	}

	s, err := api.NewServer(webassets)
	if err != nil {
		log.Fatalln(err)
	}

	//log.Fatalln(s.ListenAndServe(fmt.Sprintf("localhost:%d", listenPort)))
	address := fmt.Sprintf("localhost:%d", listenPort)
	log.Fatalln(s.ListenAndServeTLS(address, certFile, keyFile))

}
