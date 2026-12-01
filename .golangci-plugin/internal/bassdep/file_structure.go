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
	wireFileName         = "wire.go"
	wireGenFileName      = "wire_gen.go"
	contextParameterName = "ctx"
	pageReqTypeName      = "PageReq"
	getMethodName        = "Get"
	listMethodName       = "List"
	mapMethodName        = "Map"
	pageMethodName       = "Page"
	countMethodName      = "Count"
	existMethodName      = "Exist"
)

// checkFileStructure 校验业务实现文件的主对象、构造器和方法归属。
func (c checker) checkFileStructure(file project.File) {
	if file.IsLayer(project.LayerBizContract) && file.ContractCategory() != "" {
		c.checkContractInterface(file)
	}
	if file.HasPath("/internal/biz/contract/repository/") {
		c.checkRepositoryContract(file)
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
	if c.requiresMethodParameterCheck(file) {
		c.checkMethodParameters(file)
	}
}

// checkRepositoryContract 检查实体仓储的标准查询方法与查询签名。
func (c checker) checkRepositoryContract(file project.File) {
	for _, declaration := range file.AST.Decls {
		generic, ok := declaration.(*ast.GenDecl)
		if !ok || generic.Tok != token.TYPE {
			continue
		}
		for _, specification := range generic.Specs {
			typeSpec, ok := specification.(*ast.TypeSpec)
			if !ok {
				continue
			}
			contract, ok := typeSpec.Type.(*ast.InterfaceType)
			if !ok || !c.isEntityRepository(typeSpec, contract) {
				continue
			}
			c.checkRepositoryMethods(typeSpec, contract)
		}
	}
}

// isEntityRepository 识别以领域实体为主要读写对象的仓储契约。
// 搜索、统计和单一关系事实等技术端口不具备实体查询语义，不要求伪造标准查询集合。
func (c checker) isEntityRepository(typeSpec *ast.TypeSpec, contract *ast.InterfaceType) bool {
	methods := c.interfaceMethods(contract)
	if c.hasAdapterLifecycleMethod(methods) {
		return false
	}
	for name := range methods {
		if c.isStandardRepositoryMethod(name) {
			return true
		}
	}
	for _, method := range methods {
		if c.returnsRepositoryEntity(typeSpec.Name.Name, method) {
			return true
		}
	}
	return false
}

// hasAdapterLifecycleMethod 识别缓存、运行时状态和配置刷新端口。
// 这些端口即使历史上位于 repository 目录，也不具有实体仓储的标准查询语义。
func (c checker) hasAdapterLifecycleMethod(methods map[string]*ast.Field) bool {
	for _, name := range []string{"Refresh", "Load", "Persist", "ListCharacterIDs"} {
		if _, exists := methods[name]; exists {
			return true
		}
	}
	return false
}

// checkRepositoryMethods 统一实体仓储的读查询入口，写入操作由具体业务语义决定。
func (c checker) checkRepositoryMethods(typeSpec *ast.TypeSpec, contract *ast.InterfaceType) {
	methods := c.interfaceMethods(contract)
	c.checkRepositoryQueries(typeSpec, methods)
	c.checkRepositorySpecialQueries(typeSpec, methods)
}

// interfaceMethods 返回接口直接声明的方法，嵌入接口不属于单文件契约的允许形态。
func (c checker) interfaceMethods(contract *ast.InterfaceType) map[string]*ast.Field {
	methods := make(map[string]*ast.Field, len(contract.Methods.List))
	for _, field := range contract.Methods.List {
		if len(field.Names) != 1 {
			continue
		}
		if _, ok := field.Type.(*ast.FuncType); ok {
			methods[field.Names[0].Name] = field
		}
	}
	return methods
}

// checkRepositoryQueries 要求标准读查询共用同一个 XxxReq，分页参数独立传入。
func (c checker) checkRepositoryQueries(typeSpec *ast.TypeSpec, methods map[string]*ast.Field) {
	queryMethods := []string{getMethodName, listMethodName, mapMethodName, countMethodName, existMethodName}
	queryType := ""
	for _, name := range queryMethods {
		method, exists := methods[name]
		if !exists {
			rules.RepoQuery.Reportf(c.pass, typeSpec.Pos(), typeSpec.Name.Name, name)
			continue
		}
		currentType, ok := c.standardQuerySignature(method)
		if !ok {
			rules.RepoQuerySignature.Reportf(c.pass, method.Pos(), typeSpec.Name.Name, name, "func(ctx context.Context, req *XxxReq)")
			continue
		}
		if queryType == "" {
			queryType = currentType
			continue
		}
		if queryType != currentType {
			rules.RepoQuerySignature.Reportf(c.pass, method.Pos(), typeSpec.Name.Name, name, "与其他标准查询共用同一个 *XxxReq")
		}
	}
	page, exists := methods[pageMethodName]
	if !exists {
		rules.RepoQuery.Reportf(c.pass, typeSpec.Pos(), typeSpec.Name.Name, pageMethodName)
		return
	}
	pageQueryType, ok := c.standardPageSignature(page)
	if !ok {
		rules.RepoQuerySignature.Reportf(c.pass, page.Pos(), typeSpec.Name.Name, pageMethodName, "func(ctx context.Context, req *XxxReq, page *commonmodel.PageReq)")
		return
	}
	if queryType != "" && queryType != pageQueryType {
		rules.RepoQuerySignature.Reportf(c.pass, page.Pos(), typeSpec.Name.Name, pageMethodName, "与其他标准查询共用同一个 *XxxReq")
	}
}

// standardQuerySignature 识别标准查询的 ctx 与 XxxReq 参数。
func (c checker) standardQuerySignature(method *ast.Field) (string, bool) {
	function, ok := method.Type.(*ast.FuncType)
	if !ok || function.Params == nil || len(function.Params.List) != 2 || !c.isContextParameter(function.Params.List[0]) {
		return "", false
	}
	return c.queryRequestType(function.Params.List[1])
}

// standardPageSignature 识别独立分页参数的标准分页查询。
func (c checker) standardPageSignature(method *ast.Field) (string, bool) {
	function, ok := method.Type.(*ast.FuncType)
	if !ok || function.Params == nil || len(function.Params.List) != 3 || !c.isContextParameter(function.Params.List[0]) {
		return "", false
	}
	queryType, ok := c.queryRequestType(function.Params.List[1])
	if !ok || !c.isPageParameter(function.Params.List[2]) {
		return "", false
	}
	return queryType, true
}

// queryRequestType 返回命名为 req 的本地请求结构体指针类型。
func (c checker) queryRequestType(field *ast.Field) (string, bool) {
	if len(field.Names) != 1 || field.Names[0].Name != "req" {
		return "", false
	}
	pointer, ok := field.Type.(*ast.StarExpr)
	if !ok {
		return "", false
	}
	identifier, ok := pointer.X.(*ast.Ident)
	if !ok || !strings.HasSuffix(identifier.Name, "Req") {
		return "", false
	}
	return identifier.Name, true
}

// isContextParameter 判断参数是否为命名 ctx 或 _ 的 context.Context。
// 命名 ctx 表示方法会消费或向下游传递上下文；_ 表示方法因接口约定接收但不使用上下文。
func (c checker) isContextParameter(field *ast.Field) bool {
	if len(field.Names) != 1 || (field.Names[0].Name != contextParameterName && field.Names[0].Name != "_") {
		return false
	}
	selector, ok := field.Type.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Context" {
		return false
	}
	identifier, ok := selector.X.(*ast.Ident)
	return ok && identifier.Name == "context"
}

