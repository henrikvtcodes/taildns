package util

import (
	"fmt"
)

// FormDomains creates the two root domains based on arguments provided
func FormDomains(machineRoot, cnameRoot, overallRoot string) (string, string) {
	if machineRoot == "" && overallRoot != "" {
		machineRoot = fmt.Sprintf("ts.%s", overallRoot)
	}
	if cnameRoot == "" {
		cnameRoot = overallRoot
	}
	return machineRoot, cnameRoot
}
