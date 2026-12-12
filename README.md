# Goals

the goal for this project is to rewrite the previous merka app (written in D programming language)
in Go. the rewrite will be 100% backwards compatible with the features of the older version. when the rewrite is done
the app will also be getting new updates to its UI alongside new features and performance improvemnts.

## PLANED FOR THE FUTURE

- Clean up and add better UI for the main file in cmd
- Fix all TODO's
- (maybe) Add the option Write work information to csv or excel file
- (maybe) Add the option to edit work, monjog, price_tags and ...

## Debugging

```shell
# Start the debugger
$ dlv debug --headless --api-version=2 --listen=127.0.0.1:43000 .\cmd\merka

# Connect to it from another terminal
$ dlv connect 127.0.0.1:43000
```

## Building

in order to build from source run the following command:

``` shell
$ go build ./cmd/merka
# or in powershell
$ go build .\cmd\merka
```
