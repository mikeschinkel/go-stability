module test

go 1.27.0

require (
	github.com/mikeschinkel/go-cliutil v0.7.0
	github.com/mikeschinkel/go-dt v0.8.0
	github.com/mikeschinkel/go-stability/cmd/go-stability v0.0.0
	github.com/mikeschinkel/go-stability/stability v0.0.0
)

require (
	github.com/mikeschinkel/go-cfgstore v0.5.0 // indirect
	github.com/mikeschinkel/go-dt/appinfo v0.4.0 // indirect
	github.com/mikeschinkel/go-dt/dtx v0.3.0 // indirect
	github.com/mikeschinkel/go-logutil v0.2.1 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/term v0.48.0 // indirect
)

replace (
	github.com/mikeschinkel/go-stability/cmd/go-stability => ../cmd/go-stability
	github.com/mikeschinkel/go-stability/stability => ../stability
)
