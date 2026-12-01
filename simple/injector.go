//go:build wireinject
// +build wireinject

package simple

import (
	"io"
	"os"

	"github.com/google/wire"
)

func InitializedService(isError bool) (*SimpleService, error) {
	wire.Build(
		NewSimpleRepository, NewSimpleService,
	)
	return nil, nil
}
func InitializedDatabase() *DatabaseRepository {
	wire.Build(
		NewDatabaseMongoDB, NewDatabasePostgreSQL, NewDatabaseRepository,
	)
	return nil
}

var barSet = wire.NewSet(NewBarRepository, NewBarService)
var fooSet = wire.NewSet(NewFooRepository, NewFooService)

func InitializeBarFoo() *BarFooService {
	wire.Build(barSet, fooSet, NewBarFooService)
	return nil
}

//salah
// func InitializeHelloService() *HelloService {
// 	wire.Build(NewHelloService, NewSayHelloImpl)
// 	return nil
// }

var HelloSet = wire.NewSet(NewSayHelloImpl, wire.Bind(new(SayHello), new(*SayHelloImpl)))

func InitializeHelloService() *HelloService {
	wire.Build(HelloSet, NewHelloService)
	return nil
}

func InitializeFooBarFromStruct() *FooBar {
	wire.Build(NewFoo, NewBar, wire.Struct(new(FooBar), "Foo", "Bar"))
	return nil
}

var fooValue = &Foo{}
var barValue = &Bar{}

func InitializeFooBarFromValue() *FooBar {
	wire.Build(wire.Value(fooValue), wire.Value(barValue), wire.Struct(new(FooBar), "*"))
	return nil
}

func InitializaReader() io.Reader {
	wire.Build(wire.InterfaceValue(new(io.Reader), os.Stdin))
	return nil
}

func InitializeConfiguration() *Configuration {
	wire.Build(NewApplication, wire.FieldsOf(new(*Application), "Configuration"))
	return nil
}

func InitializeConnection(name string) (*Connection, func()) {
	wire.Build(NewConnection, NewFile)
	return nil, nil
}
