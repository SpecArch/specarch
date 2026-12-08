#!/bin/sh
# Writes Sources/SpecArchKit/Schemas.swift from ../schema, ../idioms and the
# rules of Bahasa Indonesia Teknik Sederhana, so the binary carries the same
# schemas editors use, the idioms the Go build ships and the word lists of
# the bits check. A test fails when they differ.
set -e
cd "$(dirname "$0")"
out=Sources/SpecArchKit/Schemas.swift
{
  echo '// Written by embed-schemas.sh from ../schema, ../idioms and ../standards. Do not edit; run the script.'
  echo
  echo 'let designSchemaJSON = #"""'
  cat ../schema/specarch-design-1.0.schema.json
  echo '"""#'
  echo
  echo 'let earlierDesignSchemaJSON = #"""'
  cat ../schema/specarch-design-0.3.schema.json
  echo '"""#'
  echo
  echo 'let implementationSchemaJSON = #"""'
  cat ../schema/specarch-implementation-1.0.schema.json
  echo '"""#'
  echo
  echo 'let earlierImplementationSchemaJSON = #"""'
  cat ../schema/specarch-implementation-0.1.schema.json
  echo '"""#'
  echo
  echo 'let recordSchemaJSON = #"""'
  cat ../schema/specarch-record-1.0.schema.json
  echo '"""#'
  echo
  echo 'let earlierRecordSchemaJSON = #"""'
  cat ../schema/specarch-record-0.1.schema.json
  echo '"""#'
  echo
  echo 'let estateSchemaJSON = #"""'
  cat ../schema/specarch-estate-1.0.schema.json
  echo '"""#'
  echo
  echo 'let earlierEstateSchemaJSON = #"""'
  cat ../schema/specarch-estate-0.1.schema.json
  echo '"""#'
  echo
  echo 'let idiomSchemaJSON = #"""'
  cat ../schema/specarch-idiom-1.0.schema.json
  echo '"""#'
  echo
  echo 'let earlierIdiomSchemaJSON = #"""'
  cat ../schema/specarch-idiom-0.1.schema.json
  echo '"""#'
  echo
  echo '/// The rules of Bahasa Indonesia Teknik Sederhana, as the Go package in'
  echo '/// standards/bahasa-indonesia-teknik-sederhana embeds them.'
  echo 'let bitsRulesJSON = #"""'
  cat ../standards/bahasa-indonesia-teknik-sederhana/aturan.json
  echo '"""#'
  echo
  echo '/// The shipped idioms, by their path under idioms/, as idioms/embed.go embeds them.'
  echo 'let shippedIdiomFiles: [(path: String, text: String)] = ['
  for f in $(cd .. && ls idioms/*/*.specarch-idiom.yaml | LC_ALL=C sort); do
    echo "    (\"$f\", #\"\"\""
    cat "../$f"
    echo '"""#),'
  done
  echo ']'
} > "$out"
