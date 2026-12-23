package main

import (
	"fmt"
	"os"
	_ "time/tzdata"

	"git.itopcms.com/astrueus/doc/internal/cli"
	"git.itopcms.com/astrueus/doc/internal/cli/daemon"
	"git.itopcms.com/astrueus/doc/internal/logging"
	_ "github.com/beego/beego/v2/server/web/session/memcache"
	_ "github.com/beego/beego/v2/server/web/session/mysql"
	_ "github.com/beego/beego/v2/server/web/session/redis"
	"github.com/joho/godotenv"
	"github.com/kardianos/service"
	_ "github.com/mattn/go-sqlite3"
)

func init() {
	cli.StartWebServer = func(flagArgs []string) error {
		d := daemon.NewDaemon()
		d.Config().Arguments = flagArgs
		s, err := service.New(d, d.Config())
		if err != nil {
			return fmt.Errorf("create service: %w", err)
		}
		if err := s.Run(); err != nil {
			return fmt.Errorf("启动程序失败 -> %w", err)
		}
		return nil
	}
}

func main() {
	// Optional local env overrides (ignored if files missing).
	_ = godotenv.Load(".env", ".env.local")

	// System service management bypasses cobra to keep old scripts working:
	//   doc service install|remove|restart
	if len(os.Args) >= 3 && os.Args[1] == "service" {
		switch os.Args[2] {
		case "install":
			daemon.Install()
		case "remove":
			daemon.Uninstall()
		case "restart":
			daemon.Restart()
		default:
			fmt.Fprintf(os.Stderr, "unknown service command: %s\n", os.Args[2])
			os.Exit(1)
		}
	}

	err := cli.Execute()
	logging.Flush()
	if err != nil {
		os.Exit(1)
	}
}
