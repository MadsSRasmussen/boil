# boil

boil is a CLI application that allows the creation of custom templates for bootstrapping projects.

## Table of contents

- [Installation](#installation)
- [Configuration](#configuration)
- [Usage](#usage)

## Installation

boil can be installed with go via the following command:

```bash
go install go.studsgaard.dev/boil@latest
```

This will install boil to your `$GOPATH`. Make sure your `$GOPATH` is in your `PATH`.

To verify installation, run: `boil version`. This should print a version string to the console.

## Configuration

Configuration and user data should be located at `~/.config/boil`.

This directory should contain a `config.json` as well as a `templates/` directory.

The following is a small example layout:

```text
~/.config/boil/
├── config.json
└── templates/
    └── go-cli/
        ├── README.md.tmpl
        └── go.mod.tmpl
```

## Usage

boil does not come with any built-in templates. You are to create your own, using the go `text/template` library syntax.

Create a template by creating a directory under `~/.config/boil/templates` with the name of your template (e.g. `go-cli`).

Running `boil list` should now list *go-cli* as a template.

### Variables

Use the go standard library `text/template` syntax for referencing variables. Variables are defined in the `~/.config/boil/config.json` file.

An example configuration file could be:

```json
{
    "variables": {
        "GoVanityDomain": "go.studsgaard.dev",
        "GoVersion": "1.26.1"
    }
}
```

**Please note that the variable `Name` is reserved for the project name when creating a new project.** This will always be overwritten when creating a template via the `boil new` command.

Referencing variables just uses the template syntax:

`~/.config/boil/templates/go-cli/README.md.tmpl`
```md
# {{ .Name }}
```

`~/.config/boil/templates/go-cli/go.mod.tmpl`
```txt
module {{ .GoVanityDomain }}/{{ .Name }}

go {{ .GoVersion }}
```
