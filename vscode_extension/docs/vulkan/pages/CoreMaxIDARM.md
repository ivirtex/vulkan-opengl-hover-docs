[**CoreMaxIDARM**](https://docs.vulkan.org/refpages/latest/refpages/source/CoreMaxIDARM.html) — Max core ID that can be observed on the device running the invocation reading CoreMaxIDARM

## Description

`CoreMaxIDARM`

Decorating a variable with the `CoreMaxIDARM` built-in decoration will make that variable contain the max ID of any shader core on the device on which the current shader invocation is running.

### Valid Usage

- The variable decorated with `CoreMaxIDARM` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `CoreMaxIDARM` **must** be declared as a scalar 32-bit integer value
