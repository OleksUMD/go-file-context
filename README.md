# Vim GCP+

[![Lint](https://github.com/OleksUMD/go-file-context/actions/workflows/lint.yml/badge.svg?branch=main)](https://github.com/OleksUMD/go-file-context/actions/workflows/lint.yml)
[![Test](https://github.com/OleksUMD/go-file-context/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/OleksUMD/go-file-context/actions/workflows/test.yml)
![Coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fgist.githubusercontent.com%2FOleksUMD%2F559ae5e92577d4b05a04ad0f521d3120%2Fraw%2Fgo-file-context-coverage.json)
[![Build](https://github.com/OleksUMD/go-file-context/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/OleksUMD/go-file-context/actions/workflows/build.yml)
[![Release](https://github.com/OleksUMD/go-file-context/actions/workflows/release.yml/badge.svg?branch=main)](https://github.com/OleksUMD/go-file-context/actions/workflows/release.yml)
[![Version](https://img.shields.io/github/v/tag/OleksUMD/go-file-context?label=Version&sort=semver)](https://github.com/OleksUMD/go-file-context/tags)
![Go](https://img.shields.io/github/go-mod/go-version/OleksUMD/go-file-context?filename=file_parser/go.mod)
![Vim](https://img.shields.io/badge/Vim-9.2%2B-019733?logo=vim&logoColor=white)



Contents
--------

- [Quick Intro](#quick-intro)
- [Installation](#installation)
    - [Requirements](#requirements)
    - [Linux](#linux)
    - [macOS](#macos)
    - [Windows](#windows)
- [Features](#features)
- [User Guide](#user-guide)
- [Commands](#commands)
- [Settings](#settings)
- [Architecture](#architecture)
- [Roadmap](#roadmap)


Quick Intro
-----------

A tiny Vim plugin to summarize .go file content as a list of type/func/etc declarations.
At the beginning of the development, the main goal of this project was learning how to
code in Go and Vim scripts. Now it is a quite fast and ready-to-use helpful plugin.

> Answers No One Asked For!
> What is **GCP+**? Well, it is an acronym made from *Go Code Context Plugin*.
> Why a plus sign at the end of it? Maybe I will add support for some more languages
> in the future(not the nearest future of course:))


Installation
------------

### Requirements

| Min(recommended) Vim Version | Go Compiler Version |         Platform/OS        |
|------------------------------|---------------------|----------------------------|
|             9.2.1470         |      1.26.11        |  Ubuntu 22.04/24.04 x86_64 |

#### Supported Vim Versions

The plenty of new features(enum, classes etc.) are used in the source code of the
plugin. Even though each iteration of the development process has its own release version,
I do not have any concerns about backward compatibility.

> [!NOTE]
> NeoVim doesn't support vim9script as far as I know, so the plugin probably won't work


### Linux

The plugin installation and usage was tested on Ubuntu 22.04 and 24.04(amd64).

***Prerequisites:***

  - Install [Vim](https://github.com/vim/vim#installation). Version >= 9.2.1470
  - Install [Plug](https://github.com/junegunn/vim-plug#installation)

#### Steps

1. Add plugin to your vim configuration file `~/.vimrc`.
For instance:
```vim
call plug#begin()

" ... some other plugin might be here
Plug 'OleksUMD/go-file-context', { 'do': 'make build', 'tag': 'v0.1.19' }
call plug#end()
```
  > [!TIP]
  > The example above is a preferable and the easiest way to install Vim GCP+.
  > First of all, the presence of a tag helps to avoid incompatibility with future releases. Secondly, you do not
  > have to compile everything manually.

2. Install plugin using a corresponding command in the Vim `:PlugInstall`
3. Set the global variable in your vim configuration file `~/.vimrc`

Isn't set by default
```vim
let g:vim_gcp_plugin_enabled=1
```


### MacOS

***Has not been tested yet***


### Windows

***Has not been tested yet***


Features
--------

1. Show list of declarations.
2. Show a brief summary from the source code for any declaration from the list.
3. Show a long summary from the source code for any declaration from the list.
4. Jump directly into the source code of any declaration from the context buffer.


User Guide
----------

1. Install and enable the plugin. See [installation instructions](#installation)
2. Open any file with supported extension(currently only *.go)
shell
```
$ vim main.go
```
3. Open the context's buffer window with the following command:
vim
```
:ToggleContext
```
or use the default shortcut `<leader>l`(list)
4. After all the above, on the right side of the screen you should see
buffer with a list of the Go top level declarations(if the file is not empty).
For instance like on the screenshot:
5. Move cursor to the context buffer with the following command:
vim
```
:JumpToContext
```
or use the default shortcut `<leader>j`(jump)
6. Inside the context buffer move cursor by the standard vim motions to any line
with declared statement; press `<CR>`(Enter). Now you are on the corresponding
line in the source file.
7. Open another .go file in the current vim window. The context now is changed
according to the content of the new file.
8. Run the command `:ToggleContext` again or use the shortcut `<leader>l` to close
the context buffer.
> [!TIP]
> If your cursor is inside the context buffer you can simply press `q` to close it.

Commands
--------

At the moment, there are only two commands available that can be overriden
through  the `.vimrc` configuration file.

### The `JumpToContext` command

`:JumpToContext` moves cursor directly to the context buffer.

```vim
nnoremap <buffer> <leader>j :JumpToContext<CR>
```
> [!TIP]
> To go back just press `<Enter>`.

### The `ToggleContext` command

`:ToggleContext` hides/shows the buffer context window.

```vim
nnoremap <buffer> <leader>l :ToggleContext<CR>
```


Settings
--------
All settings are optional and have default values except the following one.

```vim
"says Vim to use the plugin
let g:vim_gcp_plugin_enabled = 1
```
> [!NOTE]
> Restart Vim after any setting is changed.


### The `g:vim_gcp_plugin_log_level` option
Set the logging level on the client side of the plugin.
This option is case insensitive.

Default: `'error'`

```vim
let g:vim_gcp_plugin_log_level = 'Debug'
```

### The `g:vim_gcp_plugin_buff_win_width` option
Set a width of the context buffer window.
The min(default) value is `40` characters.
The max value is `120` characters.

Default: `40`

```vim
let g:vim_gcp_plugin_buff_win_width = 50
```

### The `g:vim_gcp_plugin_show_tip` option
When the option is set to `1` the context
buffer shows a brief information from source
code for the current line under cursor.

Default: `1`

```vim
let g:vim_gcp_plugin_show_tip = 50
```

### The `g:vim_gcp_plugin_show_pro_tip` option
When the option is set to `1` it allows user
unfold the small tip popup into bigger one with
more information.

Default: `0`

```vim
let g:vim_gcp_plugin_show_pro_tip = 1
```

### The `g:vim_gcp_plugin_tip_timeout` option
Duration in seconds for the tip popup.
If `g:vim_gcp_plugin_show_tip` is set to `0`
this option does nothing.

Default: `3`

```vim
let g:vim_gcp_plugin_tip_timeout = 5
```


Architecture
------------

The plugin has a simple client-sever architecture.
Vim as the client sends absolute path of the currently active buffer to the server.
Communication channel is [JRPC-2.0](https://www.jsonrpc.org/specification). The server is written in a pure Go.
The response consists of the filepath and a list of lines. The client caches the response and renders the context's buffer window.
> [!NOTE]
> Only .go files are supported. Everything else is ignored.


Roadmap
-------
1. Bugs fixes.
2. Writing tests on the client side.
2. Code cleanup and small refactoring/improvements on the client side.
3. Logger overthinking and refactoring.
4. More customizable colorscheme.
5. Reuse the server that is already running, instead of launching the new one everytime vim is opened.
6. Add support for other languages(Python, C/C++, Rust, maybe vim9script itself)
