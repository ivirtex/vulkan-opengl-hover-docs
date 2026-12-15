[**CoreIDARM**](https://docs.vulkan.org/refpages/latest/refpages/source/CoreIDARM.html) — Core ID on which a shader invocation is running

## Description

`CoreIDARM`

Decorating a variable with the `CoreIDARM` built-in decoration will make that variable contain the ID of the core on which the current shader invocation is running. This variable is in the range \[0, `CoreMaxIDARM`].

### Valid Usage

- The variable decorated with `CoreIDARM` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `CoreIDARM` **must** be declared as a scalar 32-bit integer value
