#!/bin/zsh

setopt PROMPT_SUBST
export PS1=" \$(git_tag) $ "
alias g="git reset --hard; git checkout"