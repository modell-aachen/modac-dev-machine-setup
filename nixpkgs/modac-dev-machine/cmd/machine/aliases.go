package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

const aliasesContent = `# Das Skript qlone klont das Repo und gibt seinen Pfad aus. Ein Skript kann
# das Verzeichnis der Shell nicht wechseln, deshalb macht das diese Funktion.
qlone() {
    local repo_path
    repo_path="$(command qlone "$@")" && cd "$repo_path"
}

_qlone-completion()
{
    COMPREPLY=()
    local cur="${COMP_WORDS[COMP_CWORD]}"

    local repos="
        QwikiContrib
        modac-dev-machine-setup
        modac-shell-helper
        dotfiles
        dotfiles-pandoc
        latex-modac
        qwiki-cli
        qwiki-gitops
        qwikinow-deployment
    "

    COMPREPLY=( $(compgen -W "$repos" -- ${cur}) )
}

# Initialisiert die Unterstuetzung fuer die Befehle 'complete' und 'compdef' in zsh.
if [ -n "$ZSH_VERSION" ]; then
    if ! (( $+functions[compdef] )); then
        autoload -Uz compinit && compinit
    fi
    autoload -Uz bashcompinit && bashcompinit
fi

complete -F _qlone-completion qlone

alias k='kubectl'
complete -o default -F __start_kubectl k

# Kubie spawnt seine Subshell ueber bare 'bash' PATH-Lookup. Wenn irgendwo
# ein bash-minimal (kein progcomp, keine readline) vor dem devbox-Profil im
# PATH liegt, ist die Subshell unbrauchbar (shopt/complete-Fehler, keine
# Pfeiltasten). Wir ziehen das devbox-Profil-bin gezielt fuer den kubie-Call
# nach vorne, damit unsere bashInteractive zuerst gefunden wird.
__modac_kubie() {
    local devbox_bin="$HOME/.local/share/devbox/global/default/.devbox/nix/profile/default/bin"
    PATH="$devbox_bin:$PATH" command kubie "$@"
}
kctx() { __modac_kubie ctx "$@"; }
kns()  { __modac_kubie ns  "$@"; }

# Completion fuer kctx/kns. Quelle ist 'kubectl config get-contexts -o name'
# bzw. 'kubectl get namespaces -o name' — bewusst kubectl-basiert statt
# kubies _kubie aufzurufen, damit es ohne compinit-Reihenfolge-Magie und
# in bash wie zsh identisch funktioniert.
if [ -n "$ZSH_VERSION" ]; then
    _modac_kctx_zsh() {
        local -a items
        items=(${(f)"$(kubectl config get-contexts -o name 2>/dev/null)"})
        if (( ${#items} == 0 )); then
            _message 'no kube contexts'
            return 1
        fi
        local expl
        _wanted contexts expl 'kube context' compadd -a items
    }
    _modac_kns_zsh() {
        local -a items
        items=(${(f)"$(kubectl get namespaces -o name 2>/dev/null | sed 's|^namespace/||')"})
        if (( ${#items} == 0 )); then
            _message 'no namespaces — enter a kubie context first (kctx)'
            return 1
        fi
        local expl
        _wanted namespaces expl 'kube namespace' compadd -a items
    }
    compdef _modac_kctx_zsh kctx
    compdef _modac_kns_zsh kns
elif [ -n "$BASH_VERSION" ]; then
    _modac_kctx_bash() {
        local cur="${COMP_WORDS[COMP_CWORD]}"
        COMPREPLY=( $(compgen -W "$(kubectl config get-contexts -o name 2>/dev/null)" -- "$cur") )
    }
    _modac_kns_bash() {
        local cur="${COMP_WORDS[COMP_CWORD]}"
        COMPREPLY=( $(compgen -W "$(kubectl get namespaces -o name 2>/dev/null | sed 's|^namespace/||')" -- "$cur") )
    }
    complete -F _modac_kctx_bash kctx
    complete -F _modac_kns_bash kns
fi

# kubie-only: current-context in ~/.kube/config entfernen, damit kubectl
# ausserhalb einer kubie-Subshell keinen impliziten Context hat.
# Nur wenn KUBECONFIG leer ist (sonst wuerden wir die temp-Config von kubie zerschiessen).
if [ -z "$KUBECONFIG" ] && [ -f "$HOME/.kube/config" ] && command -v kubectl >/dev/null; then
    if kubectl --kubeconfig="$HOME/.kube/config" config current-context >/dev/null 2>&1; then
        kubectl --kubeconfig="$HOME/.kube/config" config unset current-context >/dev/null
    fi
fi
`

// aliasesFishContent is the fish counterpart of aliasesContent. The devbox
// plugin loads it from its init hook, so it updates with every machine release.
const aliasesFishContent = `# fish builds fish_complete_path at startup, before devbox extends XDG_DATA_DIRS.
# The completions of the devbox packages are added here, like fish does at
# startup before the last entry (generated_completions).
for dir in (string split : -- $XDG_DATA_DIRS)/fish/vendor_completions.d
    contains -- $dir $fish_complete_path
    or set fish_complete_path $fish_complete_path[1..-2] $dir $fish_complete_path[-1]
end

# direnv's own vendor_conf.d file or a user hook in conf.d may have loaded it.
if command -q direnv; and not functions -q __direnv_export_eval
    direnv hook fish | source
end

# kubectl gets no implicit context outside a kubie shell. Inside kubie,
# KUBECONFIG points to its temporary config, which stays untouched.
if test -z "$KUBECONFIG"; and test -f $HOME/.kube/config; and command -q kubectl
    if kubectl --kubeconfig=$HOME/.kube/config config current-context >/dev/null 2>&1
        kubectl --kubeconfig=$HOME/.kube/config config unset current-context >/dev/null
    end
end

# The abbreviations expand on space, so the completions of kubectl and kubie
# apply. kubie starts a fish subshell here, so the PATH trick that kctx and
# kns need in bash (against a bash-minimal) is not needed.
abbr -a k kubectl
abbr -a kctx kubie ctx
abbr -a kns kubie ns
`

var aliasesCmd = &cobra.Command{
	Use:       "aliases [fish]",
	Short:     "Output shell aliases and completions",
	Long:      "Sets aliases and functions in shell like qlone, k. Without argument for bash and zsh.",
	ValidArgs: []string{"fish"},
	Args:      cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
	RunE: func(cmd *cobra.Command, args []string) error {
		content := aliasesContent
		if len(args) == 1 {
			content = aliasesFishContent
		}
		fmt.Fprint(cmd.OutOrStdout(), content)
		return nil
	},
}
