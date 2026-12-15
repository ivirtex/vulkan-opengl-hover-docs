[**FrontFacing**](https://docs.vulkan.org/refpages/latest/refpages/source/FrontFacing.html) — Front face determination of a fragment

## Description

`FrontFacing`

Decorating a variable with the `FrontFacing` built-in decoration will make that variable contain whether the fragment is front or back facing. This variable is non-zero if the current fragment is considered to be part of a [front-facing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-polygons-basic) polygon primitive or of a non-polygon primitive and is zero if the fragment is considered to be part of a back-facing polygon primitive.

### Valid Usage

- The `FrontFacing` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `FrontFacing` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `FrontFacing` **must** be declared as a boolean value
