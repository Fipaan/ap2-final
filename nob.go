package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	nob "github.com/Fipaan/nob.go"
)

const BUILD_FOLDER = ".build"

func unreachable(format string, a ...any) {
	fmt.Printf(fmt.Sprintf("ABORT: %s\n", format), a...)
	os.Exit(1)
}

type Service struct {
	Name     string
	DB_User  string
	DB_Host  string
	DB_Port  uint
	DB_Name  string
	WithPass bool
}

func (s Service) Path() string {
	return filepath.Join(nob.ProgramDir(), fmt.Sprintf("%v-service", s.Name))
}
func (s Service) TmpName() string {
	return fmt.Sprintf("%v-cleaned", s.Name)
}
func (s Service) TmpPath() string {
	return filepath.Join(nob.ProgramDir(), BUILD_FOLDER, s.TmpName())
}
func (s Service) ProtoTmpName() string {
	return fmt.Sprintf("%v-proto", s.Name)
}
func (s Service) MigPath() string {
	return filepath.Join(s.Path(), "migrations")
}
func (s Service) ProtoPath() string {
	return "proto"
}
func (s Service) ProtoFile() string {
	return filepath.Join(s.ProtoPath(), fmt.Sprintf("%v.proto", s.Name))
}
func (s Service) ProtoOutFolder() string {
	return fmt.Sprintf("%vpb", s.Name)
}
func (s Service) ProtoOutPath() string {
	return filepath.Join(s.ProtoPath(), s.ProtoOutFolder())
}
func (s Service) DB_ActualName() string {
	if s.DB_Name != "" { return s.DB_Name }
	return fmt.Sprintf("%v_db", s.Name)
}

var SERVICES = []Service{
	{Name: "user",   DB_User: "postgres", DB_Host: nob.TryEnv("DB_HOST", "localhost")},
	{Name: "admin",  DB_User: "postgres", DB_Host: nob.TryEnv("DB_HOST", "localhost")},
	{Name: "fandom", DB_User: "postgres", DB_Host: nob.TryEnv("DB_HOST", "localhost")},
}

func listServices() {
	fmt.Printf("Services:\n")
	for _, s := range SERVICES {
		fmt.Printf("  %v\n", s.Name)
	}
}

type Log_Kind uint8
const (
	INFO  Log_Kind = iota
	ERROR
)
func (kind Log_Kind) Prefix() string {
	prefix := ""
	switch kind {
	case INFO:  prefix = "INFO"
	case ERROR: prefix = "ERROR"
	default:    unreachable("Log_Kind")
	}
	return prefix
}

func (kind Log_Kind) logfn(format string, a ...any) {
	format_ := fmt.Sprintf("%s: %s\n", kind.Prefix(), format)
	fmt.Printf(format_, a...)
}

func syncConfig(cmd *nob.Cmd, name string) error {
	src    := filepath.Join(nob.ProgramDir(), "config", "config.go")
	nobSrc := nob.SourceName(0)

	for _, s := range SERVICES {
		if s.Name != name { continue }

		configFolder := filepath.Join(s.Path(), "internal", "config")
		if err := nob.MkdirIfNotExists(configFolder); err != nil {
			return fmt.Errorf("couldn't create %q: %v", configFolder, err)
		}

		dst := filepath.Join(configFolder, "common.go")
		needs, err := nob.NeedsRebuild(dst, src, nobSrc)
		if err != nil {
			return fmt.Errorf("nob.NeedsRebuild: %v", err)
		}
		if !needs {
			INFO.logfn("config is up to date: %q", s.Name)
			return nil
		}

		if err := nob.CopyFile(src, dst); err != nil {
			return fmt.Errorf("couldn't copy config to %q: %v", s.Name, err)
		}
		INFO.logfn("config updated for %q", s.Name)

		return nil
	}
	return fmt.Errorf("unknown service %q", name)
}

