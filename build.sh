#!/bin/bash

readonly APP=kit-list-ips

if [ $# -eq 0 ]; then
    go build -ldflags "-w -s" -o $APP *.go
	# upx --best $APP >/dev/null
	cp -rf $APP ~/bin/$APP
	# GOOS=windows GOARCH=amd64 go build -ldflags "-w -s" -o /mnt/d/.go/bin/$APP.exe *.go
	GOOS=darwin GOARCH=arm64 go build -ldflags "-w -s" -o bin/$APP-xos-arm *.go
else
    go build -ldflags "-w -s -X main.env=${1}" -o $APP *.go
	# upx --best $APP >/dev/null
	cp -rf $APP ~/bin/$APP
	# GOOS=windows GOARCH=amd64 go build -ldflags "-w -s -X main.env=${1}" -o /mnt/d/.go/bin/$APP.exe *.go
	GOOS=darwin GOARCH=arm64 go build -ldflags "-w -s -X main.env=${1}" -o bin/$APP-xos-arm *.go
fi