// isPageParameter 判断分页参数是否使用统一 PageReq 类型。
func (c checker) isPageParameter(field *ast.Field) bool {
	if len(field.Names) != 1 || field.Names[0].Name != "page" {
		return false
	}
	pointer, ok := field.Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	selector, ok := pointer.X.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != pageReqTypeName {
		return false
	}
	_, ok = selector.X.(*ast.Ident)
	return ok
}

// checkRepositorySpecialQueries 阻止返回主实体的重复查询方法绕过统一查询入口。
func (c checker) checkRepositorySpecialQueries(typeSpec *ast.TypeSpec, methods map[string]*ast.Field) {
	for name, method := range methods {
		if c.isStandardRepositoryMethod(name) || !c.isQueryLikeMethod(name) || !c.returnsRepositoryEntity(typeSpec.Name.Name, method) {
			continue
		}
		rules.RepoSpecialQuery.Reportf(c.pass, method.Pos(), typeSpec.Name.Name, name)
	}
}

// isStandardRepositoryMethod 识别标准实体仓储方法。
func (c checker) isStandardRepositoryMethod(name string) bool {
	return slices.Contains([]string{getMethodName, listMethodName, mapMethodName, pageMethodName, countMethodName, existMethodName}, name)
}

// isQueryLikeMethod 识别可能应收敛进标准 XxxReq 的重复读方法。
func (c checker) isQueryLikeMethod(name string) bool {
	if strings.Contains(name, "Latest") || strings.Contains(name, "Last") {
		return false
	}
	for _, prefix := range []string{getMethodName, listMethodName, mapMethodName, pageMethodName, countMethodName, existMethodName} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// returnsRepositoryEntity 判断方法是否返回当前仓储归属的实体，以区分关系 ID 等额外查询。
func (c checker) returnsRepositoryEntity(repoName string, method *ast.Field) bool {
	function, ok := method.Type.(*ast.FuncType)
	if !ok || function.Results == nil {
		return false
	}
	entityName := strings.TrimSuffix(repoName, "Repo")
	matched := false
	ast.Inspect(function.Results, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != entityName {
			return true
		}
		identifier, ok := selector.X.(*ast.Ident)
		if ok && identifier.Name == "model" {
			matched = true
			return false
		}
		return true
	})
	return matched
}

