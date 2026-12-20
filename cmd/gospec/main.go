// Command gospec analyzes Go source without invoking application entry points.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/AlexAli29/gospec"
)

const usage = `gospec generate|validate|explain|diff|watch|serve|init [flags] [arguments]
  generate [-dir .] [-o openapi.json] [package patterns]
  validate file
  explain [-dir .] [operation or field substring]
  diff old new
  watch [-dir .] [-o openapi.json]
  serve [-addr 127.0.0.1:8080]  (Swagger UI at /docs/, original document at /spec)
  init [-o cmd/openapi/main.go]
Use gospec COMMAND -h to list options`
const example = `package main

import (
 "context"
 "log"

 "github.com/AlexAli29/gospec"
)

func main() {
 if err := gospec.New().Title("API").Version("1.0.0").Output("docs/openapi.json").Generate(context.Background()); err != nil {
  log.Fatal(err)
 }
}
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code, err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(code)
}
func run(ctx context.Context, args []string) (int, error) {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Println(usage)
		return 0, nil
	}
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	dir := f.String("dir", ".", "target project")
	out := f.String("o", "", "output file or - for stdout")
	strict := f.Bool("strict", false, "fail on incomplete analysis")
	report := f.String("report", "", "JSON diagnostics file")
	format := f.String("format", "json", "json or yaml")
	dialect := f.String("spec", "3.1", "3.1, 3.0, 3.2 or 2.0")
	tags := f.String("tags", "", "comma-separated build tags")
	tests := f.Bool("tests", false, "include test files")
	patterns := f.String("packages", "./...", "comma-separated package patterns")
	addr := f.String("addr", "127.0.0.1:8080", "local HTTP address")
	sourceBytes := f.Int("source-bytes", 0, "total source byte budget (default 128 MiB)")
	timeout := f.Duration("timeout", 2*time.Minute, "analysis deadline")
	if err := f.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, nil
		}
		return 2, err
	}
	if *sourceBytes < 0 {
		return 2, errors.New("source byte budget must be nonnegative")
	}
	b := gospec.New().Limits(gospec.Limits{SourceBytes: *sourceBytes}).Dir(*dir).BuildTags(*tags).Tests(*tests).Packages(strings.Split(*patterns, ",")...).Strict(*strict).Format(*format).Dialect(*dialect)
	switch args[0] {
	case "init":
		if *out == "" {
			*out = filepath.Join(*dir, "cmd", "openapi", "main.go")
		}
		if err := os.MkdirAll(filepath.Dir(*out), 0755); err != nil {
			return 1, err
		}
		file, err := os.OpenFile(*out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return 1, err
		}
		if _, err = file.WriteString(example); err != nil {
			file.Close()
			return 1, err
		}
		return result(file.Close())
	case "validate", "diff":
		if f.NArg() != map[string]int{"validate": 1, "diff": 2}[args[0]] {
			return 2, errors.New(usage)
		}
		data, err := os.ReadFile(f.Arg(0))
		if err != nil {
			return 1, err
		}
		if args[0] == "validate" {
			return result(gospec.Validate(data))
		}
		next, err := os.ReadFile(f.Arg(1))
		if err != nil {
			return 1, err
		}
		changes, err := gospec.Diff(data, next)
		if err != nil {
			return 1, err
		}
		if err = json.NewEncoder(os.Stdout).Encode(changes); err != nil {
			return 1, err
		}
		if len(changes) > 0 {
			return 3, nil
		}
		return 0, nil
	case "explain":
		sub, cancel := context.WithTimeout(ctx, *timeout)
		defer cancel()
		log, err := b.Explain(sub, strings.Join(f.Args(), " "))
		if err != nil {
			return 1, err
		}
		return result(json.NewEncoder(os.Stdout).Encode(log))
	case "generate", "watch", "serve":
	default:
		return 2, errors.New(usage)
	}
	if f.NArg() > 0 {
		b.Packages(f.Args()...)
	}
	if *out == "" {
		*out = "openapi." + *format
	}
	build := func() ([]byte, error) {
		sub, cancel := context.WithTimeout(ctx, *timeout)
		defer cancel()
		data, issues, err := b.Build(sub)
		for _, d := range issues {
			fmt.Fprintln(os.Stderr, d.Code, d.Source, d.Message)
		}
		if *report != "" {
			raw, e := json.MarshalIndent(issues, "", "  ")
			if e != nil {
				return nil, e
			}
			if e = gospec.WriteAtomic(ctx, *report, raw); e != nil {
				return nil, e
			}
		}
		return data, err
	}
	if args[0] == "serve" {
		data, err := build()
		if err != nil {
			return 1, err
		}
		return result(serve(ctx, *addr, data, *format))
	}
	write := func() error {
		data, err := build()
		if err != nil {
			return err
		}
		if *out == "-" {
			_, err = os.Stdout.Write(data)
			return err
		}
		return gospec.WriteAtomic(ctx, *out, data)
	}
	if args[0] == "generate" {
		return result(write())
	}
	return result(watch(ctx, *dir, write))
}
func result(err error) (int, error) {
	if err != nil {
		return 1, err
	}
	return 0, nil
}
func watch(ctx context.Context, dir string, generate func() error) error {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	prev := ""
	for {
		hash := sha256.New()
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == ".git" || d.Name() == "node_modules" {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Type().IsRegular() && (strings.HasSuffix(path, ".go") || strings.HasPrefix(d.Name(), "go.")) {
				data, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				fmt.Fprintf(hash, "%q %x", path, sha256.Sum256(data))
			}
			return nil
		})
		digest := string(hash.Sum(nil))
		if err == nil && digest != prev {
			prev = digest
			err = generate()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
func serve(ctx context.Context, addr string, data []byte, format string) error {
	mux, err := documentation(data, format)
	if err != nil {
		return err
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(l) }()
	fmt.Fprintln(os.Stderr, "http://"+l.Addr().String())
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		stop, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(stop); err != nil {
			return err
		}
		if err := <-done; err != http.ErrServerClosed {
			return err
		}
		return nil
	}
}
