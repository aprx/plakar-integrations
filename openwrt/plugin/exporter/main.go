package main

import (
	"os"

	"github.com/PlakarKorp/integration-sdk/server"

	connector "github.com/aprx/plakar-integrations/openwrt"
)

func main() {
	server.EntrypointExporter(connector.NewExporter, os.Args)
}
