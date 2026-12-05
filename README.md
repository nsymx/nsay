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

## Installation
Clone the repository, get module updates, code scanning.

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
Please keep in mind that all those steps will be automated with a script in the future.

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