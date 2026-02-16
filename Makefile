windows:
	GOOS=windows GOARCH=amd64 go build -o target/windows/logs64.txt main.go
	GOOS=windows GOARCH=386 go build -o target/windows/logs32.txt main.go

linux:
	GOOS=linux GOARCH=amd64 go build -o target/linux/logs64.txt main.go
	GOOS=linux GOARCH=386 go build -o target/linux/logs32.txt main.go

android:
	GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -o target/android/logs64.txt main.go
	# GOOS=android GOARCH=arm CGO_ENABLED=0 go build -o target/android/logs32.txt main.go

darwin:
	GOOS=darwin GOARCH=amd64 go build -o target/darwin/logs64.txt main.go

build: windows android linux darwin

run: 
	go run main.go