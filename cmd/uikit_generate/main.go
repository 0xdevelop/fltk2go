// uikit_generate 把界面声明翻译成调用 uikit 的 Go 源码。
//
//	uikit_generate -install ui/fltk2go            写出 TypeScript 声明库，供编辑器和声明文件引用
//	uikit_generate -package ui -out view.go view.ts
//	uikit_generate -package ui view.json          输出到标准输出
//
// .ts 声明需要 bun，.json 声明不需要。
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/0xdevelop/fltk2go/ts_view"
	"github.com/0xdevelop/fltk2go/uikit_declaration"
	"github.com/0xdevelop/fltk2go/uikit_generator"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "uikit_generate:", err)
			os.Exit(1)
		}
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("uikit_generate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	goPackage := flags.String("package", "", "package name of the generated file")
	out := flags.String("out", "", "output file (default: standard output)")
	install := flags.String("install", "", "write the TypeScript declaration library to this directory and exit")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: uikit_generate -package <name> [-out <file.go>] <view.ts|view.json>\n       uikit_generate -install <directory>")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *install != "" {
		return writeLibrary(*install)
	}
	if flags.NArg() != 1 || *goPackage == "" {
		flags.Usage()
		return errors.New("need -package and exactly one declaration file")
	}

	input := flags.Arg(0)
	data, err := readDeclaration(input, stderr)
	if err != nil {
		return err
	}
	document, err := uikit_declaration.Parse(data)
	if err != nil {
		return fmt.Errorf("%s: %w", input, err)
	}
	source, err := uikit_generator.Generate(uikit_generator.Options{
		Document: document, GoPackage: *goPackage, SourcePath: filepath.ToSlash(input),
	})
	if err != nil {
		return err
	}
	if *out == "" {
		_, err = stdout.Write(source)
		return err
	}
	return os.WriteFile(*out, source, 0o644)
}

func readDeclaration(input string, stderr io.Writer) ([]byte, error) {
	if filepath.Ext(input) == ".json" {
		return os.ReadFile(input)
	}
	bun, err := exec.LookPath("bun")
	if err != nil {
		return nil, errors.New("TypeScript declarations need bun, see https://bun.sh")
	}
	library, err := os.MkdirTemp("", "uikit_generate")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(library)
	if err := writeLibrary(library); err != nil {
		return nil, err
	}
	command := exec.Command(bun, "run", filepath.Join(library, "emit_declaration.ts"), input)
	command.Stderr = stderr
	return command.Output()
}

func writeLibrary(directory string) error {
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	names, err := fs.Glob(ts_view.Files, "*.ts")
	if err != nil {
		return err
	}
	for _, name := range names {
		data, err := ts_view.Files.ReadFile(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(directory, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
