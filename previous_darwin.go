package main

import "os/exec"

func swiftConfig() (config, error) {
	b, e := exec.Command("/usr/bin/defaults", "export", bundle, "-").Output()
	if e != nil {
		return config{}, e
	}
	return decodePrefs(b)
}
