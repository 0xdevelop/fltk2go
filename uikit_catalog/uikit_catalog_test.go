package uikit_catalog

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"strings"
	"testing"
	"unicode"
)

// 目录声称的每个 Go 符号都必须真实存在且签名对得上。
// uikit 改了签名而目录没跟上，这个测试当场失败——这是防止两侧漂移的唯一机制。
func TestCatalogMatchesUIKitSource(t *testing.T) {
	for _, control := range Controls {
		t.Run(control.Kind, func(t *testing.T) {
			pkg := parseUIKitPackage(t, control.GoPackage)

			assertConstructor(t, pkg, control)

			for _, prop := range control.Props {
				if prop.Setter == "" {
					continue
				}
				if prop.Type == ValueEnum {
					// 枚举值的类型由生成器的编译测试核对。
					if len(prop.Choices) == 0 {
						t.Errorf("enum %q has no choices", prop.Name)
					}
					assertMethod(t, pkg, control.GoType, prop.Setter, []string{""})
					continue
				}
				assertMethod(t, pkg, control.GoType, prop.Setter, []string{prop.Type.GoType()})
			}

			for _, event := range control.Events {
				assertMethod(t, pkg, control.GoType, event.Method, []string{callbackGoType(event)})
			}

			if control.Container {
				if control.AddChildMethod == "" {
					t.Fatalf("container %q has no AddChildMethod", control.Kind)
				}
				assertMethodExists(t, pkg, control.GoType, control.AddChildMethod)
			}
		})
	}
}

// 控件名会直接变成 TS 侧的函数名，撞上保留字就无法生成合法 TS。
// 这条挡住的是真实踩过的坑：switch 是保留字，改成了 toggle。
func TestKindsAreUsableAsTypeScriptFunctionNames(t *testing.T) {
	// ECMAScript 保留字，加上模块作用域里同样不能用的几个。
	reserved := map[string]struct{}{}
	for _, word := range strings.Fields(`break case catch class const continue debugger default delete do
		else enum export extends false finally for function if import in instanceof new null return super
		switch this throw true try typeof var void while with as implements interface let package private
		protected public static yield await`) {
		reserved[word] = struct{}{}
	}

	for _, control := range Controls {
		if _, bad := reserved[control.Kind]; bad {
			t.Errorf("kind %q is a reserved word in TypeScript", control.Kind)
		}
		for i, r := range control.Kind {
			valid := r == '_' || r == '$' || unicode.IsLetter(r) || (i > 0 && unicode.IsDigit(r))
			if !valid {
				t.Errorf("kind %q is not a valid TypeScript identifier", control.Kind)
				break
			}
		}
	}
}

func TestKindsAreUnique(t *testing.T) {
	seen := make(map[string]struct{}, len(Controls))
	for _, control := range Controls {
		if _, exists := seen[control.Kind]; exists {
			t.Fatalf("duplicate kind %q", control.Kind)
		}
		seen[control.Kind] = struct{}{}
	}
}

// 构造函数的每个参数要么取自某个属性，要么是矩形，要么是字面量；
// 取自属性时那个属性必须在 Props 里存在，否则 TS 侧写了也没处放。
func TestConstructorArgsResolveToDeclaredProps(t *testing.T) {
	for _, control := range Controls {
		for _, arg := range control.Constructor.Args {
			if arg.Prop == "" {
				continue
			}
			if !hasProp(control, arg.Prop) {
				t.Errorf("%s: constructor arg %q is not a declared prop", control.Kind, arg.Prop)
			}
		}
	}
}

type uikitPackage struct {
	importPath string
	funcs      map[string][]string            // 函数名 -> 参数类型
	methods    map[string]map[string][]string // 接收者类型 -> 方法名 -> 参数类型
}

func parseUIKitPackage(t *testing.T, importPath string) *uikitPackage {
	t.Helper()

	const modulePrefix = "github.com/0xdevelop/fltk2go/"
	if !strings.HasPrefix(importPath, modulePrefix) {
		t.Fatalf("import path %q is outside this module", importPath)
	}
	dir := "../" + strings.TrimPrefix(importPath, modulePrefix)

	fset := token.NewFileSet()
	packages, err := parser.ParseDir(fset, dir, func(info fs.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", dir, err)
	}

	result := &uikitPackage{
		importPath: importPath,
		funcs:      map[string][]string{},
		methods:    map[string]map[string][]string{},
	}

	for _, pkg := range packages {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}

				params := renderParams(fset, fn.Type.Params)

				if fn.Recv == nil {
					result.funcs[fn.Name.Name] = params
					continue
				}

				receiver := strings.TrimPrefix(renderNode(fset, fn.Recv.List[0].Type), "*")
				if result.methods[receiver] == nil {
					result.methods[receiver] = map[string][]string{}
				}
				result.methods[receiver][fn.Name.Name] = params
			}
		}
	}

	return result
}

