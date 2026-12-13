# gopurs-argonaut-core

The core `Json` type for the [Argonaut](https://github.com/purescript-contrib/purescript-argonaut) libraries, along with native Go parsing, printing, and folding FFI for the `gopurs` compiler.

## Local Go development

This checkout is part of the `gopurs` library family. Use the
[local Go development guide](../gopurs/README.md#develop-one-library-locally)
for toolchain setup, sibling dependencies, Spago configuration and Go commands.

The Go `jsonParser` uses a direct parser with compact small-object DOM values
and `encoding/json` error compatibility. See the
[native parser contract and tests](docs/native-parser.md).

Run the test suite locally (Release and Dev):

```sh
./bin/test
./bin/test --dev
```

`./bin/test` runs `Test.Main`, the native Go parser differential tests with `-race`
(`test/parser-native.test.mjs`), and the compact DOM interoperability suite
(`test/compact-dom.mjs`).

## Installation

Install `argonaut-core` with [Spago](https://github.com/purescript/spago):

```sh
spago install argonaut-core
```

## Quick start

Use the `Json` type to represent JSON data in PureScript. You can produce a value of `Json` via the FFI or by functions from `Data.Argonaut.Core`:

```purs
import Data.Tuple (Tuple(..))
import Foreign.Object as Object
import Data.Argonaut.Core as A

someNumber :: Json
someNumber = A.fromNumber 23.6

someObject :: Json
someObject =
  A.fromObject
    ( Object.fromFoldable
        [ Tuple "people"
            ( A.fromArray
                [ A.jsonSingletonObject "name" (A.fromString "John")
                , A.jsonSingletonObject "name" (A.fromString "Jane")
                ]
            )
        ]
    )
```

Parse JSON from a string using `jsonParser`, which returns an `Either String Json`:

```purs
import Data.Argonaut.Parser (jsonParser)
import Data.Either (Either)

someObject :: Either String Json
someObject = jsonParser """{"people":[{"name":"John"},{"name":"Jane"}]}"""
```

## Documentation

1. Module documentation is [published on Pursuit](https://pursuit.purescript.org/packages/purescript-argonaut-core).
2. Written documentation is kept in [the docs directory](./docs).
3. Usage examples can be found in [the test suite](./test).
