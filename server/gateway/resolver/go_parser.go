package resolver

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
)

type DeclType rune

const (
	packageType   DeclType = 'p'
	importType    DeclType = 'i'
	structType    DeclType = 's'
	interfaceType DeclType = 'I'
	funcType      DeclType = 'f'
	varType       DeclType = 'v'
	constType     DeclType = 'c'
	methodType    DeclType = 'm'
	typeType      DeclType = 't'
)

func parseGoFile(path string) ([][4]int, error) {
	// [["type", "line", "definition_start", "definition_end"], [...]]
	var lines [][4]int
	file, err := os.ReadFile(path)
	if err != nil {
		return lines, err
	}
	fileSet := token.NewFileSet()
	astFile, err := parser.ParseFile(fileSet, filepath.Base(path), file, parser.SkipObjectResolution)
	if err != nil {
		return lines, err
	}
	packPos := fileSet.Position(astFile.Package)
	// we do not use positions of the package name
	packArr := [4]int{int(packageType), packPos.Line, 0, 0}
	lines = append(lines, packArr)
	var importParsed bool
	// TODO: try to use concurrency to split this work
	for _, d := range astFile.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			kind := funcType
			funcPos := fileSet.Position(d.Pos())
			funcNamePos := fileSet.Position(d.Name.NamePos)
			funcNameEnd := fileSet.Position(d.Name.End())
			if d.Recv != nil && len(d.Recv.List) > 0 {
				kind = methodType
			}
			funcArr := [4]int{int(kind), funcPos.Line, funcNamePos.Column, funcNameEnd.Column}
			lines = append(lines, funcArr)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.ImportSpec:
					if importParsed {
						continue
					}
					kind := importType
					impPos := fileSet.Position(s.Pos())
					// we do not use positions of the import name
					impArr := [4]int{int(kind), impPos.Line, 0, 0}
					lines = append(lines, impArr)
					importParsed = true
				case *ast.TypeSpec:
					kind := typeType
					typeNamePos := fileSet.Position(s.Name.NamePos)
					typeNameEnd := fileSet.Position(s.Name.End())
					switch s.Type.(type) {
					case *ast.InterfaceType:
						kind = interfaceType
					case *ast.StructType:
						kind = structType
					}
					typePos := fileSet.Position(s.Pos())
					typeArr := [4]int{int(kind), typePos.Line, typeNamePos.Column, typeNameEnd.Column}
					lines = append(lines, typeArr)
				case *ast.ValueSpec:
					kind := varType
					if d.Tok == token.CONST {
						kind = constType
					}
					for _, id := range s.Names {
						varPos := fileSet.Position(id.Pos())
						varNameEnd := fileSet.Position(id.End())
						varArr := [4]int{int(kind), varPos.Line, varPos.Column, varNameEnd.Column}
						lines = append(lines, varArr)
					}
				}
			}
		}
	}

	return lines, nil
}
