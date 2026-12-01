package bassdep

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cooooing/bass-lint-plugin/internal/project"
	"github.com/cooooing/bass-lint-plugin/internal/rules"
)

const (
	wireFileName    = "wire.go"
	wireGenFileName = "wire_gen.go"
)

// checkFileStructure 校验业务实现文件的主对象、构造器和方法归属。
func (c checker) checkFileStructure(file project.File) {
	if file.IsLayer(project.LayerBizContract) && file.ContractCategory() != "" {
		c.checkContractInterface(file)
	}
	if file.IsLayer(project.LayerBizUsecase) && !c.isUsecaseAssemblyFile(file) {
		c.checkBusinessObject(file, rules.UsecaseObject)
	}
	if file.IsLayer(project.LayerService) && !c.isServiceAssemblyFile(file) {
		c.checkBusinessObject(file, rules.ServiceObject)
	}
	if file.DataAdapterCategory() != "" && !c.isDataAssemblyFile(file) {
		c.checkBusinessObject(file, rules.DataObject)
	}
}

// checkContractInterface 保证契约文件的职责可由文件名和唯一接口直接识别。
func (c checker) checkContractInterface(file project.File) {
	count := 0
	for _, declaration := range file.AST.Decls {
		generic, ok := declaration.(*ast.GenDecl)
		if !ok || generic.Tok != token.TYPE {
			continue
		}
		for _, specification := range generic.Specs {
			typeSpec, ok := specification.(*ast.TypeSpec)
			if ok && c.isInterface(typeSpec.Type) {
				count++
			}
		}
	}
	if count != 1 {
		rules.ContractInterface.Reportf(c.pass, file.AST.Pos(), count)
	}
}

// checkBusinessObject 只把由 NewXxx 返回的本地结构体视为主业务对象，DTO 不参与本期检查。
func (c checker) checkBusinessObject(file project.File, objectRule rules.Rule) {
	objects := c.constructedObjects(file)
	if len(objects) == 0 && !c.hasUsecaseType(file) {
		return
	}
	if len(objects) != 1 {
		objectRule.Reportf(c.pass, file.AST.Pos(), len(objects))
		return
	}
	object := objects[0]
	constructor := "New" + object
	c.checkObjectConstructor(file, object, constructor)
	c.checkObjectMethods(file)
}

// constructedObjects 返回由顶层 NewXxx 函数直接构造的本地结构体名称。
func (c checker) constructedObjects(file project.File) []string {
	objects := make([]string, 0, 1)
	for _, declaration := range file.AST.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv != nil || !strings.HasPrefix(function.Name.Name, "New") {
			continue
		}
		object, ok := c.constructorObject(function)
		if !ok || !c.hasStructType(file, object) || c.containsObject(objects, object) {
			continue
		}
		objects = append(objects, object)
	}
	return objects
}

// constructorObject 识别以 *Xxx 为首个返回值的 NewXxx 构造器，允许附带清理函数或 error。
func (c checker) constructorObject(function *ast.FuncDecl) (string, bool) {
	if function.Type.Results == nil || len(function.Type.Results.List) == 0 {
		return "", false
	}
	pointer, ok := function.Type.Results.List[0].Type.(*ast.StarExpr)
	if !ok {
		return "", false
	}
	identifier, ok := pointer.X.(*ast.Ident)
	if !ok {
		return "", false
	}
	return identifier.Name, true
}

// checkObjectConstructor 保证构造器名与主对象稳定配对，避免同文件暴露多个创建入口。
func (c checker) checkObjectConstructor(file project.File, object, expected string) {
	constructors := make([]string, 0, 1)
	for _, declaration := range file.AST.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv != nil || !strings.HasPrefix(function.Name.Name, "New") {
			continue
		}
		constructed, ok := c.constructorObject(function)
		if ok && constructed == object {
			constructors = append(constructors, function.Name.Name)
		}
	}
	if len(constructors) != 1 || constructors[0] != expected {
		rules.UsecaseConstructor.Reportf(c.pass, file.AST.Pos(), object, expected, strings.Join(constructors, ", "))
	}
}

// checkObjectMethods 禁止业务实现文件通过游离函数分散行为，DTO 和值对象的方法不纳入本期约束。
func (c checker) checkObjectMethods(file project.File) {
	for _, declaration := range file.AST.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if function.Recv == nil {
			if !strings.HasPrefix(function.Name.Name, "New") {
				rules.UsecaseMethod.Reportf(c.pass, function.Pos(), function.Name.Name)
			}
		}
	}
}

// hasStructType 判断对象是否为本文件声明的结构体。
func (c checker) hasStructType(file project.File, name string) bool {
	for _, declaration := range file.AST.Decls {
		generic, ok := declaration.(*ast.GenDecl)
		if !ok || generic.Tok != token.TYPE {
			continue
		}
		for _, specification := range generic.Specs {
			typeSpec, ok := specification.(*ast.TypeSpec)
			if ok && typeSpec.Name.Name == name {
				_, isStruct := typeSpec.Type.(*ast.StructType)
				return isStruct
			}
		}
	}
	return false
}

// hasUsecaseType 让缺少构造器的 XxxUsecase 仍然得到明确诊断。
func (c checker) hasUsecaseType(file project.File) bool {
	for _, declaration := range file.AST.Decls {
		generic, ok := declaration.(*ast.GenDecl)
		if !ok || generic.Tok != token.TYPE {
			continue
		}
		for _, specification := range generic.Specs {
			typeSpec, ok := specification.(*ast.TypeSpec)
			if ok && strings.HasSuffix(typeSpec.Name.Name, "Usecase") && c.hasStructType(file, typeSpec.Name.Name) {
				return true
			}
		}
	}
	return false
}

// containsObject 避免同一对象存在多个构造器时被重复计数。
func (c checker) containsObject(objects []string, target string) bool {
	return slices.Contains(objects, target)
}

// isInterface 判断类型声明是否为 interface。
func (c checker) isInterface(expression ast.Expr) bool {
	_, ok := expression.(*ast.InterfaceType)
	return ok
}

// isUsecaseAssemblyFile 排除 Wire 装配文件。
func (c checker) isUsecaseAssemblyFile(file project.File) bool {
	name := filepath.Base(file.Path)
	return name == wireFileName || name == wireGenFileName
}

// isServiceAssemblyFile 排除 service 包的 Wire 装配入口。
func (c checker) isServiceAssemblyFile(file project.File) bool {
	name := filepath.Base(file.Path)
	return name == "service.go" || name == wireFileName || name == wireGenFileName
}

// isDataAssemblyFile 排除 data 根入口、类别 ProviderSet 和 Wire 文件。
func (c checker) isDataAssemblyFile(file project.File) bool {
	name := filepath.Base(file.Path)
	return name == "data.go" || name == file.DataAdapterCategory()+".go" || name == wireFileName || name == wireGenFileName
}
