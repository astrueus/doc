package daemon

import (
	"fmt"
	"os"
	"path/filepath"

	"git.itopcms.com/astrueus/doc/internal/app"
	cfg "git.itopcms.com/astrueus/doc/internal/config"
	"git.itopcms.com/astrueus/doc/internal/controller"
	"git.itopcms.com/astrueus/doc/internal/logging"
	"git.itopcms.com/astrueus/doc/internal/middleware"
	"git.itopcms.com/astrueus/doc/internal/router"
	"github.com/beego/beego/v2/core/logs"
	"github.com/beego/beego/v2/server/web"
	"github.com/kardianos/service"
)

type Daemon struct {
	config *service.Config
	errs   chan error
}

func NewDaemon() *Daemon {

	config := &service.Config{
		Name:             "docd",                                  //服务显示名称
		DisplayName:      "Doc service",                           //服务名称
		Description:      "A document online management program.", //服务描述
		WorkingDirectory: cfg.WorkingDirectory,
		Arguments:        os.Args[1:],
	}

	return &Daemon{
		config: config,
		errs:   make(chan error, 100),
	}
}

func (d *Daemon) Config() *service.Config {
	return d.config
}
func (d *Daemon) Start(s service.Service) error {

	go d.Run()
	return nil
}

func (d *Daemon) Run() {

	app.ResolveCommand(d.config.Arguments)

	app.RegisterFunction()

	app.RegisterAutoLoadConfig()

	app.RegisterError()

	web.ErrorController(&controller.ErrorController{})

	middleware.Register()
	router.Init()

	f, err := filepath.Abs(os.Args[0])

	if err != nil {
		f = os.Args[0]
	}

	fmt.Printf("Doc version => %s\nbuild time => %s\nstart directory => %s\n%s\n", cfg.VERSION, cfg.BUILD_TIME, f, cfg.GO_VERSION)

	web.Run()
}

func (d *Daemon) Stop(s service.Service) error {
	logging.Flush()
	if service.Interactive() {
		os.Exit(0)
	}
	return nil
}

func Install() {
	d := NewDaemon()
	d.config.Arguments = os.Args[3:]

	s, err := service.New(d, d.config)

	if err != nil {
		logs.Error("Create service error => ", err)
		os.Exit(1)
	}
	err = s.Install()
	if err != nil {
		logs.Error("Install service error:", err)
		os.Exit(1)
	} else {
		logs.Info("Service installed!")
	}

	os.Exit(0)
}

func Uninstall() {
	d := NewDaemon()
	s, err := service.New(d, d.config)

	if err != nil {
		logs.Error("Create service error => ", err)
		os.Exit(1)
	}
	err = s.Uninstall()
	if err != nil {
		logs.Error("Install service error:", err)
		os.Exit(1)
	} else {
		logs.Info("Service uninstalled!")
	}
	os.Exit(0)
}

func Restart() {
	d := NewDaemon()
	s, err := service.New(d, d.config)

	if err != nil {
		logs.Error("Create service error => ", err)
		os.Exit(1)
	}
	err = s.Restart()
	if err != nil {
		logs.Error("Install service error:", err)
		os.Exit(1)
	} else {
		logs.Info("Service Restart!")
	}
	os.Exit(0)
}
