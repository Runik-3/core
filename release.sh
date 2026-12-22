#!/bin/bash
set -euo pipefail

# Takes a version name like v1.0.0

GREEN=$'\e[0;32m'
RESET=$'\e[0m'

if [[ -z $1 ]];
  then
  echo "please provide a release version"
fi

# Drop the v from version name (eg. v1.0.0 becomes 1.0.0)
clean_name=${1#v}

# Write version to config and update assets
VERSION="$clean_name" yq -i '.info.version = strenv(VERSION)' build/config.yml &&\
make update-assets

# Make and push git tag
if [[ $(git describe --tags) != $1 ]];
then 
  echo $1 > version
  git add version build
  git commit -m "build: $1"
  git tag $1

  git push
  git push origin tag $1

  echo "$GREEN
Release $1 successfully created."
fi
