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
- [Options](#options)
- [Architecture](#architecture)
- [Roadmap](#roadmap)


Quick Intro
-----------

A tiny Vim plugin to summarize .go file content as a list of type/func/etc declarations.
At the beginning of the development, the main goal of this project was learning how to
code in Go and Vim scripts. Now it is a quite fast and ready-to-use helpful plugin.
![Plugin Demo](<url/for/image.gif)

What is **GCP+**? Well, it is an acronym made from *Go Code Context Plugin*.
Why a plus sign at the end of it? Maybe I will add support for some more languages
in the future(not the nearest future of course:))


Installation
------------

### Requirements

| Min(recommended) Vim Version | Go Compiler Version |
|------------------------------|---------------------|
|             9.2.1470         |      1.26.11        |

#### Supported Vim Versions

The plenty of new features(enum, classes etc.) are used in the source code of the
plugin. Even though each iteration of the development process has its own release version,
I do not have any concerns about backward compatibility.

> [!NOTE]
> NeoVim doesn't support vim9script as far as I know, so the plugin probably won't work


### Linux 64-bit

The plugin installation and usage was tested on Ubuntu 22.04 and 24.04(amd64).

#### Steps

***Prerequisites***:

    - Install [Vim](https://github.com/vim/vim#installation). Version >= 9.2.1470
    - Install [Plug](https://github.com/junegunn/vim-plug#installation)

1. Add plugin to your vim configuration file `~/.vimrc`
For instance:
```vim
call plug#begin()

" ... some other plugin might be here
Plug 'OleksUMD/go-file-context', { 'do': 'make build', 'tag': 'v0.1.19' }
call plug#end()
```
  > [!TIP]
  > The example above is a preferable and easiest way to install Vim GCP+.
  > First of all, the presence of a tag helps to avoid incompatibility with future releases. Secondly, you do not
  > have to compile everything manually.

2. Install plugin using a corresponding command in the Vim `:PlugInstall`
3. Set the global variable in your vim configuration file `~/.vimrc`

Default: `0`
```vim
let g:go_decl_plugin_enabled=1
```


### MacOS

***Have not been tested yet***


### Windows

***Have not been tested yet***


Features
--------


User Guide
----------


Options
-------


Architecture
------------


Roadmap
-------