func syncProto(cmd *nob.Cmd, service Service) error {
	protoFile := filepath.Join(service.Path(), service.ProtoFile())
	if _, err := os.Stat(protoFile); os.IsNotExist(err) {
		return nil // no proto file, skip
	}

	nobSrc := nob.SourceName(0)
	outFolder := service.ProtoOutFolder()
	outPath := service.ProtoOutPath()
	protoName := fmt.Sprintf("%v.proto", service.Name)
	protoPath := filepath.Join(outPath, protoName)

	needs, err := nob.NeedsRebuild(protoPath, protoFile, nobSrc)
	if err != nil {
		return fmt.Errorf("nob.NeedsRebuild(%q): %v", protoPath, err)
	}
	if !needs {
		INFO.logfn("proto(%q) is up to date: %q", protoPath, service.Name)
		return nil
	}

	outFullPath := filepath.Join(service.Path(), outPath)
	if err := nob.MkdirIfNotExists(outFullPath); err != nil {
		return fmt.Errorf("mkdir(%q): %v", outFullPath, err)
	}

	saved := cmd.WalkIn(filepath.Join(service.Path(), service.ProtoPath()))
	cmd.Push("protoc",
		fmt.Sprintf("--go_out=%v", outFolder),
		"--go_opt=paths=source_relative",
		fmt.Sprintf("--go-grpc_out=%v", outFolder),
		"--go-grpc_opt=paths=source_relative",
		protoName,
	)
	if !cmd.Run() {
		cmd.Dir = saved
		return fmt.Errorf("exec failed")
	}
	cmd.Dir = saved

	INFO.logfn("proto generated for %q", service.Name)
	return nil
}

func prepareService(cmd *nob.Cmd, service Service) {
	cmd.Push("psql")

	if service.DB_Host != "" { cmd.Push("-h", service.DB_Host) }
	if service.DB_Port != 0  { cmd.Push("-p", fmt.Sprintf("%v", service.DB_Port)) }
	cmd.Push("-U", service.DB_User)
	if service.WithPass { cmd.Push("-W") }
}

func cleanService(cmd *nob.Cmd, service Service) error {
	migPath := service.MigPath()
	if _, err := os.Stat(migPath); os.IsNotExist(err) {
		return nil // nothing to clean
	}

	tmpPath := service.TmpPath()
	needs, err := nob.NeedsRebuild(tmpPath, migPath)
	if err != nil {
		return fmt.Errorf("nob.NeedsRebuild: %v", err)
	}

	// also check individual migration files
	if !needs {
		filepath.WalkDir(migPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(path, ".up.sql") { return err }
			changed, _ := nob.NeedsRebuild(tmpPath, path)
			if changed { needs = true }
			return nil
		})
	}

	if !needs {
		INFO.logfn("migrations up to date: %q", service.Name)
		return nil
	}

	// re-initialize database
	prepareService(cmd, service)
	dbName := service.DB_ActualName()
	cmd.Push("-c", fmt.Sprintf("DROP   DATABASE IF EXISTS %v;", dbName))
	cmd.Push("-c", fmt.Sprintf("CREATE DATABASE %v;", dbName))
	cmd.Push("-c", "\\q")
	if !cmd.Run() { return fmt.Errorf("exec failed") }

	// apply migrations
	prepareService(cmd, service)
	cmd.Push("-d", dbName)
	filepath.WalkDir(migPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".up.sql") { return err }
		cmd.Push("-f", path)
		return nil
	})
	if !cmd.Run() { return fmt.Errorf("exec failed") }

	if err := nob.Touch(tmpPath); err != nil {
		return fmt.Errorf("touch %q: %v", tmpPath, err)
	}
	saved := cmd.WalkIn(service.Path())
	cmd.Push("go", "mod", "tidy")
	if !cmd.Run() {
		cmd.Dir = saved
		return fmt.Errorf("exec failed")
	}
	cmd.Dir = saved
	return nil
}

func cleanServiceForced(cmd *nob.Cmd, name string) error {
	for _, s := range SERVICES {
		if s.Name != name { continue }
		// remove tmp so cleanService always rebuilds
		os.Remove(s.TmpPath())
		return cleanService(cmd, s)
	}
	return fmt.Errorf("unknown service %q", name)
}