func assertConstructor(t *testing.T, pkg *uikitPackage, control Control) {
	t.Helper()

	name := control.Constructor.Call
	if idx := strings.LastIndex(name, "."); idx >= 0 {
		prefix := name[:idx]
		if prefix != control.GoPackageName {
			t.Errorf("%s: constructor %q does not use package name %q", control.Kind, name, control.GoPackageName)
		}
		name = name[idx+1:]
	}

	params, exists := pkg.funcs[name]
	if !exists {
		t.Fatalf("%s: %s has no function %s", control.Kind, pkg.importPath, name)
	}

	want := expectedConstructorParams(control)
	if !equalTypes(params, want) {
		t.Errorf("%s: %s params = %v, catalog implies %v", control.Kind, name, params, want)
	}
}

func expectedConstructorParams(control Control) []string {
	var want []string
	for _, arg := range control.Constructor.Args {
		switch {
		case arg.Rect:
			want = append(want, "*foundation.Rect")
		case arg.RectFields:
			want = append(want, "int", "int", "int", "int")
		case arg.Literal != "":
			// 字面量参数的类型不做断言：它是控件自己的枚举，写错会在生成代码编译时暴露。
			want = append(want, "")
		default:
			want = append(want, arg.Type.GoType())
		}
	}
	return want
}

func assertMethod(t *testing.T, pkg *uikitPackage, goType, method string, wantParams []string) {
	t.Helper()

	params := assertMethodExists(t, pkg, goType, method)
	if !equalTypes(params, wantParams) {
		t.Errorf("%s.%s params = %v, catalog implies %v", goType, method, params, wantParams)
	}
}

func assertMethodExists(t *testing.T, pkg *uikitPackage, goType, method string) []string {
	t.Helper()

	methods, exists := pkg.methods[goType]
	if !exists {
		t.Fatalf("%s has no type %s", pkg.importPath, goType)
	}

	params, exists := methods[method]
	if !exists {
		t.Fatalf("%s.%s does not exist in %s", goType, method, pkg.importPath)
	}
	return params
}

func callbackGoType(event Event) string {
	if len(event.Args) == 0 {
		return "func()"
	}

	types := make([]string, 0, len(event.Args))
	for _, arg := range event.Args {
		types = append(types, arg.Type.GoType())
	}
	return "func(" + strings.Join(types, ", ") + ")"
}

// equalTypes 比较参数类型，空串表示该位置不做断言。
func equalTypes(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if want[i] == "" {
			continue
		}
		if normalizeType(got[i]) != normalizeType(want[i]) {
			return false
		}
	}
	return true
}

// normalizeType 去掉空格差异；函数类型还要去掉参数名，
// 因为 func(index int, option string) 与 func(int, string) 是同一个类型。
func normalizeType(t string) string {
	t = strings.Join(strings.Fields(t), " ")

	if !strings.HasPrefix(t, "func(") || !strings.HasSuffix(t, ")") {
		return strings.ReplaceAll(t, " ", "")
	}

	inner := strings.TrimSuffix(strings.TrimPrefix(t, "func("), ")")
	if inner == "" {
		return "func()"
	}

	parts := strings.Split(inner, ",")
	types := make([]string, 0, len(parts))
	for _, part := range parts {
		fields := strings.Fields(part)
		types = append(types, fields[len(fields)-1])
	}

	return "func(" + strings.Join(types, ",") + ")"
}

func renderParams(fset *token.FileSet, fields *ast.FieldList) []string {
	if fields == nil {
		return nil
	}

	var params []string
	for _, field := range fields.List {
		rendered := renderNode(fset, field.Type)
		count := len(field.Names)
		if count == 0 {
			count = 1
		}
		for i := 0; i < count; i++ {
			params = append(params, rendered)
		}
	}
	return params
}

func renderNode(fset *token.FileSet, node ast.Node) string {
	var buf strings.Builder
	if err := printer.Fprint(&buf, fset, node); err != nil {
		return ""
	}
	return buf.String()
}

func hasProp(control Control, name string) bool {
	for _, prop := range control.Props {
		if prop.Name == name {
			return true
		}
	}
	return false
}