// requiresMethodParameterCheck 限定参数规则只覆盖 service、usecase 与 data/repository。
func (c checker) requiresMethodParameterCheck(file project.File) bool {
	return file.IsLayer(project.LayerService) || file.IsLayer(project.LayerBizUsecase) || file.DataAdapterCategory() == project.AdapterRepository
}

// checkMethodParameters 检查公开业务方法的 context 首参和参数数量。
func (c checker) checkMethodParameters(file project.File) {
	for _, declaration := range file.AST.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv == nil || !ast.IsExported(function.Name.Name) || !c.isBusinessReceiverMethod(function) || c.isFrameworkRegistrationMethod(function.Name.Name) {
			continue
		}
		if function.Type.Params == nil || len(function.Type.Params.List) == 0 {
			rules.MethodContext.Reportf(c.pass, function.Pos(), function.Name.Name)
			continue
		}
		if !c.isContextParameter(function.Type.Params.List[0]) {
			if c.isStreamingRPCMethod(function) {
				continue
			}
			rules.MethodContext.Reportf(c.pass, function.Pos(), function.Name.Name)
			continue
		}
		if c.nonContextParameterCount(function.Type.Params) > 3 {
			rules.MethodParameter.Reportf(c.pass, function.Pos(), function.Name.Name)
		}
	}
}

// isStreamingRPCMethod 保留 gRPC 双向流要求的单 stream 参数签名。
func (c checker) isStreamingRPCMethod(function *ast.FuncDecl) bool {
	if function.Name.Name != "Connect" || function.Type.Params == nil || len(function.Type.Params.List) != 1 {
		return false
	}
	typ := function.Type.Params.List[0].Type
	switch generic := typ.(type) {
	case *ast.IndexExpr:
		typ = generic.X
	case *ast.IndexListExpr:
		typ = generic.X
	default:
		return false
	}
	selector, ok := typ.(*ast.SelectorExpr)
	return ok && selector.Sel.Name == "BidiStreamingServer"
}

// checkContextPlaceholder 禁止通过 _ = ctx 伪造上下文已被消费。
// 确实不使用上下文的方法必须在签名中声明 _ context.Context，避免调用方误以为上下文会被传递。
func (c checker) checkContextPlaceholder(file project.File) {
	for _, declaration := range file.AST.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || !c.hasNamedContextParameter(function) || function.Body == nil {
			continue
		}
		ast.Inspect(function.Body, func(node ast.Node) bool {
			assignment, ok := node.(*ast.AssignStmt)
			if !ok || assignment.Tok != token.ASSIGN || len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 {
				return true
			}
			left, leftOK := assignment.Lhs[0].(*ast.Ident)
			right, rightOK := assignment.Rhs[0].(*ast.Ident)
			if leftOK && rightOK && left.Name == "_" && right.Name == contextParameterName {
				rules.ContextPlaceholder.Reportf(c.pass, assignment.Pos())
			}
			return true
		})
	}
}

// hasNamedContextParameter 判断函数是否显式接收命名 ctx，避免误报同名局部变量。
func (c checker) hasNamedContextParameter(function *ast.FuncDecl) bool {
	if function.Type.Params == nil {
		return false
	}
	for _, parameter := range function.Type.Params.List {
		if len(parameter.Names) == 1 && parameter.Names[0].Name == contextParameterName && c.isContextParameter(parameter) {
			return true
		}
	}
	return false
}

// isBusinessReceiverMethod 仅检查 usecase、service 与 repository 主对象的公开业务方法。
// 命令处理器、事件元数据和连接状态对象受各自接口约束，不应被强制改为 context 签名。
func (c checker) isBusinessReceiverMethod(function *ast.FuncDecl) bool {
	if function.Recv == nil || len(function.Recv.List) != 1 {
		return false
	}
	receiverType := function.Recv.List[0].Type
	if pointer, ok := receiverType.(*ast.StarExpr); ok {
		receiverType = pointer.X
	}
	identifier, ok := receiverType.(*ast.Ident)
	if !ok {
		return false
	}
	return strings.HasSuffix(identifier.Name, "Usecase") || strings.HasSuffix(identifier.Name, "Service") || strings.HasSuffix(identifier.Name, "Repo")
}

// isFrameworkRegistrationMethod 排除 Kratos 服务注册约定，其签名由框架接口固定。
func (c checker) isFrameworkRegistrationMethod(name string) bool {
	return name == "RegisterGrpc" || name == "RegisterHTTP" || name == "Handle" || name == "HandleSSE"
}

// nonContextParameterCount 统计 ctx 之后的逻辑参数数量，解开同类型参数的声明分组。
func (c checker) nonContextParameterCount(parameters *ast.FieldList) int {
	count := 0
	for _, field := range parameters.List[1:] {
		count += len(field.Names)
	}
	return count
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
