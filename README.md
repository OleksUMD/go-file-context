
# Vim GCP+

[![Lint](https://github.com/OleksUMD/go-file-context/actions/workflows/lint.yml/badge.svg?branch=main)](https://github.com/OleksUMD/go-file-context/actions/workflows/lint.yml)
[![Test](https://github.com/OleksUMD/go-file-context/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/OleksUMD/go-file-context/actions/workflows/test.yml)
![Coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fgist.githubusercontent.com%2FOleksUMD%2F559ae5e92577d4b05a04ad0f521d3120%2Fraw%2Fgo-file-context-coverage.json)
[![Build](https://github.com/OleksUMD/go-file-context/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/OleksUMD/go-file-context/actions/workflows/build.yml)
[![Release](https://github.com/OleksUMD/go-file-context/actions/workflows/release.yml/badge.svg?branch=main)](https://github.com/OleksUMD/go-file-context/actions/workflows/release.yml)
[![Version](https://img.shields.io/github/v/tag/OleksUMD/go-file-context?label=Version&sort=semver)](https://github.com/OleksUMD/go-file-context/tags)
![Go](https://img.shields.io/github/go-mod/go-version/OleksUMD/go-file-context?filename=server/gateway/go.mod)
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

A tiny Vim plugin to summarize .go file content as a list of declarations(type, func, etc.).
At the beginning of the development, the main goal of this project was learning how to
code in Go and Vimscript. Now it is a quite fast and ready-to-use helpful plugin.

<img width="800" height="416" alt="intro" src="https://github.com/user-attachments/assets/91a918e4-fd23-47c0-b676-0ebe86fba39d"/>

---
> Answers No One Asked For!
>
> 1. What is **GCP+**?
> Well, it is an acronym made from *Go Code Context Plugin*.
>
> 2. Why a plus sign at the end of it?
> Maybe I will add support for some more languages in the future(not the nearest future, of course:))
---


Installation
------------

### Requirements

> [!NOTE]
> The information from the table below doesn't mean that the plugin won't work on your
> machine. The table shows what kind of the OS environment was used to test it.

| Min(recommended) Vim Version | Go Compiler Version |         Platform/OS        |
|------------------------------|---------------------|----------------------------|
|             9.2.1470         |      1.26.11        |  Ubuntu 22.04/24.04 x86_64 |
|             9.2.1514         |      1.26.3         |    Windows 10/11 x86_64    |

#### Supported Vim Versions

Plenty of new features(enums, classes, etc.) are used in the source code of the
plugin. Even though each iteration of the development process has its own release version,
I do not have any concerns about backward compatibility.

> [!NOTE]
> NeoVim doesn't support vim9script as far as I know, so the plugin probably won't work
>
> The vast majority of Vim plugin managers(probably all of them) require [Git](https://git-scm.com/install/linux)
> on the board


### Linux

The plugin installation and usage were tested on Ubuntu 22.04 and 24.04(amd64).

***Prerequisites:***

  - Install [Vim](https://github.com/vim/vim#installation). Version >= 9.2.1470
  - Install [Plug](https://github.com/junegunn/vim-plug#installation) or [Vundle](https://github.com/vundlevim/vundle.vim)
  - Install [Go](https://go.dev/doc/install). Version >= 1.26.11

#### Steps

1. Add the plugin to your Vim configuration file `~/.vimrc`.
For instance:
```vim
call plug#begin()

" ... some other plugin might be here
Plug 'OleksUMD/go-file-context', { 'do': ':call gcp_server#build#run()' }
call plug#end()
```

or Vundle example:
```vim
call vundle#begin()

" ... some other plugin might be here
Plugin 'OleksUMD/go-file-context', { 'do': ':call gcp_server#build#run()' }
call vundle#end()
```

  > [!TIP]
  > The example above is preferable and the easiest way to install Vim GCP+.
  > You do not have to compile everything manually.

2. Install the plugin using the corresponding command in Vim `:PlugInstall`
3. Set the global variable in your Vim configuration file `~/.vimrc`

Isn't set by default
```vim
let g:vim_gcp_plugin_enabled=1
```


### Windows

The plugin installation and usage were tested on Windows 10/11(amd64).

> [!NOTE]
> The tests were carried out using [an official Microsoft](https://www.microsoft.com/en-us/software-download/windows11) `.iso` image in the VirtulBox.

***Prerequisites:***

  - Install [Vim](https://github.com/vim/vim#installation). Version >= 9.2.1470
  - Install [Plug](https://github.com/junegunn/vim-plug#installation) or [Vundle](https://github.com/vundlevim/vundle.vim)
  - Install [Go](https://go.dev/doc/install). Version >= 1.26.11

#### Steps

1. Add the plugin to your Vim configuration file `~\_vimrc`.
For instance:
```vim
call plug#begin('~\vimfiles\plugged')

" ... some other plugin might be here
Plug 'OleksUMD/go-file-context', { 'do': ':call gcp_server#build#run()' }
call plug#end()
```

or Vundle example:
```vim
call vundle#begin('~\vimfiles\plugged')

" ... some other plugin might be here
Plugin 'OleksUMD/go-file-context', { 'do': ':call gcp_server#build#run()' }
call vundle#end()
```


### MacOS

***Has not been tested yet***


Features
--------

1. Show list of declarations.
2. Show brief info from the source code for any declaration from the list.
3. Show long info from the source code for any declaration from the list.
4. Jump directly into the source code of any declaration from the context buffer.


User Guide
----------

1. Install and enable the plugin. See [installation instructions](#installation)
2. Open any file with a supported extension(currently only *.go)
```shell
$ vim main.go
```
3. Open the context's buffer window with the following command:
```vim
:ToggleContext
```
or use the default shortcut `<leader>l`(list)

<img width="800" height="416" alt="toggle" src="https://github.com/user-attachments/assets/44044f4c-5c02-4205-a966-0759f37643b5" />

4. After all the above, on the right side of the screen you should see a buffer with a list of the Go top-level declarations
(if the file is not empty).
For instance, like in the screenshot:
5. Move the cursor to the context buffer with the following command:
```vim
:JumpToContext
```
or use the default shortcut `<leader>j`(jump)

<img width="800" height="416" alt="jump_to" src="https://github.com/user-attachments/assets/ef4b968f-43ad-4239-a7e8-cb364b0e5b0f" />

6. Inside the context buffer, move the cursor by the standard Vim motions to any line
with a declared statement; press `<CR>`(Enter). Now you are on the corresponding line in the source file.

<img width="800" height="416" alt="move_to_decl" src="https://github.com/user-attachments/assets/c602647e-272a-4279-a1e0-5d3e6d16198e" />

8. Open another .go file in the current Vim window. The context now is changed
according to the file's content.
9. Run the command `:ToggleContext` again or use the shortcut `<leader>l` to close
the context buffer.
> [!TIP]
> If your cursor is inside the context buffer, you can press `q` to close it.

Commands
--------

At the moment, there are only two commands available that can be overridden
through  the `.vimrc` configuration file.

> [!TIP]
> The default `<leader>` key in Vim is a backslash - `\`.

### The `JumpToContext` command

`:JumpToContext` moves the cursor directly to the context buffer.

```vim
nnoremap <buffer> <leader>j :JumpToContext<CR>
```
> [!TIP]
> To go back, just press `<Enter>`.

### The `ToggleContext` command

`:ToggleContext` hides/shows the buffer context window.

```vim
nnoremap <buffer> <leader>l :ToggleContext<CR>
```

### The `RebuildGCPServer` command

In case the installation failed, you can try to rebuild the server's binary.
It is better do not touch this command unless you are 100% sure what you are doing.

`:RebuildGCPServer` rebuilds the server's binary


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
This option is case-insensitive.

Default: `'error'`

```vim
let g:vim_gcp_plugin_log_level = 'Debug'
```

### The `g:vim_gcp_plugin_buff_win_width` option
Set the width of the context buffer window.
The min(default) value is `40` characters.
The max value is `120` characters.

Default: `40`

```vim
let g:vim_gcp_plugin_buff_win_width = 50
```

### The `g:vim_gcp_plugin_show_tip` option
When the option is set to `1` the context
buffer shows brief information from the source
code for the current line under the cursor.

Default: `1`

```vim
let g:vim_gcp_plugin_show_tip = 50
```

<img width="800" height="416" alt="brief_tip" src="https://github.com/user-attachments/assets/0fd0a446-558b-4973-9137-1a5a8ae4d80e" />

### The `g:vim_gcp_plugin_show_pro_tip` option
When the option is set to `1` it allows the user to
unfold the small tip popup into a bigger one with
more information.

Default: `0`

```vim
let g:vim_gcp_plugin_show_pro_tip = 1
```
<img width="800" height="416" alt="pro_tip" src="https://github.com/user-attachments/assets/ffce7a50-f518-453c-975a-27bda3e4e598" />

### The `g:vim_gcp_plugin_tip_timeout` option
Duration in seconds for the tip popup.
If `g:vim_gcp_plugin_show_tip` is set to `0`
this option does nothing.

Default: `3`

```vim
let g:vim_gcp_plugin_tip_timeout = 5
```

### The `g:vim_gcp_show_server_logs` option
Outputs the server's Stderr in the Vim console.

Default: `0`

```vim
let g:vim_gcp_show_server_logs = 1
```

### The `g:vim_gcp_plugin_max_parsers` option
The number of simultaneously parsed files.
Other files are waiting in a queue at that moment.

Default: `5`

```vim
let g:vim_gcp_plugin_max_parsers = 10
```

### The `g:vim_gcp_plugin_log_format` option
The server's logger output format.
Valid values are: `text|json`

Default: `text`

```vim
let g:vim_gcp_plugin_log_format = "json"
```


### The `g:vim_gcp_plugin_log_output` option
The server's logger output.
Valid values are: `stderr|file|discard`

Default: `stderr`

```vim
let g:vim_gcp_plugin_log_output = "file"
```

### The `g:vim_gcp_plugin_log_max_filesize` option
The size of each log file in megabytes. Maximum is 20 MB.
If `g:vim_gcp_plugin_log_output` is **NOT SET** to `file`
this option does nothing.

Default: `10`

```vim
let g:vim_gcp_plugin_log_max_filesize = 14
```

### The `g:vim_gcp_plugin_log_max_lifespan` option
The time duration in **DAYS** the logs are stored
locally before permanently removed.
If `g:vim_gcp_plugin_log_output` is **NOT SET** to `file`
this option does nothing.

Default: `30`

```vim
let g:vim_gcp_plugin_log_max_lifespan = 15
```

### The `g:vim_gcp_plugin_log_backup_count` option
The number of times the server rotates the log files
before it starts to replace the first one.
If `g:vim_gcp_plugin_log_output` is **NOT SET** to `file`
this option does nothing.

Default: `5`

```vim
let g:vim_gcp_plugin_log_backup_count = 10
```

Architecture
------------

The plugin has a simple client-server architecture.
Vim, as the client, sends the absolute path of the currently active buffer to the server.
The communication channel is [JRPC-2.0](https://www.jsonrpc.org/specification). The server is written in pure Go except the python
parser.
The response consists of the file path and a list of lines. The client caches the response and renders the context's buffer window.
> [!NOTE]
> Only .go and .py files are supported. Everything else is ignored.


Roadmap
-------

1. Bug fixes.
2. Logger overthinking and refactoring.
3. More customizable color scheme.
4. Add support for other languages(C/C++, Rust, maybe vim9script itself)
