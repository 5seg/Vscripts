#!/bin/bash

# In progress

# === Configurations ===

# Bedrock Dedicated Server path (must be absolute path)
serverPath=$(realpath "../endstone/bedrock_server")
# Backup directory path (must be absolute path)
savePath=$(realpath "../mcbackups")
# Include files
includes=(
  'server.properties'
  'worlds'
  'permissions.json'
  'allowlist.json'
  'packetlimitconfig.json'
  'plugins'
#  'resource_packs'
#  'behavior_packs'
)
# Exclude files
excludes=(
  'plugins/.local/**'
)

# === DO NOT EDIT ===

date=$(date "+%Y-%m-%d %k-%M")

# === === === === ===

# Check zip command is available
if ! command -v zip > /dev/null; then
  echo "You need to install zip command to run this script."
  exit 1
fi

# Build args
exclude_args=()
for e in "${excludes[@]}"; do
  exclude_args+=("-x" "${e}")
done

echo Server path: $serverPath
echo Save path: $savePath

# mkdir & cd
mkdir -p "$savePath" || { echo "Failed to create backup directory"; exit 1; }
cd "${serverPath}" || { echo "Failed to change directory (wrong path?)"; exit 1; }

echo ${exclude_args[@]}

echo Running...
shopt -s nullglob

# === dry-run ===
#for p in "${includes[@]}"; do
#  if [ -e "$p" ]; then
#    find "$p" -type f
#  fi
#done

zip -r "${savePath}/mcbackup-${date}".zip "${includes[@]}" "${exclude_args[@]}" || { echo "Failed to create backup"; exit 1; }

echo Backup Created!
