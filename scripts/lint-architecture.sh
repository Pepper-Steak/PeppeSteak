#!/bin/sh
# DDD の依存方向を dependency-cruiser で検査する。規則は .dependency-cruiser.json。
set -eu

cd -- "$(dirname -- "$0")/.."

# SWC は初回の読み込みで native addon を cache に展開する。
# 既定の場所でアクセス権のエラーになる Windows 環境があるため、ホームの下を既定にする。
: "${SWC_NATIVE_BINDING_CACHE:=${USERPROFILE:-$HOME}/.peppesteak-swc-cache}"
export SWC_NATIVE_BINDING_CACHE

# dependency-cruiser は SWC を読み込めないと、エラーにせず別の parser で解析する。
# 先に読み込み、読み込みの失敗を検査の失敗にする。
exec node --import @swc/core node_modules/dependency-cruiser/bin/dependency-cruiser.mjs \
	frontend/main.tsx frontend/vite.config.ts frontend/manualMockPlugin.ts frontend/src e2e --output-type err-long
