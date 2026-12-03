#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

mkdir -p docs
{
  echo "# API-документация калькулятора"
  echo
  echo 'Документ автоматически формируется из комментариев Go с помощью команды go doc example.com/go-calculator/calculator.'
  echo
  echo 'Обновляется при каждом запуске workflow GitHub Actions. В CI создаётся артефакт api-documentation.'
  echo
  echo '```text'
  go doc example.com/go-calculator/calculator
  echo '```'
} > docs/API.md

printf 'Документация создана: docs/API.md\n'