func testService(cmd *nob.Cmd, name string) error {
	for _, s := range SERVICES {
		if s.Name != name { continue }
		saved := cmd.WalkIn(s.Path())
		cmd.Push("go", "test", "-count=1", "./test/...")
		if !cmd.Run() {
			cmd.Dir = saved
			return fmt.Errorf("exec failed")
		}
		cmd.Dir = saved
		return nil
	}
	return fmt.Errorf("unknown service %q", name)
}

func syncAndCleanService(cmd *nob.Cmd, service Service) error {
	if err := nob.MkdirIfNotExists(BUILD_FOLDER); err != nil {
		return fmt.Errorf("mkdir: %v", err)
	}
	if err := syncProto(cmd, service); err != nil {
		return fmt.Errorf("sync: %v", err)
	}
	if err := cleanService(cmd, service); err != nil {
		return fmt.Errorf("clean: %v", err)
	}
	return nil
}
func syncAndCleanService_(cmd *nob.Cmd, name string) error {
	for _, s := range SERVICES {
		if s.Name != name { continue }

		return syncAndCleanService(cmd, s)
	}
	return fmt.Errorf("unknown service %q", name)
}

func startService(cmd *nob.Cmd, name string) error {
	for _, s := range SERVICES {
		if s.Name != name { continue }

		if err := syncAndCleanService(cmd, s); err != nil {
			return fmt.Errorf("prepare: %v", err)
		}

		INFO.logfn("starting service %q", s.Name)
		saved := cmd.WalkIn(s.Path())

		cmd.Push("go", "run", "./cmd")
		if !cmd.Run() {
			cmd.Dir = saved
			return fmt.Errorf("exec failed")
		}

		cmd.Dir = saved
		return nil
	}
	return fmt.Errorf("unknown service %q", name)
}

func startFrontend(cmd *nob.Cmd) bool {
	saved := cmd.WalkIn(filepath.Join(nob.ProgramDir(), "frontend"))
	cmd.Push("npm", "run", "start")
	if !cmd.Run() { return false }
	cmd.Dir = saved
	return true
}

func main() {
	nob.GoRebuildUrself("go", "build", "-o", "nob")

	var dotenv        bool
	var service       string
	var frontend      bool
	var isList        bool
	var cleanService_ bool
	var runTests      bool
	var run           bool
	flag.BoolVar  (&dotenv,      "dotenv",   false, "reads from .env")
	flag.BoolVar  (&isList,      "l",        false, "list services")
	flag.BoolVar(&cleanService_, "s-clean",  false, "clean selected service db")
	flag.BoolVar(&runTests,      "s-test",   false, "run tests for selected service")
	flag.BoolVar(&run,      	 "s-run",    false, "run selected service")
	flag.StringVar(&service,     "s",        "",    "select service")
	flag.BoolVar  (&frontend,    "frontend", false, "start frontend")
	flag.Parse()

	cmd := nob.CmdInit()
	cmd.Dotenv = dotenv

	if isList {
		listServices()
		return
	}
	if frontend {
		if !startFrontend(cmd) { os.Exit(1) }
		return
	}
	if service != "" {
		if err := syncConfig(cmd, service); err != nil {
			ERROR.logfn("sync: %v", err)
			os.Exit(1)
		}
		isAny := false
		if cleanService_ {
			if err := cleanServiceForced(cmd, service); err != nil {
				ERROR.logfn("clean: %v", err)
				os.Exit(1)
			}
			isAny = true
    	}
		if runTests {
			if err := syncAndCleanService_(cmd, service); err != nil {
				ERROR.logfn("prepare: %v", err)
				os.Exit(1)
			}
			if err := testService(cmd, service); err != nil {
				ERROR.logfn("test: %v", err)
				os.Exit(1)
			}
			isAny = true
    	}
		if run {
			if err := startService(cmd, service); err != nil {
				ERROR.logfn("start: %v", err)
				os.Exit(1)
			}
			isAny = true
		}
		if !isAny {
			ERROR.logfn("service: service was provided, but no action was selected")
			os.Exit(1)
		}
		return
	} else {
		if cleanService_ {
			ERROR.logfn("clean: no service specified")
			os.Exit(1)
		}
		if runTests {
			ERROR.logfn("test: no service specified")
			os.Exit(1)
		}
	}

	ERROR.logfn("no command specified")
	flag.Usage()
	os.Exit(1)
}
