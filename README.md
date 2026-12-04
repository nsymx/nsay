# Nsay
Nsay is a very small, bare-bones cowsay-like program.

```go
 ──────────────╮
| Hello, world |
╰──────────────
         \     /         
          \
             /
        /\_____/\
       /         \
       ] |X   X| [
      <     -     >
      (           )
       \/-vvvv-\/
        )      (
        {######}
         \____/
```

## Why it exists?
Why not? (If not satisfied with that answer, ask yourself why you exist, thank me later). \
Also, it may be useful for those who want to get their feet wet with [Go](https://go.dev), thanks to the simplicity and size of the code base.

## Requirements
It may work on other Operating systems as well, but the linux is our main scope. \
For the architecture, any x86_64 / amd64 systems should work just fine. 

## Installation
Basically, you need a verified, built binary in your `$PATH`. \

If you get errors, either the binary is not an executable (Permissions), \
or the dependencies for the module are out of date (dependabot).

To fix this, run the following from inside the project's folder:
```bash
go get -u ./... && go mod tidy
```

Then, rebuild the binary and make it executable:
```bash
go build -o nsay . && chmod +x nsay
```

You can now move it to your `$PATH` or `$GOPATH` and tada!

Please keep in mind that all those steps will be automated with a script \
in the future.

## Usage
Print the latest version:
```bash
nsay -v
```

Run without arguments to make it display a default message:
```bash
nsay
```

To display a custom message:
```bash
nsay "This is my custom message"
```