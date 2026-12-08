# ccat
`ccat` is the colorizing `cat`. It works similar to `cat` but displays content with syntax highlighting.

## Supported Languages

* JavaScript
* Java
* Ruby
* Python
* Go
* C
* JSON

Colored terminal output uses the Go-native Chroma lexer registry and its built-in Monokai style. Chroma is linked into the `ccat` executable; no `bat` command or runtime syntax assets are required. This is similar to bat's Monokai Extended theme, but the parser and colors are not byte-for-byte identical. The list above describes the built-in legacy highlighter, still used by `--html` and when an explicit `--bg` or `-G` palette is selected.

## Installation

### Standalone

`ccat` can be easily installed as an executable.
Download the latest [compiled binaries](https://github.com/PhateValleyman/ccat/releases) and put it in your executable path.

### From source

Prerequisites:
- [Git](http://git-scm.com/book/en/v2/Getting-Started-Installing-Git)
- [Go](https://golang.org/doc/install) 1.4+

```
$ go install github.com/PhateValleyman/ccat@latest
```

## Completion

### Bash

To enable completion in the current Bash session:

```bash
source <(ccat --completion)
```

You can also save the generated script and source it from `~/.bashrc`:


```bash
ccat --completion > ~/.ccat-completion.bash
echo 'source ~/.ccat-completion.bash' >> ~/.bashrc
```

The `-c` shorthand is equivalent to `--completion`.

## Usage

```
$ ccat FILE1 FILE2 ...
$ ccat FILE1 FILE2 ... --html # output in HTML
$ ccat --bg=dark FILE1 FILE 2 ... # dark background
$ ccat -G String="_darkblue_" -G Plaintext="darkred" FILE # set color codes
$ ccat --palette # show palette
$ ccat # read from standard input
$ curl https://raw.githubusercontent.com/owenthereal/ccat/master/main.go | ccat
```

By default, `ccat` uses Chroma's embedded `monokai` style for colored terminal output. `--color=auto` only adds colors when stdout is a terminal; `--color=always` forces them. The legacy `--bg`/`-G` palette and `--html` mode remain available for compatibility.

It's recommended to alias `ccat` to `cat`:

```
alias cat=ccat
```

The overhead of `ccat` comparing to `cat` is mimimum:

```
$ wc -l main.go
123 main.go
$ time cat main.go > /dev/null
cat main.go > /dev/null  0.00s user 0.00s system 61% cpu 0.005 total
$ time ccat main.go > /dev/null
ccat main.go > /dev/null  0.00s user 0.00s system 78% cpu 0.007 total
```

You can always invoke `cat` after aliasing `ccat` by typing `\cat`.

## Alternatives

`ccat` is designed to be distributed in one binary, run at native speed
and follow the POSIX standards. There're alternatives out there.
Use them at your own risk :):

* [pygments](http://pygments.org/)
* [source-highlight](https://www.gnu.org/software/src-highlite/)
