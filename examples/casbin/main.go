package main

import (
	"fmt"

	"github.com/casbin/casbin/v3"
)

func main() {
	e, err := casbin.NewEnforcer("conf/model.conf", "conf/policy.csv")
	if err != nil {
		println(err.Error())
	}

	rules, err := e.GetImplicitResourcesForUser("alice")
	if err != nil {
		// handle the error
	}

	objects := make([]string, 0, len(rules))
	seen := make(map[string]bool)

	for _, rule := range rules {
		obj := rule[1]
		if !seen[obj] {
			objects = append(objects, obj)
			seen[obj] = true
		}
	}

	fmt.Println(objects) // [data1 data2] for the policies shown
}
