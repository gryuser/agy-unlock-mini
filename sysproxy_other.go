//go:build !windows && !darwin

package main

func detectSystemProxyOS() string {
	return ""
}
