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
Clone the repository and update module dependencies:
```bash
git clone --depth=1 https://github.com/nsymx/nsay.git

cd nsay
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
