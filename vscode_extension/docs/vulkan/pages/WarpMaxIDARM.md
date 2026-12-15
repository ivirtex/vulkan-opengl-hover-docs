[**WarpMaxIDARM**](https://docs.vulkan.org/refpages/latest/refpages/source/WarpMaxIDARM.html) — Max ID for a warp on the core running a shader invocation

## Description

`WarpMaxIDARM`

Decorating a variable with the `WarpMaxIDARM` built-in decoration will make that variable contain the maximum warp ID for the core on which the current invocation is running.

### Valid Usage

- The variable decorated with `WarpMaxIDARM` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `WarpMaxIDARM` **must** be declared as a scalar 32-bit integer value
