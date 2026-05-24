package example

import "fmt"

const (
	theModuleName     = "github.com/starter-go/framework/example"
	theModuleVersion  = "v0.0.0"
	theModuleRevision = 0
)

func Module() {

	const (
		n = theModuleName
		v = theModuleVersion
		r = theModuleRevision
	)

	fmt.Println(n, v, r)
}
