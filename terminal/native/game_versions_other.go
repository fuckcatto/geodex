//go:build !windows

package main

import "errors"

func loaderBinaryVersion(path string)(string,error){return "",errors.New("Windows loader version detection requires Windows")}
