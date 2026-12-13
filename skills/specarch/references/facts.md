# specarch facts

```
specarch facts <language> <folder> <dump> [--dry-run]
```

Write the code-facts dump extract reads of a committed folder.

Reads a committed folder of code with the reader of its language. It
writes the code-facts dump that specarch extract of that language
reads (docs/reading-code.md, ADR-116). The dump holds the version of
the format, the reader's name and version, and the folder's path from
its repository's root. It holds the commit that last changed the
folder. It holds every tracked file the reader reads, with the number
of its syntax errors, and every fact the reader gives. It is what
tools/code-facts/dump-*.sh run in a checkout. So a team with the
installed binary and no checkout makes the same dump.

The folder is read in its git repository, run without the user's or
the system's configuration. A folder with changes not committed, or
with files neither tracked nor ignored, is refused, and the refusal
names them. A folder no commit has changed is refused too, since no
commit would name what the facts were read from. A dump file can be in
another repository than the code's, one holding the code's as a
submodule. Then the dump names that submodule's folder as its
repository, so extract reads the code at the commit the gitlink pins.
A dump file in a repository that does not hold the code's is refused.

javascript reads the tracked JavaScript, TypeScript and Vue files
under the folder, and the tsconfig.json and jsconfig.json files there.
It does not read the .d.ts files. It uses the TypeScript compiler
inside this binary (third_party/typescript-go) and its Vue reader. It
reads no file outside them: no node_modules, no Node. swift and dart
read the tracked .swift or .dart files with the reader of
readers/swift or readers/dart. This binary holds that reader with the
lock file that pins every dependency. The reader is written once into
the user's cache, named by a hash of its files. The cache is
`$XDG_CACHE_HOME/specarch/readers/<language>-<hash>`, else the
operating system's cache folder. The reader is built there with the
language's toolchain (swift build, or dart pub get
--enforce-lockfile), and its progress is printed on standard error.
Nothing is written into the folder read.

## Arguments

- `<language>` (required; one of `javascript`, `swift`, `dart`): The reader to run.
- `<folder>` (required): The committed folder to read.
- `<dump>` (required): The dump file to write, in an existing folder.

## Options

- `--dry-run`: Read the folder and write nothing. Print the dump it would write. For the Swift or the Dart reader, the cache folder may not hold the reader yet. Then also print the folder it would write the reader into, as would write <path>. Do not build or run that reader.

## Reads

- `{folder}`: The tracked files of the folder's language, at the commit that last changed it.

## Writes

- `{dump}`: The code-facts dump, whose header names the reader's version; specarch extract refuses a dump another version made.

## Standard output

One line naming the dump written, the folder, the commit and the repository, and the submodule read through when the dump file is in another repository.

## Standard error

A usage message on a usage error; the reason a folder or a dump file was refused, with git's own message; and for swift and dart, each step of writing and building the reader in the cache, with the toolchain's output.

## Exit status

- 0: the dump was written.
- 1: facts could not read the folder as committed code. It is in no git repository, or it has changes not committed or files not tracked. Or no commit has changed it. Or the dump file is in a repository that does not hold the code's. Or the reader's toolchain failed to build or to run it. Then: Commit the folder's changes and track its files, or install the toolchain of the reader named on standard error, then run it again.
- 2: usage error. Or this build does not read the language, or the folder does not exist. Or the folder of the dump file does not exist, or facts could not write the file. Or a submodule folder has a quote or a backslash. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
