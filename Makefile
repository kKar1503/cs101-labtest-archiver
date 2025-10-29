.PHONY: all clean windows linux mac-intel mac-arm

all: windows linux mac-intel mac-arm

windows:
	mkdir -p bin
	GOOS=windows GOARCH=amd64 go build -o bin/archiver.exe main.go

linux:
	mkdir -p bin
	GOOS=linux GOARCH=amd64 go build -o bin/archiver-linux main.go

mac-intel:
	mkdir -p bin
	GOOS=darwin GOARCH=amd64 go build -o bin/archiver-mac-intel main.go

mac-arm:
	mkdir -p bin
	GOOS=darwin GOARCH=arm64 go build -o bin/archiver-mac-arm main.go

clean:
	rm -rf bin
