[**WarpIDARM**](https://docs.vulkan.org/refpages/latest/refpages/source/WarpIDARM.html) — Warp ID within a core of a shader invocation

## Description

`WarpIDARM`

Decorating a variable with the `WarpIDARM` built-in decoration will make that variable contain the ID of the warp on a core on which the current shader invocation is running. This variable is in the range \[0, `WarpMaxIDARM`].

### Valid Usage

- The variable decorated with `WarpIDARM` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `WarpIDARM` **must** be declared as a scalar 32-bit integer value
