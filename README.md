# Dot Files

Personal dot files managed with [Chezmoi](https://www.chezmoi.io/).

## Usage

Set the chezmoi source alias, then preview and apply:

```sh
alias chezmoi='chezmoi --source ~/Code/github.com/dmikalova/dotfiles'
chezmoi status
chezmoi diff
chezmoi apply
```

Add a file to chezmoi:

```sh
chezmoi add ~/.config/example/config.toml
```

Edit a managed file:

```sh
chezmoi edit ~/.zshrc
```

## Secrets

`secrets` opens the Keychain secrets. Its subcommands give a secret to another
command and never print it. Run `secrets help` for the sources and examples.

```sh
secrets pg tasks -- psql -c 'select count(*) from tasks.items'
secrets run TASKS_TOKEN=gcp:tasks-owner/TASKS_OWNER_TOKEN -- tasks next
```

`secrets hook` is a Claude Code hook. It refuses a Bash command that reads a
secret in the clear. The Claude Code settings in this repo turn it on.

Install the command after a change:

```sh
go build -C tools/secrets -o ~/.local/bin/secrets .
```
